package talks

import (
	"context"
	"errors"
	"html"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }

const columns = `id,revision,name,email,question,answer,COALESCE(data_q::text,''),COALESCE(data_a::text,''),CASE WHEN flag=1 THEN 'published' WHEN flag=0 THEN 'hidden' ELSE 'pending' END,
 COALESCE((SELECT CASE WHEN source_question=hram_talk.question THEN status ELSE 'stale' END FROM web.talk_screening WHERE talk_id=hram_talk.id),''),
 COALESCE((SELECT verdict FROM web.talk_screening WHERE talk_id=hram_talk.id AND source_question=hram_talk.question),''),
 COALESCE((SELECT reason FROM web.talk_screening WHERE talk_id=hram_talk.id AND source_question=hram_talk.question),'')`

func scan(r pgx.Row) (Document, error) {
	var d Document
	e := r.Scan(&d.ID, &d.Revision, &d.Name, &d.Email, &d.Question, &d.Answer, &d.DateQ, &d.DateA, &d.State, &d.ScreeningStatus, &d.ScreeningVerdict, &d.ScreeningReason)
	return d, e
}
func (s *Store) List(ctx context.Context, search, state string, offset int) ([]Document, error) {
	rows, e := s.Pool.Query(ctx, `SELECT `+columns+` FROM public.hram_talk WHERE ($1='' OR name ILIKE '%'||$1||'%' OR question ILIKE '%'||$1||'%' OR answer ILIKE '%'||$1||'%') AND ($2='' OR CASE WHEN flag=1 THEN 'published' WHEN flag=0 THEN 'hidden' ELSE 'pending' END=$2) ORDER BY data_q DESC NULLS LAST,id DESC LIMIT 31 OFFSET $3`, search, state, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Document
	for rows.Next() {
		d, e := scan(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (s *Store) Get(ctx context.Context, id int64) (Document, error) {
	d, e := scan(s.Pool.QueryRow(ctx, `SELECT `+columns+` FROM public.hram_talk WHERE id=$1`, id))
	if e != nil {
		return d, e
	}
	rows, e := s.Pool.Query(ctx, `SELECT l.locale,COALESCE(j.status,CASE WHEN t.talk_id IS NOT NULL THEN 'ready' ELSE 'missing' END),COALESCE(t.name,''),COALESCE(t.question,''),COALESCE(t.answer,''),COALESCE(j.last_error,''),COALESCE(j.attempts,0)
 FROM (VALUES('en'),('fr')) l(locale)
 LEFT JOIN web.talk_translation t ON t.talk_id=$1 AND t.locale=l.locale AND ROW(t.source_name,t.source_question,t.source_answer)=ROW($2::text,$3::text,$4::text)
 LEFT JOIN web.talk_translation_job j ON j.talk_id=$1 AND j.locale=l.locale AND ROW(j.source_name,j.source_question,j.source_answer)=ROW($2::text,$3::text,$4::text) ORDER BY l.locale`, id, d.Name, d.Question, d.Answer)
	if e != nil {
		return d, e
	}
	defer rows.Close()
	for rows.Next() {
		var tr Translation
		if e = rows.Scan(&tr.Locale, &tr.Status, &tr.Name, &tr.Question, &tr.Answer, &tr.Error, &tr.Attempts); e != nil {
			return d, e
		}
		d.Translations = append(d.Translations, tr)
	}
	return d, rows.Err()
}
func queue(ctx context.Context, tx pgx.Tx, d Document, retry bool) error {
	if d.State != "published" {
		_, e := tx.Exec(ctx, `DELETE FROM web.talk_translation_job WHERE talk_id=$1`, d.ID)
		return e
	}
	_, e := tx.Exec(ctx, `INSERT INTO web.talk_translation_job(talk_id,locale,source_name,source_question,source_answer)
 SELECT $1,l.locale,$2,$3,$4 FROM (VALUES('en'),('fr')) l(locale) WHERE NOT EXISTS(SELECT 1 FROM web.talk_translation t WHERE t.talk_id=$1 AND t.locale=l.locale AND ROW(t.source_name,t.source_question,t.source_answer)=ROW($2::text,$3::text,$4::text))
 ON CONFLICT(talk_id,locale) DO UPDATE SET source_name=EXCLUDED.source_name,source_question=EXCLUDED.source_question,source_answer=EXCLUDED.source_answer,status='pending',attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL,model='',usage='{}',updated_at=now()
 WHERE ROW(talk_translation_job.source_name,talk_translation_job.source_question,talk_translation_job.source_answer) IS DISTINCT FROM ROW(EXCLUDED.source_name,EXCLUDED.source_question,EXCLUDED.source_answer) OR ($5 AND talk_translation_job.status IN ('error','ready'))`, d.ID, d.Name, d.Question, d.Answer, retry)
	return e
}

// Preserve byte-identical old markup when an editor only changes moderation.
// Browser form encoding normalizes line endings; that is not a content change.
func edited(post, old string) string {
	normalize := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	if normalize(post) == normalize(old) {
		return old
	}
	return strings.TrimSpace(Clean(normalize(post)))
}
func (s *Store) Save(ctx context.Context, d *Document, actor string) error {
	candidate := *d
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	old, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM public.hram_talk WHERE id=$1 AND revision=$2 FOR UPDATE`, d.ID, d.Revision))
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	candidate.Question, candidate.Answer = edited(d.Question, old.Question), edited(d.Answer, old.Answer)
	if e = candidate.Validate(); e != nil {
		return e
	}
	if candidate.DateA == "" && strings.TrimSpace(Text(old.Answer)) == "" && strings.TrimSpace(Text(candidate.Answer)) != "" {
		e = tx.QueryRow(ctx, `SELECT (now() AT TIME ZONE 'Europe/Moscow')::date::text`).Scan(&candidate.DateA)
		if e != nil {
			return e
		}
	}
	_, e = tx.Exec(ctx, `UPDATE public.hram_talk SET name=$2,email=$3,question=$4,answer=$5,data_a=NULLIF($6,'')::date,flag=CASE $7 WHEN 'published' THEN 1 WHEN 'hidden' THEN 0 ELSE NULL END,revision=revision+1,updated_at=now(),updated_by=$8::uuid WHERE id=$1`, d.ID, candidate.Name, candidate.Email, candidate.Question, candidate.Answer, candidate.DateA, candidate.State, actor)
	if e != nil {
		return e
	}
	if e = queue(ctx, tx, candidate, false); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	candidate.Revision++
	*d = candidate
	return nil
}
func (s *Store) Retry(ctx context.Context, id, revision int64) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	d, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM public.hram_talk WHERE id=$1 AND revision=$2 FOR UPDATE`, id, revision))
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	if e = queue(ctx, tx, d, true); e != nil {
		return e
	}
	return tx.Commit(ctx)
}

// Requests are idempotent. Limits are persisted across restarts/replicas and do
// not store IP addresses. The global cap also bounds a bot rotating cookies.
func (s *Store) Submit(ctx context.Context, request, sender, name, email, question string) error {
	if !ValidSubmission(name, email, question) {
		return errors.New("invalid question")
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	_, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431903)`)
	if e != nil {
		return e
	}
	var exists bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM web.talk_submission WHERE request_id=$1::uuid)`, request).Scan(&exists)
	if e != nil {
		return e
	}
	if exists {
		return nil
	}
	var global, local int
	e = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE sender_hash=$1 AND submitted_at>now()-interval '15 minutes') FROM web.talk_submission WHERE submitted_at>now()-interval '1 hour'`, sender).Scan(&global, &local)
	if e != nil {
		return e
	}
	if global >= 100 || local >= 3 {
		return ErrRate
	}
	var id int64
	e = tx.QueryRow(ctx, `INSERT INTO public.hram_talk(data_q,name,email,question,answer,flag) VALUES((now() AT TIME ZONE 'Europe/Moscow')::date,$1,$2,$3,'',NULL) RETURNING id`, name, email, html.EscapeString(question)).Scan(&id)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.talk_submission(request_id,talk_id,sender_hash) VALUES($1::uuid,$2,$3)`, request, id, sender)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.talk_screening(talk_id,source_question) VALUES($1,$2)`, id, html.EscapeString(question))
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
