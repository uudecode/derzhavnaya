package talks

import (
	"context"
	"encoding/json"
	"errors"
	stdhtml "html"
	"strings"
	"time"

	"Derzhavnaya/internal/news"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"go.uber.org/fx"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Job struct {
	ID                                    int64
	Locale, Name, Question, Answer, Lease string
}
type Result struct {
	Name, Question, Answer, Model string
	Usage                         json.RawMessage
}

func (s *Store) Claim(ctx context.Context) (Job, error) {
	var j Job
	_, e := s.Pool.Exec(ctx, `UPDATE web.talk_translation_job SET status='error',last_error='translation worker repeatedly interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`)
	if e != nil {
		return j, e
	}
	e = s.Pool.QueryRow(ctx, `WITH candidate AS (
 SELECT t.talk_id,t.locale FROM web.talk_translation_job t JOIN public.hram_talk q ON q.id=t.talk_id WHERE q.flag=1 AND ((t.status='pending' AND t.retry_at<=now()) OR (t.status='working' AND t.lease_until<now())) ORDER BY t.retry_at,t.talk_id,t.locale FOR UPDATE OF t SKIP LOCKED LIMIT 1)
 UPDATE web.talk_translation_job t SET status='working',lease=gen_random_uuid(),lease_until=now()+interval '7 minutes',attempts=t.attempts+1,updated_at=now() FROM candidate c WHERE t.talk_id=c.talk_id AND t.locale=c.locale RETURNING t.talk_id,t.locale,t.source_name,t.source_question,t.source_answer,t.lease::text`).Scan(&j.ID, &j.Locale, &j.Name, &j.Question, &j.Answer, &j.Lease)
	return j, e
}
func (s *Store) Finish(ctx context.Context, j Job, r Result, failure error) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	d, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM public.hram_talk WHERE id=$1 FOR UPDATE`, j.ID))
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if d.State != "published" || d.Name != j.Name || d.Question != j.Question || d.Answer != j.Answer {
		return nil
	}
	message := ""
	if failure != nil {
		message = failure.Error()
	}
	if len(r.Usage) == 0 {
		r.Usage = json.RawMessage(`{}`)
	}
	tag, e := tx.Exec(ctx, `UPDATE web.talk_translation_job SET status=CASE WHEN $4='' THEN 'ready' WHEN attempts>=3 THEN 'error' ELSE 'pending' END,last_error=$4,model=$5,usage=$6,retry_at=now()+interval '1 minute'*attempts,lease=NULL,lease_until=NULL,updated_at=now() WHERE talk_id=$1 AND locale=$2 AND lease=$3::uuid`, j.ID, j.Locale, j.Lease, message, r.Model, r.Usage)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 1 && failure == nil {
		if strings.TrimSpace(Text(r.Question)) == "" || strings.TrimSpace(Text(r.Answer)) == "" || (strings.TrimSpace(j.Name) != "" && strings.TrimSpace(r.Name) == "") {
			return errors.New("empty translation")
		}
		_, e = tx.Exec(ctx, `INSERT INTO web.talk_translation(talk_id,locale,source_name,source_question,source_answer,name,question,answer) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(talk_id,locale) DO UPDATE SET source_name=EXCLUDED.source_name,source_question=EXCLUDED.source_question,source_answer=EXCLUDED.source_answer,name=EXCLUDED.name,question=EXCLUDED.question,answer=EXCLUDED.answer`, j.ID, j.Locale, j.Name, j.Question, j.Answer, r.Name, Clean(r.Question), Clean(r.Answer))
		if e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
func translate(ctx context.Context, c *news.Client, j Job) (Result, error) {
	r, e := c.TranslateTalk(ctx, "<div>"+stdhtml.EscapeString(j.Name)+"</div><div>"+Clean(j.Question)+"</div><div>"+Clean(j.Answer)+"</div>", j.Locale)
	out := Result{Model: r.Model, Usage: r.Usage}
	if e != nil {
		return out, e
	}
	nodes, e := html.ParseFragment(strings.NewReader(r.Body), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if e != nil || len(nodes) != 3 {
		return out, errors.New("invalid translated dialogue")
	}
	parts := make([]string, 3)
	for i, n := range nodes {
		if n.Type != html.ElementNode || n.Data != "div" {
			return out, errors.New("invalid translated dialogue")
		}
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if e = html.Render(&b, c); e != nil {
				return out, e
			}
		}
		parts[i] = b.String()
	}
	out.Name, out.Question, out.Answer = Text(parts[0]), parts[1], parts[2]
	return out, nil
}
func StartWorker(lc fx.Lifecycle, s *Store, c *news.Client) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		go func() {
			defer close(done)
			timer := time.NewTicker(5 * time.Second)
			defer timer.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
					if c.Key == "" || c.URL == "" {
						continue
					}
					j, e := s.Claim(ctx)
					if errors.Is(e, pgx.ErrNoRows) {
						continue
					}
					if e != nil {
						log.Error().Err(e).Msg("Talk translation queue failed")
						continue
					}
					jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
					result, e := translate(jobCtx, c, j)
					stop()
					if err := s.Finish(ctx, j, result, e); err != nil {
						log.Error().Err(err).Msg("Talk translation persistence failed")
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

var Module = fx.Options(fx.Provide(NewStore, NewFormTokens), fx.Invoke(StartWorker, StartScreeningWorker))
