package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/render"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/html"
)

var ErrConflict = errors.New("Запись уже изменена. Обновите страницу и сравните изменения.")
var ErrNotEmpty = errors.New("Сначала перенесите содержимое раздела. Статьи сохраняются отдельно: для снятия с сайта используйте скрытие.")

type Record struct {
	Kind, Key, Title, Body, Header, Footer, URL, DocumentCode, EntryKind, Format, SearchText string
	ParentID, Position                                                                       int
	Size, Revision                                                                           int64
	Published                                                                                bool
}
type Translation struct {
	Locale, Status string
	Done           int
}
type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }
func Table(kind string) (string, string, string) {
	switch kind {
	case "section":
		return "web.library_section", "id", "section_id"
	case "subsection":
		return "web.library_subsection", "id", "subsection_id"
	case "entry":
		return "web.library_entry", "id", "entry_id"
	case "document":
		return "web.library_document", "code", "document_code"
	case "information":
		return "web.information_page", "path", "page_path"
	}
	return "", "", ""
}
func Plain(raw string) string {
	n, _ := html.Parse(strings.NewReader(raw))
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
func Clean(raw string) string { return render.LibraryPolicy.Sanitize(raw) }
func (r Record) Source() string {
	b, _ := json.Marshal([]string{r.Title, r.Body, r.Header, r.Footer})
	return string(b)
}
func (r *Record) Validate() error {
	t, _, _ := Table(r.Kind)
	if t == "" || strings.TrimSpace(r.Title) == "" || len(r.Title) > 3000 || r.Position < -1000000 || r.Position > 1000000 || r.Size < 0 || len(r.Format) > 20 {
		return errors.New("Проверьте название, размер и порядок.")
	}
	for _, s := range []string{r.Title, r.Body, r.Header, r.Footer, r.URL, r.DocumentCode, r.Format} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) || len(s) > 4<<20 {
			return errors.New("Некорректный текст или объём больше 4 МБ.")
		}
	}
	if !music.ValidURL(r.URL) {
		return errors.New("Укажите ссылку https://… или путь /… внутри сайта.")
	}
	if (r.Kind == "entry" || r.Kind == "subsection") && r.ParentID < 1 {
		return errors.New("Выберите родительский раздел.")
	}
	if r.Kind == "information" && (r.Key == "" || !strings.HasPrefix(r.Key, "/") || r.Revision < 1) {
		return errors.New("Выберите существующую страницу сайта.")
	}
	if r.Kind != "document" && r.Kind != "information" {
		r.Body = ""
	}
	if r.Kind != "subsection" {
		r.Header = ""
		r.Footer = ""
	}
	r.Body = Clean(r.Body)
	r.Header = Clean(r.Header)
	r.Footer = Clean(r.Footer)
	if ((r.Kind == "document" && r.Published) || r.Kind == "information") && strings.TrimSpace(r.Body) == "" {
		return errors.New("Опубликованная статья не может быть пустой.")
	}
	if r.Kind == "entry" {
		switch r.EntryKind {
		case "article", "answer", "file", "audio", "external", "note", "missing":
		default:
			return errors.New("Выберите тип материала.")
		}
		if r.DocumentCode != "" {
			r.URL = "/lib/read/" + r.DocumentCode
		}
		if r.Published && r.EntryKind != "note" && r.EntryKind != "missing" && r.URL == "" {
			return errors.New("Добавьте файл, статью или ссылку перед публикацией.")
		}
	}
	return nil
}

type queryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func read(ctx context.Context, q queryer, kind, key string, lock bool) (Record, error) {
	r := Record{Kind: kind, Key: key}
	t, col, _ := Table(kind)
	if t == "" {
		return r, pgx.ErrNoRows
	}
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	var raw []byte
	err := q.QueryRow(ctx, "SELECT to_jsonb(t) FROM "+t+" t WHERE "+col+"::text=$1"+suffix, key).Scan(&raw)
	if err != nil {
		return r, err
	}
	var row struct {
		Title, Body, Header, Footer, URL, Kind, Format string
		DocumentCode                                   *string `json:"document_code"`
		SectionID                                      int     `json:"section_id"`
		SubsectionID                                   int     `json:"subsection_id"`
		Position                                       int     `json:"sort_order"`
		SearchText                                     string  `json:"search_text"`
		Size, Revision                                 int64
		Published                                      bool
	}
	if err = json.Unmarshal(raw, &row); err != nil {
		return r, err
	}
	r.Title = row.Title
	r.Body = row.Body
	r.Header = row.Header
	r.Footer = row.Footer
	r.URL = row.URL
	r.EntryKind = row.Kind
	r.Format = row.Format
	r.Size = row.Size
	r.Revision = row.Revision
	r.Published = row.Published
	if kind == "information" {
		r.Published = true // Fixed public pages have no draft or delete action.
	}
	r.Position = row.Position
	r.SearchText = row.SearchText
	if row.DocumentCode != nil {
		r.DocumentCode = *row.DocumentCode
	}
	r.ParentID = row.SectionID
	if kind == "entry" {
		r.ParentID = row.SubsectionID
	}
	return r, nil
}
func (s *Store) Get(ctx context.Context, kind, key string) (Record, error) {
	return read(ctx, s.Pool, kind, key, false)
}

