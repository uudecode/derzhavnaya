package prayers

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"unicode/utf8"
)

var ErrConflict = errors.New("Запись уже изменена в другом окне. Обновите страницу и сравните изменения.")
var ErrHeading = errors.New("После этого заголовка есть имена. Сначала перенесите их к другому заголовку или измените порядок. Для временного скрытия группы скройте заголовок.")

type Entry struct {
	Code, Kind, Type, Text, EN, FR string
	Position                       int
	Revision                       int64
	Published                      bool
}

func (e Entry) Validate() error {
	if (e.Kind != "living" && e.Kind != "departed") || (e.Type != "name" && e.Type != "heading") || strings.TrimSpace(e.Text) == "" || e.Position < -1000000 || e.Position > 1000000 {
		return errors.New("Проверьте список, тип записи, текст и порядок.")
	}
	for _, s := range []string{e.Text, e.EN, e.FR} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) || utf8.RuneCountInString(s) > 1000 {
			return errors.New("Текст должен быть не длиннее 1000 символов.")
		}
	}
	return nil
}

type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }

const fields = `e.code,e.list_kind,e.entry_type,e.original_text,e.position,e.revision,e.published,coalesce(en.text,''),coalesce(fr.text,'')`
const source = ` FROM web.prayer_entry e LEFT JOIN web.prayer_entry_translation en ON en.entry_code=e.code AND en.locale='en' LEFT JOIN web.prayer_entry_translation fr ON fr.entry_code=e.code AND fr.locale='fr'`

func scan(row pgx.Row) (Entry, error) {
	var e Entry
	err := row.Scan(&e.Code, &e.Kind, &e.Type, &e.Text, &e.Position, &e.Revision, &e.Published, &e.EN, &e.FR)
	return e, err
}
func (s *Store) List(ctx context.Context, kind string) ([]Entry, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+fields+source+` WHERE e.list_kind=$1 ORDER BY e.position,e.code`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		e, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (s *Store) Get(ctx context.Context, code string) (Entry, error) {
	return scan(s.Pool.QueryRow(ctx, `SELECT `+fields+source+` WHERE e.code=$1`, code))
}
func (s *Store) Save(ctx context.Context, e *Entry) error {
	d := *e
	if err := d.Validate(); err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Serialize list moves, inserts and deletes so source-line allocation stays unique.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431907)`); err != nil {
		return err
	}
	if d.Code == "" {
		d.Code = "prayer-" + uuid.NewString()
		err = tx.QueryRow(ctx, `INSERT INTO web.prayer_entry(code,list_kind,source_line,entry_type,original_text,position,published) SELECT $1,$2,coalesce(max(source_line),0)+1,$3,$4,$5,$6 FROM web.prayer_entry WHERE list_kind=$2 RETURNING revision`, d.Code, d.Kind, d.Type, d.Text, d.Position, d.Published).Scan(&d.Revision)
	} else {
		old, er := scan(tx.QueryRow(ctx, `SELECT `+fields+source+` WHERE e.code=$1 AND e.revision=$2 FOR UPDATE OF e`, d.Code, d.Revision))
		if errors.Is(er, pgx.ErrNoRows) {
			return ErrConflict
		}
		if er != nil {
			return er
		}
		if old.Type == "heading" && (d.Kind != old.Kind || d.Type != old.Type || d.Position != old.Position) {
			if err = checkHeading(ctx, tx, old); err != nil {
				return err
			}
		}
		// Never display an old translation beside an edited Russian name.
		if d.Text != old.Text {
			if d.EN == old.EN {
				d.EN = ""
			}
			if d.FR == old.FR {
				d.FR = ""
			}
		}
		err = tx.QueryRow(ctx, `UPDATE web.prayer_entry SET list_kind=$2,source_line=CASE WHEN list_kind<>$2 THEN (SELECT coalesce(max(source_line),0)+1 FROM web.prayer_entry WHERE list_kind=$2) ELSE source_line END,entry_type=$3,original_text=$4,position=$5,published=$6,revision=revision+1 WHERE code=$1 RETURNING revision`, d.Code, d.Kind, d.Type, d.Text, d.Position, d.Published).Scan(&d.Revision)
	}
	if err != nil {
		return err
	}
	for locale, text := range map[string]string{"en": d.EN, "fr": d.FR} {
		if strings.TrimSpace(text) == "" {
			_, err = tx.Exec(ctx, `DELETE FROM web.prayer_entry_translation WHERE entry_code=$1 AND locale=$2`, d.Code, locale)
		} else {
			_, err = tx.Exec(ctx, `INSERT INTO web.prayer_entry_translation(entry_code,locale,text) VALUES($1,$2,$3) ON CONFLICT(entry_code,locale) DO UPDATE SET text=excluded.text`, d.Code, locale, text)
		}
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(ctx); err == nil {
		*e = d
	}
	return err
}
func checkHeading(ctx context.Context, tx pgx.Tx, e Entry) error {
	var nextType string
	err := tx.QueryRow(ctx, `SELECT entry_type FROM web.prayer_entry WHERE list_kind=$1 AND (position,code)>($2,$3) ORDER BY position,code LIMIT 1`, e.Kind, e.Position, e.Code).Scan(&nextType)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if nextType == "name" {
		return ErrHeading
	}
	return nil
}
func (s *Store) Delete(ctx context.Context, code string, revision int64) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431907)`); err != nil {
		return err
	}
	e, err := scan(tx.QueryRow(ctx, `SELECT `+fields+source+` WHERE e.code=$1 AND e.revision=$2 FOR UPDATE OF e`, code, revision))
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if e.Type == "heading" {
		if err = checkHeading(ctx, tx, e); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `DELETE FROM web.prayer_entry_translation WHERE entry_code=$1`, code); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM web.prayer_entry WHERE code=$1`, code); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
