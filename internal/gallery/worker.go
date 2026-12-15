package gallery

import (
	"Derzhavnaya/internal/news"
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"go.uber.org/fx"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	stdhtml "html"
	"strings"
	"time"
)

type Job struct {
	Kind, Locale, Source, Lease string
	ID                          int64
}
type Result struct {
	Text
	Model string
	Usage json.RawMessage
}

func (s *Store) Claim(ctx context.Context) (Job, error) {
	var j Job
	_, e := s.Pool.Exec(ctx, `UPDATE web.gallery_translation_job SET status='error',last_error='worker interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`)
	if e != nil {
		return j, e
	}
	e = s.Pool.QueryRow(ctx, `WITH candidate AS (SELECT kind,entity_id,locale FROM web.gallery_translation_job WHERE (status='pending' AND retry_at<=now()) OR (status='working' AND lease_until<now()) ORDER BY retry_at,entity_id,locale FOR UPDATE SKIP LOCKED LIMIT 1)
 UPDATE web.gallery_translation_job j SET status='working',attempts=j.attempts+1,lease=gen_random_uuid(),lease_until=now()+interval '7 minutes' FROM candidate c WHERE j.kind=c.kind AND j.entity_id=c.entity_id AND j.locale=c.locale RETURNING j.kind,j.entity_id,j.locale,j.source,j.lease::text`).Scan(&j.Kind, &j.ID, &j.Locale, &j.Source, &j.Lease)
	return j, e
}
func (s *Store) Finish(ctx context.Context, j Job, r Result, failure error) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var source, code string
	if j.Kind == "album" {
		a, err := scanAlbum(tx.QueryRow(ctx, `SELECT `+albumColumns+albumFrom+` WHERE c.id=$1 FOR UPDATE OF c`, j.ID))
		e = err
		source = a.Text().Source()
		code = a.Code
	} else {
		p, err := scanPhoto(tx.QueryRow(ctx, `SELECT `+photoColumns+photoFrom+` WHERE p.id=$1 FOR UPDATE OF p`, j.ID))
		e = err
		source = p.Text().Source()
	}
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if source != j.Source {
		return nil
	}
	message := ""
	if failure != nil {
		message = failure.Error()
	}
	if len(r.Usage) == 0 {
		r.Usage = json.RawMessage(`{}`)
	}
	tag, e := tx.Exec(ctx, `UPDATE web.gallery_translation_job SET status=CASE WHEN $6='' THEN 'ready' WHEN attempts>=3 THEN 'error' ELSE 'pending' END,last_error=$6,model=$7,usage=$8,retry_at=now()+interval '1 minute'*attempts,lease=NULL,lease_until=NULL WHERE kind=$1 AND entity_id=$2 AND locale=$3 AND source=$4 AND lease=$5::uuid`, j.Kind, j.ID, j.Locale, j.Source, j.Lease, message, r.Model, r.Usage)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 1 && failure == nil {
		if j.Kind == "album" {
			_, e = tx.Exec(ctx, `INSERT INTO web.gallery_category_translation(category_id,locale,title,description,slug) VALUES($1,$2,$3,$4,$5) ON CONFLICT(category_id,locale) DO UPDATE SET title=EXCLUDED.title,description=EXCLUDED.description`, j.ID, j.Locale, r.Title, news.Clean(r.Description), code)
		} else {
			_, e = tx.Exec(ctx, `INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES($1,$2,$3,$4) ON CONFLICT(photo_id,locale) DO UPDATE SET caption=EXCLUDED.caption,alt=EXCLUDED.alt`, j.ID, j.Locale, r.Caption, r.Alt)
		}
		if e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
func translate(ctx context.Context, c *news.Client, j Job) (Result, error) {
	var source Text
	if e := json.Unmarshal([]byte(j.Source), &source); e != nil {
		return Result{}, e
	}
	if source == (Text{}) {
		return Result{}, nil
	}
	body := "<div>" + stdhtml.EscapeString(source.Title) + "</div><div>" + news.Clean(source.Description) + "</div><div>" + stdhtml.EscapeString(source.Caption) + "</div><div>" + stdhtml.EscapeString(source.Alt) + "</div>"
	r, e := c.TranslateGallery(ctx, body, j.Locale)
	out := Result{Model: r.Model, Usage: r.Usage}
	if e != nil {
		return out, e
	}
	nodes, e := html.ParseFragment(strings.NewReader(r.Body), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if e != nil || len(nodes) != 4 {
		return out, errors.New("invalid gallery translation")
	}
	parts := make([]string, 4)
	for i, n := range nodes {
		if n.Type != html.ElementNode || n.Data != "div" {
			return out, errors.New("invalid gallery translation fields")
		}
		var b strings.Builder
		var plain func(*html.Node)
		plain = func(n *html.Node) {
			if n.Type == html.TextNode {
				b.WriteString(n.Data)
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				plain(c)
			}
		}
		if i == 1 {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if e = html.Render(&b, c); e != nil {
					return out, e
				}
			}
		} else {
			plain(n)
		}
		parts[i] = b.String()
	}
	out.Text = Text{Title: parts[0], Description: parts[1], Caption: parts[2], Alt: parts[3]}
	return out, nil
}
func StartWorker(lc fx.Lifecycle, s *Store, c *news.Client) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		go func() {
			defer close(done)
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if c.Key == "" || c.URL == "" {
						continue
					}
					j, e := s.Claim(ctx)
					if errors.Is(e, pgx.ErrNoRows) {
						continue
					}
					if e != nil {
						log.Error().Err(e).Msg("Gallery translation queue failed")
						continue
					}
					jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
					result, failure := translate(jobCtx, c, j)
					stop()
					if e = s.Finish(ctx, j, result, failure); e != nil {
						log.Error().Err(e).Msg("Gallery translation save failed")
					}
				}
			}
		}()
		return nil
	}, OnStop: func(stopCtx context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-stopCtx.Done():
			return stopCtx.Err()
		}
	}})
}

var Module = fx.Options(fx.Provide(NewStore, NewMedia), fx.Invoke(StartWorker))
