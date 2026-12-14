package news

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }

const columns = `id,revision,COALESCE(data::text,''),news,url,COALESCE(chapter,''),published`

func scan(r pgx.Row) (Document, error) {
	var d Document
	e := r.Scan(&d.ID, &d.Revision, &d.Date, &d.Body, &d.URL, &d.Chapter, &d.Published)
	return d, e
}
func (s *Store) Get(ctx context.Context, id int64) (Document, error) {
	d, e := scan(s.Pool.QueryRow(ctx, `SELECT `+columns+` FROM public.hram_news WHERE id=$1`, id))
	if e != nil {
		return d, e
	}
	rows, e := s.Pool.Query(ctx, `SELECT l.locale,COALESCE(j.status,CASE WHEN t.news_id IS NOT NULL THEN 'ready' ELSE 'missing' END),COALESCE(t.body,''),COALESCE(j.last_error,''),COALESCE(j.attempts,0)
 FROM (VALUES('en'),('fr')) l(locale)
 LEFT JOIN web.news_translation t ON t.news_id=$1 AND t.locale=l.locale AND t.source_news=$2
 LEFT JOIN web.news_translation_job j ON j.news_id=$1 AND j.locale=l.locale AND j.source_news=$2 ORDER BY l.locale`, id, d.Body)
	if e != nil {
		return d, e
	}
	defer rows.Close()
	for rows.Next() {
		var tr Translation
		if e = rows.Scan(&tr.Locale, &tr.Status, &tr.Body, &tr.Error, &tr.Attempts); e != nil {
			return d, e
		}
		d.Translations = append(d.Translations, tr)
	}
	return d, rows.Err()
}
func (s *Store) List(ctx context.Context, search, state string, offset int) ([]Document, error) {
	rows, e := s.Pool.Query(ctx, `SELECT `+columns+` FROM public.hram_news WHERE ($1='' OR news ILIKE '%'||$1||'%') AND ($2='' OR published=($2='published')) ORDER BY data DESC NULLS LAST,id DESC LIMIT 31 OFFSET $3`, search, state, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var docs []Document
	for rows.Next() {
		d, e := scan(rows)
		if e != nil {
			return nil, e
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}
func queue(ctx context.Context, tx pgx.Tx, id int64, body string) error {
	_, e := tx.Exec(ctx, `INSERT INTO web.news_translation_job(news_id,locale,source_news) VALUES($1,'en',$2),($1,'fr',$2)
 ON CONFLICT(news_id,locale) DO UPDATE SET source_news=EXCLUDED.source_news,status='pending',attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL,model='',usage='{}',updated_at=now()`, id, body)
	return e
}
func (s *Store) Save(ctx context.Context, d *Document, actor string) error {
	candidate := *d
	if e := candidate.Validate(); e != nil {
		return e
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	changed := true
	if candidate.ID == 0 {
		e = tx.QueryRow(ctx, `INSERT INTO public.hram_news(data,news,url,chapter,published,updated_by) VALUES($1::date,$2,$3,$4,$5,$6::uuid) RETURNING id,revision`, candidate.Date, candidate.Body, candidate.URL, candidate.Chapter, candidate.Published, actor).Scan(&candidate.ID, &candidate.Revision)
	} else {
		var old string
		e = tx.QueryRow(ctx, `SELECT news FROM public.hram_news WHERE id=$1 AND revision=$2 FOR UPDATE`, candidate.ID, candidate.Revision).Scan(&old)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrConflict
		}
		if e != nil {
			return e
		}
		changed = old != candidate.Body
		e = tx.QueryRow(ctx, `UPDATE public.hram_news SET data=$2::date,news=$3,url=$4,chapter=$5,published=$6,updated_by=$7::uuid,updated_at=now(),revision=revision+1 WHERE id=$1 RETURNING revision`, candidate.ID, candidate.Date, candidate.Body, candidate.URL, candidate.Chapter, candidate.Published, actor).Scan(&candidate.Revision)
	}
	if e != nil {
		return e
	}
	if changed {
		if e = queue(ctx, tx, candidate.ID, candidate.Body); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	*d = candidate
	return nil
}
func (s *Store) Delete(ctx context.Context, id, revision int64) error {
	tag, e := s.Pool.Exec(ctx, `DELETE FROM public.hram_news WHERE id=$1 AND revision=$2`, id, revision)
	if e == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return e
}
func (s *Store) Retry(ctx context.Context, id, revision int64) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var body string
	e = tx.QueryRow(ctx, `SELECT news FROM public.hram_news WHERE id=$1 AND revision=$2 FOR UPDATE`, id, revision).Scan(&body)
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.news_translation_job(news_id,locale,source_news)
 SELECT $1,l.locale,$2 FROM (VALUES('en'),('fr')) l(locale) WHERE NOT EXISTS(SELECT 1 FROM web.news_translation t WHERE t.news_id=$1 AND t.locale=l.locale AND t.source_news=$2)
 ON CONFLICT(news_id,locale) DO UPDATE SET source_news=EXCLUDED.source_news,status='pending',attempts=0,retry_at=now(),last_error='',lease=NULL,lease_until=NULL WHERE news_translation_job.status='error'`, id, body)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
