package music

import (
	"Derzhavnaya/internal/news"
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"go.uber.org/fx"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"html"
	"strings"
	"time"
)

type Job struct {
	Kind, Locale, Source, Lease string
	ID                          int
}
type TranslationResult struct {
	Source
	Model string
	Usage json.RawMessage
}

func (s *EditorStore) Claim(ctx context.Context) (Job, error) {
	var j Job
	_, err := s.Pool.Exec(ctx, `UPDATE web.music_translation_job SET status='error',last_error='worker interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`)
	if err != nil {
		return j, err
	}
	err = s.Pool.QueryRow(ctx, `WITH candidate AS(SELECT kind,entity_id,locale FROM web.music_translation_job WHERE (status='pending' AND retry_at<=now()) OR (status='working' AND lease_until<now()) ORDER BY retry_at,entity_id,locale FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE web.music_translation_job j SET status='working',attempts=j.attempts+1,lease=gen_random_uuid(),lease_until=now()+interval '7 minutes' FROM candidate c WHERE j.kind=c.kind AND j.entity_id=c.entity_id AND j.locale=c.locale RETURNING j.kind,j.entity_id,j.locale,j.source,j.lease::text`).Scan(&j.Kind, &j.ID, &j.Locale, &j.Source, &j.Lease)
	return j, err
}
func (s *EditorStore) Finish(ctx context.Context, j Job, r TranslationResult, failure error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	d, err := readDocument(ctx, tx, j.Kind, j.ID, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if d.Source() != j.Source {
		return nil
	}
	message := ""
	if failure != nil {
		message = failure.Error()
	}
	if len(r.Usage) == 0 {
		r.Usage = json.RawMessage(`{}`)
	}
	tag, err := tx.Exec(ctx, `UPDATE web.music_translation_job SET status=CASE WHEN $6='' THEN 'ready' WHEN attempts>=3 THEN 'error' ELSE 'pending' END,last_error=$6,model=$7,usage=$8,retry_at=now()+interval '1 minute'*attempts,lease=NULL,lease_until=NULL WHERE kind=$1 AND entity_id=$2 AND locale=$3 AND source=$4 AND lease=$5::uuid`, j.Kind, j.ID, j.Locale, j.Source, j.Lease, message, r.Model, r.Usage)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 && failure == nil {
		d.Titles[j.Locale] = r.Title
		if d.Bodies == nil {
			d.Bodies = Text{}
		}
		d.Bodies[j.Locale] = r.Body
		if j.Kind == "section" {
			_, err = tx.Exec(ctx, `UPDATE web.music_section SET title=$2 WHERE id=$1`, j.ID, d.Titles)
		} else if j.Kind == "subsection" {
			d.Bodies[j.Locale] = news.Clean(r.Body)
			_, err = tx.Exec(ctx, `UPDATE web.music_subsection SET title=$2,body_translations=$3 WHERE id=$1`, j.ID, d.Titles, d.Bodies)
		} else {
			_, err = tx.Exec(ctx, `UPDATE web.music_item SET title=$2,description=$3 WHERE id=$1`, j.ID, d.Titles, d.Bodies)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (s *EditorStore) Retry(ctx context.Context, kind string, id int) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	d, err := readDocument(ctx, tx, kind, id, true)
	if err != nil {
		return err
	}
	for _, locale := range []string{"en", "fr"} {
		_, err = tx.Exec(ctx, `INSERT INTO web.music_translation_job(kind,entity_id,locale,source) SELECT $1,$2,$3,$4 WHERE $5 OR EXISTS(SELECT 1 FROM web.music_translation_job WHERE kind=$1 AND entity_id=$2 AND locale=$3 AND status='error') ON CONFLICT(kind,entity_id,locale) DO UPDATE SET status='pending',attempts=0,last_error='',source=excluded.source,retry_at=now(),lease=NULL,lease_until=NULL WHERE web.music_translation_job.status NOT IN ('pending','working')`, kind, id, locale, d.Source(), d.Titles[locale] == "" || (d.Body != "" && d.Bodies[locale] == ""))
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func translateMusic(ctx context.Context, c *news.Client, j Job) (TranslationResult, error) {
	var src Source
	if err := json.Unmarshal([]byte(j.Source), &src); err != nil {
		return TranslationResult{}, err
	}
	body := html.EscapeString(src.Body)
	if j.Kind == "subsection" {
		body = news.Clean(src.Body)
	}
	r, err := c.TranslateMusic(ctx, "<div>"+html.EscapeString(src.Title)+"</div><div>"+body+"</div>", j.Locale)
	out := TranslationResult{Model: r.Model, Usage: r.Usage}
	if err != nil {
		return out, err
	}
	nodes, err := xhtml.ParseFragment(strings.NewReader(r.Body), &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil || len(nodes) != 2 {
		return out, errors.New("invalid music translation")
	}
	fields := make([]string, 2)
	for i, n := range nodes {
		if n.Type != xhtml.ElementNode || n.Data != "div" {
			return out, errors.New("invalid music fields")
		}
		var b strings.Builder
		var plain func(*xhtml.Node)
		plain = func(n *xhtml.Node) {
			if n.Type == xhtml.TextNode {
				b.WriteString(n.Data)
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				plain(c)
			}
		}
		if i == 1 && j.Kind == "subsection" {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if err = xhtml.Render(&b, c); err != nil {
					return out, err
				}
			}
		} else {
			plain(n)
		}
		fields[i] = b.String()
	}
	out.Source = Source{Title: fields[0], Body: fields[1]}
	return out, nil
}
func StartEditorWorker(lc fx.Lifecycle, s *EditorStore, c *news.Client) {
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
					j, err := s.Claim(ctx)
					if errors.Is(err, pgx.ErrNoRows) {
						continue
					}
					if err != nil {
						log.Error().Err(err).Msg("Music translation queue failed")
						continue
					}
					jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
					result, failure := translateMusic(jobCtx, c, j)
					stop()
					if err = s.Finish(ctx, j, result, failure); err != nil {
						log.Error().Err(err).Msg("Music translation save failed")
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

var EditorModule = fx.Options(fx.Provide(NewEditorStore, NewMedia), fx.Invoke(StartEditorWorker))
