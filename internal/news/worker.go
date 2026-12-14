package news

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"go.uber.org/fx"
	"time"
)

type Job struct {
	ID                    int64
	Locale, Source, Lease string
}

func (s *Store) Claim(ctx context.Context) (Job, error) {
	var j Job
	// A repeatedly interrupted worker must not make an unlimited number of paid calls.
	_, err := s.Pool.Exec(ctx, `UPDATE web.news_translation_job SET status='error',last_error='translation worker repeatedly interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`)
	if err != nil {
		return j, err
	}
	err = s.Pool.QueryRow(ctx, `WITH candidate AS (
 SELECT news_id,locale FROM web.news_translation_job WHERE
 (status='pending' AND retry_at<=now()) OR (status='working' AND lease_until<now())
 ORDER BY retry_at,news_id,locale FOR UPDATE SKIP LOCKED LIMIT 1)
 UPDATE web.news_translation_job t SET status='working',lease=gen_random_uuid(),lease_until=now()+interval '7 minutes',attempts=t.attempts+1,updated_at=now()
 FROM candidate c WHERE t.news_id=c.news_id AND t.locale=c.locale
 RETURNING t.news_id,t.locale,t.source_news,t.lease::text`).Scan(&j.ID, &j.Locale, &j.Source, &j.Lease)
	return j, err
}
func (s *Store) Finish(ctx context.Context, j Job, r Result, failure error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var body string
	err = tx.QueryRow(ctx, `SELECT news FROM public.hram_news WHERE id=$1 FOR UPDATE`, j.ID).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if body != j.Source {
		return nil
	}
	if len(r.Usage) == 0 {
		r.Usage = json.RawMessage(`{}`)
	}
	message := ""
	if failure != nil {
		message = failure.Error()
	}
	tag, err := tx.Exec(ctx, `UPDATE web.news_translation_job SET status=CASE WHEN $5='' THEN 'ready' WHEN attempts>=3 THEN 'error' ELSE 'pending' END,last_error=$5,model=$6,usage=$7,retry_at=now()+interval '1 minute'*attempts,lease=NULL,lease_until=NULL,updated_at=now() WHERE news_id=$1 AND locale=$2 AND source_news=$3 AND lease=$4::uuid`, j.ID, j.Locale, j.Source, j.Lease, message, r.Model, r.Usage)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 && failure == nil {
		_, err = tx.Exec(ctx, `INSERT INTO web.news_translation(news_id,locale,source_news,body) VALUES($1,$2,$3,$4) ON CONFLICT(news_id,locale) DO UPDATE SET source_news=EXCLUDED.source_news,body=EXCLUDED.body`, j.ID, j.Locale, j.Source, r.Body)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func StartWorker(lc fx.Lifecycle, s *Store, c *Client) {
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
						log.Error().Err(err).Msg("News queue failed")
						continue
					}
					d, err := s.Get(ctx, j.ID)
					if errors.Is(err, pgx.ErrNoRows) {
						continue
					}
					if err == nil && d.Body != j.Source {
						continue
					}
					var result Result
					if err == nil {
						jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
						result, err = c.Translate(jobCtx, d.Body, j.Locale)
						stop()
					} else {
						err = errors.New("source temporarily unavailable")
					}
					if e := s.Finish(ctx, j, result, err); e != nil {
						log.Error().Err(e).Msg("News translation persistence failed")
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

var Module = fx.Options(fx.Provide(NewStore, NewClient, NewMedia), fx.Invoke(StartWorker))
