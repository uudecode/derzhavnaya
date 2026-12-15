package music

import (
	"Derzhavnaya/internal/news"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/url"
	"strings"
	"unicode/utf8"
)

var ErrConflict = errors.New("Запись уже изменена. Обновите страницу и сравните изменения.")
var ErrNotEmpty = errors.New("Удалить можно только пустой раздел или подраздел. Сначала перенесите его содержимое либо скройте раздел целиком.")

type Document struct {
	ID, ParentID, Position                                   int
	Revision                                                 int64
	Kind, Title, Body, LibraryURL, ItemKind, FileURL, Format string
	Size                                                     int64
	Published                                                bool
	Pages, MIDI, Audio                                       json.RawMessage
	Titles, Bodies                                           Text
	Status                                                   map[string]string
}
type Source struct{ Title, Body string }

func (d Document) Source() string { b, _ := json.Marshal(Source{d.Title, d.Body}); return string(b) }
func ValidURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || strings.ContainsAny(raw, "\r\n\\") {
		return false
	}
	return (strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") && u.Host == "") || ((u.Scheme == "https" || u.Scheme == "http") && u.Host != "")
}
func validText(s string, n int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && len(s) <= n
}
func (d *Document) Validate() error {
	if table(d.Kind) == "" || strings.TrimSpace(d.Title) == "" || !validText(d.Title, 3000) || !validText(d.Body, 100000) || d.Position < -1000000 || d.Position > 1000000 || d.ParentID < 0 {
		return errors.New("Проверьте название, текст, раздел и порядок.")
	}
	if !ValidURL(d.LibraryURL) || !ValidURL(d.FileURL) {
		return errors.New("Укажите ссылку https://… или путь внутри сайта /…")
	}
	if d.Kind != "section" && d.ParentID < 1 {
		return errors.New("Выберите родительский раздел.")
	}
	if d.Kind == "section" {
		d.Body = ""
	}
	if d.Kind == "subsection" {
		d.Body = news.Clean(d.Body)
	}
	if d.Kind == "item" {
		if d.ItemKind != "score" && d.ItemKind != "article" && d.ItemKind != "external" {
			return errors.New("Выберите тип материала.")
		}
		if d.Published && d.FileURL == "" {
			return errors.New("Перед публикацией загрузите ноты или укажите ссылку на материал.")
		}
		if d.Size < 0 || len(d.Format) > 20 {
			return errors.New("Некорректные сведения о файле.")
		}
		for _, raw := range []json.RawMessage{d.Pages, d.MIDI, d.Audio} {
			var files []struct {
				URL           string
				Width, Height int
			}
			if len(raw) == 0 || len(raw) > 200000 || json.Unmarshal(raw, &files) != nil || files == nil || len(files) > 100 {
				return errors.New("Проверьте список файлов (не более 100).")
			}
			for _, f := range files {
				if f.URL == "" || !ValidURL(f.URL) || f.Width < 0 || f.Height < 0 {
					return errors.New("Некорректная ссылка на файл.")
				}
			}
		}
	}
	return nil
}

type EditorStore struct{ Pool *pgxpool.Pool }

