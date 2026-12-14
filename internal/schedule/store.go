package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{Pool: p} }

const columns = `id,revision,kind,COALESCE(day::text,''),title,notes,published,services,source_hash`

func scan(row pgx.Row) (Document, error) {
	var d Document
	var raw []byte
	err := row.Scan(&d.ID, &d.Revision, &d.Kind, &d.Date, &d.Title, &d.Notes, &d.Published, &raw, &d.Hash)
	if err == nil {
		err = json.Unmarshal(raw, &d.Services)
	}
	return d, err
}
func (s *Store) Get(ctx context.Context, id int64) (Document, error) {
	d, err := scan(s.Pool.QueryRow(ctx, `SELECT `+columns+` FROM web.schedule_document WHERE id=$1`, id))
	if err == nil {
		err = s.translations(ctx, &d)
	}
	return d, err
}
func (s *Store) List(ctx context.Context, from, to string, admin bool) ([]Document, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+columns+` FROM web.schedule_document WHERE ($3 OR published) AND (kind='intro' OR (day >= $1::date AND day < $2::date)) ORDER BY kind DESC,day,id`, from, to, admin)
	if err != nil {
		return nil, err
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
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range docs {
		if err = s.translations(ctx, &docs[i]); err != nil {
			return nil, err
		}
	}
	return docs, nil
}
func (s *Store) translations(ctx context.Context, d *Document) error {
	rows, err := s.Pool.Query(ctx, `SELECT locale,status,last_error,model,attempts,body,usage FROM web.schedule_translation WHERE document_id=$1 AND source_hash=$2 ORDER BY locale`, d.ID, d.Hash)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var t Translation
		var body []byte
		if err = rows.Scan(&t.Locale, &t.Status, &t.Error, &t.Model, &t.Attempts, &body, &t.Usage); err != nil {
			return err
		}
		if len(body) > 0 {
			if err = json.Unmarshal(body, &t.Text); err != nil {
				return err
			}
		}
		d.Translations = append(d.Translations, t)
	}
	return rows.Err()
}
func queue(ctx context.Context, tx pgx.Tx, d Document) error {
	_, err := tx.Exec(ctx, `INSERT INTO web.schedule_translation(document_id,locale,source_hash) VALUES($1,'en',$2),($1,'fr',$2)
 ON CONFLICT(document_id,locale) DO UPDATE SET source_hash=EXCLUDED.source_hash,status='pending',body=NULL,attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL,model='',usage='{}',updated_at=now()
 WHERE schedule_translation.source_hash<>EXCLUDED.source_hash`, d.ID, d.Hash)
	return err
}
func save(ctx context.Context, tx pgx.Tx, d *Document, actor string) error {
	raw, _ := json.Marshal(d.Services)
	if d.ID == 0 {
		err := tx.QueryRow(ctx, `INSERT INTO web.schedule_document(kind,day,title,notes,published,services,source_hash,updated_by) VALUES($1,NULLIF($2,'')::date,$3,$4,$5,$6,$7,$8::uuid) RETURNING id,revision`, d.Kind, d.Date, d.Title, d.Notes, d.Published, raw, d.Hash, actor).Scan(&d.ID, &d.Revision)
		if err != nil {
			return err
		}
	} else {
		err := tx.QueryRow(ctx, `UPDATE web.schedule_document SET day=NULLIF($3,'')::date,title=$4,notes=$5,published=$6,services=$7,source_hash=$8,revision=revision+1,updated_by=$9::uuid,updated_at=now() WHERE id=$1 AND revision=$2 AND kind=$10 RETURNING revision`, d.ID, d.Revision, d.Date, d.Title, d.Notes, d.Published, raw, d.Hash, actor, d.Kind).Scan(&d.Revision)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
	}
	return queue(ctx, tx, *d)
}
func (s *Store) Save(ctx context.Context, d *Document, actor string) error {
	if err := d.Validate(); err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	candidate := *d
	if err = save(ctx, tx, &candidate, actor); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	*d = candidate
	return nil
}
func (s *Store) Delete(ctx context.Context, id, revision int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM web.schedule_document WHERE id=$1 AND revision=$2 AND kind='day'`, id, revision)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return err
}
func (s *Store) Retry(ctx context.Context, id int64) error {
	_, err := s.Pool.Exec(ctx, `UPDATE web.schedule_translation SET status='pending',attempts=0,retry_at=now(),last_error='',lease=NULL,lease_until=NULL WHERE document_id=$1 AND status='error'`, id)
	return err
}
func (s *Store) CopyWeek(ctx context.Context, from, to, actor string) error {
	start, e := time.Parse("2006-01-02", from)
	if e != nil {
		return e
	}
	target, e := time.Parse("2006-01-02", to)
	if e != nil {
		return e
	}
	if target.Year() < 2000 || target.Year() > 2100 {
		return errors.New("Дата вне допустимого диапазона")
	}
	tx, err := s.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT `+columns+` FROM web.schedule_document WHERE kind='day' AND day >= $1 AND day < $2 ORDER BY day`, start, start.AddDate(0, 0, 7))
	if err != nil {
		return err
	}
	var docs []Document
	for rows.Next() {
		d, e := scan(rows)
		if e != nil {
			rows.Close()
			return e
		}
		docs = append(docs, d)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return errors.New("В исходной неделе нет записей")
	}
	for _, d := range docs {
		date, _ := time.Parse("2006-01-02", d.Date)
		d.ID = 0
		d.Revision = 0
		d.Published = false
		d.Date = target.AddDate(0, 0, int(date.Sub(start).Hours()/24)).Format("2006-01-02")
		if err = d.Validate(); err != nil {
			return err
		}
		if err = save(ctx, tx, &d, actor); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func IsDuplicate(err error) bool {
	var e *pgconn.PgError
	return errors.As(err, &e) && e.Code == "23505"
}
