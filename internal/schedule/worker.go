package schedule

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
	ID                  int64
	Locale, Hash, Lease string
}

func (s *Store) Claim(ctx context.Context) (Job, error) {
	var j Job
	// A repeatedly interrupted worker must not make an unlimited number of paid calls.
	_, err := s.Pool.Exec(ctx, `UPDATE web.schedule_translation SET status='error',last_error='translation worker repeatedly interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`)
	if err != nil {
		return j, err
	}
	err = s.Pool.QueryRow(ctx, `WITH candidate AS (
 SELECT document_id,locale FROM web.schedule_translation WHERE
 (status='pending' AND retry_at<=now()) OR (status='working' AND lease_until<now())
 ORDER BY retry_at,document_id,locale FOR UPDATE SKIP LOCKED LIMIT 1)
 UPDATE web.schedule_translation t SET status='working',lease=gen_random_uuid(),lease_until=now()+interval '7 minutes',attempts=t.attempts+1,updated_at=now()
 FROM candidate c WHERE t.document_id=c.document_id AND t.locale=c.locale
 RETURNING t.document_id,t.locale,t.source_hash,t.lease::text`).Scan(&j.ID, &j.Locale, &j.Hash, &j.Lease)
	return j, err
}
func (s *Store) Finish(ctx context.Context, j Job, r Result, failure error) error {
	body, _ := json.Marshal(r.Text)
	if len(r.Usage) == 0 {
		r.Usage = json.RawMessage(`{}`)
	}
	message := ""
	if failure != nil {
		message = failure.Error()
	}
	_, err := s.Pool.Exec(ctx, `UPDATE web.schedule_translation t SET
 status=CASE WHEN $5='' THEN 'ready' WHEN attempts>=3 THEN 'error' ELSE 'pending' END,
 body=CASE WHEN $5='' THEN $6::jsonb ELSE NULL END,last_error=$5,model=$7,usage=$8,
 retry_at=now()+interval '1 minute'*attempts,lease=NULL,lease_until=NULL,updated_at=now()
 WHERE document_id=$1 AND locale=$2 AND source_hash=$3 AND lease=$4::uuid
 AND EXISTS(SELECT 1 FROM web.schedule_document d WHERE d.id=t.document_id AND d.source_hash=$3)`, j.ID, j.Locale, j.Hash, j.Lease, message, body, r.Model, r.Usage)
	return err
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
						log.Error().Err(err).Msg("Schedule queue failed")
						continue
					}
					d, err := s.Get(ctx, j.ID)
					if errors.Is(err, pgx.ErrNoRows) {
						continue
					}
					if err == nil && d.Hash != j.Hash {
						continue
					}
					var result Result
					if err == nil {
						jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
						result, err = c.Translate(jobCtx, d.Source(), j.Locale)
						stop()
					} else {
						err = errors.New("source temporarily unavailable")
					}
					if e := s.Finish(ctx, j, result, err); e != nil {
						log.Error().Err(e).Msg("Schedule translation persistence failed")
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

var Module = fx.Options(fx.Provide(NewStore, NewClient), fx.Invoke(StartWorker))