func NewEditorStore(p *pgxpool.Pool) *EditorStore { return &EditorStore{p} }
func table(kind string) string {
	switch kind {
	case "section":
		return "web.music_section"
	case "subsection":
		return "web.music_subsection"
	case "item":
		return "web.music_item"
	}
	return ""
}
func readDocument(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, kind string, id int, lock bool) (Document, error) {
	d := Document{Kind: kind, Status: map[string]string{}}
	tbl := table(kind)
	if tbl == "" {
		return d, pgx.ErrNoRows
	}
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	var raw []byte
	err := q.QueryRow(ctx, "SELECT to_jsonb(t) FROM "+tbl+" t WHERE id=$1"+suffix, id).Scan(&raw)
	if err != nil {
		return d, err
	}
	var row struct {
		ID                 int
		SectionID          int `json:"section_id"`
		SubsectionID       int `json:"subsection_id"`
		Position           int
		Revision           int64
		Published          bool
		Title              Text
		Body               string
		BodyTranslations   Text   `json:"body_translations"`
		LibraryURL         string `json:"library_url"`
		Kind               string
		FileURL            string `json:"file_url"`
		Format             string
		Size               int64
		Pages, MIDI, Audio json.RawMessage
		Description        Text
	}
	if err = json.Unmarshal(raw, &row); err != nil {
		return d, err
	}
	d.ID = row.ID
	d.Revision = row.Revision
	d.Published = row.Published
	d.Position = row.Position
	d.Titles = row.Title
	d.Title = row.Title["ru"]
	d.LibraryURL = row.LibraryURL
	d.ItemKind = row.Kind
	d.FileURL = row.FileURL
	d.Format = row.Format
	d.Size = row.Size
	d.Pages = row.Pages
	d.MIDI = row.MIDI
	d.Audio = row.Audio
	if kind == "subsection" {
		d.ParentID = row.SectionID
		d.Body = row.Body
		d.Bodies = row.BodyTranslations
	} else if kind == "item" {
		d.ParentID = row.SubsectionID
		d.Body = row.Description["ru"]
		d.Bodies = row.Description
	}
	return d, nil
}
func (s *EditorStore) Get(ctx context.Context, kind string, id int) (Document, error) {
	d, err := readDocument(ctx, s.Pool, kind, id, false)
	if err != nil {
		return d, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT locale,status FROM web.music_translation_job WHERE kind=$1 AND entity_id=$2`, kind, id)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var l, status string
		if err = rows.Scan(&l, &status); err != nil {
			return d, err
		}
		d.Status[l] = status
	}
	return d, rows.Err()
}
func (s *EditorStore) List(ctx context.Context) ([]Document, error) {
	out := []Document{}
	for _, kind := range []string{"section", "subsection", "item"} {
		rows, err := s.Pool.Query(ctx, "SELECT id FROM "+table(kind)+" ORDER BY position DESC,id")
		if err != nil {
			return nil, err
		}
		ids := []int{}
		for rows.Next() {
			var id int
			if err = rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			ids = append(ids, id)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			d, err := readDocument(ctx, s.Pool, kind, id, false)
			if err != nil {
				return nil, err
			}
			out = append(out, d)
		}
	}
	return out, nil
}
func queueMusic(ctx context.Context, tx pgx.Tx, d Document) error {
	_, err := tx.Exec(ctx, `INSERT INTO web.music_translation_job(kind,entity_id,locale,source) SELECT $1,$2,l,$3 FROM unnest(ARRAY['en','fr']) l ON CONFLICT(kind,entity_id,locale) DO UPDATE SET source=excluded.source,status='pending',attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL`, d.Kind, d.ID, d.Source())
	return err
}
func (s *EditorStore) Save(ctx context.Context, d *Document) error {
	next := *d
	rawBody := next.Body
	if err := next.Validate(); err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431908)`); err != nil {
		return err
	}
	changed := true
	titles := Text{"ru": next.Title, "en": "", "fr": ""}
	bodies := Text{"ru": next.Body}
	if next.ID > 0 {
		old, err := readDocument(ctx, tx, next.Kind, next.ID, true)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		if old.Revision != next.Revision {
			return ErrConflict
		}
		if strings.ReplaceAll(rawBody, "\r\n", "\n") == strings.ReplaceAll(old.Body, "\r\n", "\n") {
			next.Body = old.Body
		}
		changed = next.Source() != old.Source()
		if !changed {
			titles = old.Titles
			bodies = old.Bodies
		}
	}
	if changed {
		bodies = Text{"ru": next.Body}
	}
	if next.Kind == "section" {
		if next.ID == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO web.music_section(position,title,library_url,published) VALUES($1,$2,$3,$4) RETURNING id,revision`, next.Position, titles, next.LibraryURL, next.Published).Scan(&next.ID, &next.Revision)
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.music_section SET position=$2,title=$3,library_url=$4,published=$5,revision=revision+1 WHERE id=$1 RETURNING revision`, next.ID, next.Position, titles, next.LibraryURL, next.Published).Scan(&next.Revision)
		}
	} else if next.Kind == "subsection" {
		if next.ID == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO web.music_subsection(section_id,position,title,body,body_translations,published) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,revision`, next.ParentID, next.Position, titles, next.Body, bodies, next.Published).Scan(&next.ID, &next.Revision)
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.music_subsection SET section_id=$2,position=$3,title=$4,body=$5,body_translations=$6,published=$7,revision=revision+1 WHERE id=$1 RETURNING revision`, next.ID, next.ParentID, next.Position, titles, next.Body, bodies, next.Published).Scan(&next.Revision)
		}
	} else {
		args := []any{next.ParentID, next.Position, titles, next.ItemKind, next.FileURL, next.Format, next.Size, next.Pages, next.MIDI, next.Audio, bodies, next.Published}
		if next.ID == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO web.music_item(subsection_id,position,title,kind,file_url,format,size,pages,midi,audio,description,published,source_path,source_sha256) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'admin','') RETURNING id,revision`, args...).Scan(&next.ID, &next.Revision)
		} else {
			args = append(args, next.ID)
			err = tx.QueryRow(ctx, `UPDATE web.music_item SET subsection_id=$1,position=$2,title=$3,kind=$4,file_url=$5,format=$6,size=$7,pages=$8,midi=$9,audio=$10,description=$11,published=$12,revision=revision+1 WHERE id=$13 RETURNING revision`, args...).Scan(&next.Revision)
		}
	}
	if err != nil {
		return err
	}
	if changed {
		if err = queueMusic(ctx, tx, next); err != nil {
			return err
		}
	}
	if err = tx.Commit(ctx); err == nil {
		*d = next
	}
	return err
}
func (s *EditorStore) Delete(ctx context.Context, kind string, id int, revision int64) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431908)`); err != nil {
		return err
	}
	d, err := readDocument(ctx, tx, kind, id, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if d.Revision != revision {
		return ErrConflict
	}
	if kind != "item" {
		child, col := "web.music_subsection", "section_id"
		if kind == "subsection" {
			child, col = "web.music_item", "subsection_id"
		}
		var count int
		if err = tx.QueryRow(ctx, fmt.Sprintf("SELECT count(*) FROM %s WHERE %s=$1", child, col), id).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return ErrNotEmpty
		}
	}
	if _, err = tx.Exec(ctx, `DELETE FROM web.music_translation_job WHERE kind=$1 AND entity_id=$2`, kind, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM "+table(kind)+" WHERE id=$1", id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