// Lists omit book bodies. Only one selected document is loaded into an edit form.
func (s *Store) List(ctx context.Context, kind, search string, offset, limit int) ([]Record, error) {
	t, col, _ := Table(kind)
	if t == "" {
		return nil, pgx.ErrNoRows
	}
	parent, pos := "0", "0"
	if kind == "subsection" {
		parent = "section_id"
	}
	if kind == "entry" {
		parent = "subsection_id"
	}
	if kind != "document" && kind != "information" {
		pos = "sort_order"
	}
	published := "published"
	if kind == "information" {
		published = "true"
	}
	rows, err := s.Pool.Query(ctx, fmt.Sprintf("SELECT %s::text,title,%s,revision,%s,%s FROM %s WHERE $1='' OR strpos(lower(title),lower($1))>0 ORDER BY 6 DESC,lower(title),%s LIMIT $2 OFFSET $3", col, published, parent, pos, t, col), search, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Record{}
	for rows.Next() {
		r := Record{Kind: kind}
		if err = rows.Scan(&r.Key, &r.Title, &r.Published, &r.Revision, &r.ParentID, &r.Position); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) Save(ctx context.Context, r *Record) error {
	next := *r
	raw := next
	if err := next.Validate(); err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(73431909)"); err != nil {
		return err
	}
	changed := true
	var old Record
	if next.Key != "" {
		old, err = read(ctx, tx, next.Kind, next.Key, true)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		if old.Revision != next.Revision {
			return ErrConflict
		}
		preserve := func(input, previous string, cleaned *string) {
			if strings.ReplaceAll(input, "\r\n", "\n") == strings.ReplaceAll(previous, "\r\n", "\n") {
				*cleaned = previous
			}
		}
		preserve(raw.Body, old.Body, &next.Body)
		preserve(raw.Header, old.Header, &next.Header)
		preserve(raw.Footer, old.Footer, &next.Footer)
		changed = old.Source() != next.Source()
	}
	if next.Kind == "entry" && next.DocumentCode != "" {
		var text string
		if err = tx.QueryRow(ctx, "SELECT search_text FROM web.library_document WHERE code=$1", next.DocumentCode).Scan(&text); err != nil {
			return errors.New("Выберите существующую статью.")
		}
		next.SearchText = text
	} else if next.Kind == "entry" && old.DocumentCode != next.DocumentCode {
		next.SearchText = ""
	} else if next.Kind == "entry" {
		next.SearchText = old.SearchText
	}
	isNew := next.Key == ""
	switch next.Kind {
	case "information":
		// The route and original source path are immutable. Only a changed source
		// gets a new fingerprint; opening/saving an old page preserves it exactly.
		if changed {
			hash := sha256.Sum256([]byte(next.Source()))
			err = tx.QueryRow(ctx, `UPDATE web.information_page SET title=$2,body=$3,source_sha256=$4,revision=revision+1 WHERE path=$1 RETURNING revision`, next.Key, next.Title, next.Body, hex.EncodeToString(hash[:])).Scan(&next.Revision)
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.information_page SET revision=revision+1 WHERE path=$1 RETURNING revision`, next.Key).Scan(&next.Revision)
		}
	case "section":
		if isNew {
			err = tx.QueryRow(ctx, `INSERT INTO web.library_section(title,sort_order,url,published) VALUES($1,$2,$3,$4) RETURNING id::text,revision`, next.Title, next.Position, next.URL, next.Published).Scan(&next.Key, &next.Revision)
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.library_section SET title=$2,sort_order=$3,url=$4,published=$5,revision=revision+1 WHERE id::text=$1 RETURNING revision`, next.Key, next.Title, next.Position, next.URL, next.Published).Scan(&next.Revision)
		}
	case "subsection":
		if isNew {
			err = tx.QueryRow(ctx, `INSERT INTO web.library_subsection(section_id,title,sort_order,header,footer,published) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text,revision`, next.ParentID, next.Title, next.Position, next.Header, next.Footer, next.Published).Scan(&next.Key, &next.Revision)
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.library_subsection SET section_id=$2,title=$3,sort_order=$4,header=$5,footer=$6,published=$7,revision=revision+1 WHERE id::text=$1 RETURNING revision`, next.Key, next.ParentID, next.Title, next.Position, next.Header, next.Footer, next.Published).Scan(&next.Revision)
		}
	case "entry":
		args := []any{next.ParentID, next.Title, next.EntryKind, next.URL, next.DocumentCode, next.Format, next.Size, next.SearchText, next.Position, next.Published}
		if isNew {
			err = tx.QueryRow(ctx, `INSERT INTO web.library_entry(subsection_id,title,kind,url,document_code,format,size,search_text,sort_order,published) VALUES($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,$9,$10) RETURNING id::text,revision`, args...).Scan(&next.Key, &next.Revision)
		} else {
			args = append(args, next.Key)
			err = tx.QueryRow(ctx, `UPDATE web.library_entry SET subsection_id=$1,title=$2,kind=$3,url=$4,document_code=NULLIF($5,''),format=$6,size=$7,search_text=$8,sort_order=$9,published=$10,revision=revision+1 WHERE id::text=$11 RETURNING revision`, args...).Scan(&next.Revision)
		}
	case "document":
		next.SearchText = Plain(next.Body)
		if !isNew && next.Body == old.Body {
			next.SearchText = old.SearchText
		}
		if isNew {
			next.Key = "article-" + uuid.NewString()
			hash := sha256.Sum256([]byte(next.Body))
			_, err = tx.Exec(ctx, `INSERT INTO web.library_document(code,source_path,source_sha256,title,body,search_text,published) VALUES($1,$2,$3,$4,$5,$6,$7)`, next.Key, "admin/"+next.Key, hex.EncodeToString(hash[:]), next.Title, next.Body, next.SearchText, next.Published)
			next.Revision = 1
		} else {
			err = tx.QueryRow(ctx, `UPDATE web.library_document SET title=$2,body=$3,search_text=$4,published=$5,revision=revision+1 WHERE code=$1 RETURNING revision`, next.Key, next.Title, next.Body, next.SearchText, next.Published).Scan(&next.Revision)
		}
	}
	if err != nil {
		return err
	}
	if !isNew && next.Kind == "entry" && next.DocumentCode != old.DocumentCode {
		_, err = tx.Exec(ctx, `UPDATE web.library_entry_translation t SET search_text=coalesce((SELECT d.search_text FROM web.library_document_translation d WHERE d.document_code=$2 AND d.locale=t.locale),'') WHERE t.entry_id::text=$1`, next.Key, next.DocumentCode)
		if err != nil {
			return err
		}
	}
	if changed && !isNew {
		t, _, fk := Table(next.Kind)
		if _, err = tx.Exec(ctx, "DELETE FROM "+t+"_translation WHERE "+fk+"::text=$1", next.Key); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE web.library_translation_job SET status='cancelled',translated='[]',lease=NULL,lease_until=NULL WHERE kind=$1 AND entity_key=$2`, next.Kind, next.Key); err != nil {
			return err
		}
		if next.Kind == "document" { // Search excerpts must never refer to the superseded text.
			if _, err = tx.Exec(ctx, `UPDATE web.library_entry SET search_text=$2 WHERE document_code=$1`, next.Key, next.SearchText); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `UPDATE web.library_entry_translation t SET search_text='' FROM web.library_entry e WHERE e.id=t.entry_id AND e.document_code=$1`, next.Key); err != nil {
				return err
			}
		}
	}
	if err = tx.Commit(ctx); err == nil {
		*r = next
	}
	return err
}
func (s *Store) Delete(ctx context.Context, kind, key string, revision int64) error {
	if kind == "document" || kind == "information" {
		return ErrNotEmpty
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(73431909)"); err != nil {
		return err
	}
	r, err := read(ctx, tx, kind, key, true)
	if err != nil {
		return err
	}
	if r.Revision != revision {
		return ErrConflict
	}
	if kind == "section" || kind == "subsection" {
		child, fk := "web.library_subsection", "section_id"
		if kind == "subsection" {
			child, fk = "web.library_entry", "subsection_id"
		}
		var count int
		if err = tx.QueryRow(ctx, "SELECT count(*) FROM "+child+" WHERE "+fk+"::text=$1", key).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return ErrNotEmpty
		}
	}
	t, col, fk := Table(kind)
	if t == "" {
		return pgx.ErrNoRows
	}
	for _, sql := range []string{"DELETE FROM " + t + "_translation WHERE " + fk + "::text=$1", "DELETE FROM " + t + " WHERE " + col + "::text=$1"} {
		if _, err = tx.Exec(ctx, sql, key); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, "DELETE FROM web.library_translation_job WHERE kind=$1 AND entity_key=$2", kind, key)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func ID(key string) int { n, _ := strconv.Atoi(key); return n }
