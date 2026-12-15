package library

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
	"unicode"
	"unicode/utf8"
)

type textSlot struct {
	node   *xhtml.Node
	attr   int
	pieces int
}

var ErrNoText = errors.New("В статье нет текста для перевода. Изображения и файлы книг не переводятся.")

type Plan struct {
	Fields               []*xhtml.Node
	Slots                []textSlot
	Fragments            []string
	Characters, Requests int
}

func parse(raw string) (*xhtml.Node, error) {
	r := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div}
	ns, e := xhtml.ParseFragment(strings.NewReader(raw), r)
	for _, n := range ns {
		r.AppendChild(n)
	}
	return r, e
}
func splitText(s string) []string {
	r := []rune(s)
	out := []string{}
	for len(r) > 1800 {
		n := 1800
		for n > 900 && !unicode.IsSpace(r[n-1]) {
			n--
		}
		if n == 900 {
			n = 1800
		}
		out = append(out, string(r[:n]))
		r = r[n:]
	}
	if len(r) > 0 {
		out = append(out, string(r))
	}
	return out
}
func NewPlan(source string) (Plan, error) {
	p := Plan{}
	var fields []string
	if json.Unmarshal([]byte(source), &fields) != nil || len(fields) != 4 {
		return p, errors.New("invalid translation source")
	}
	fields[0] = html.EscapeString(fields[0])
	for _, raw := range fields {
		root, e := parse(raw)
		if e != nil {
			return p, e
		}
		p.Fields = append(p.Fields, root)
		add := func(n *xhtml.Node, attr int, s string) {
			if strings.TrimSpace(s) == "" {
				return
			}
			parts := splitText(s)
			p.Slots = append(p.Slots, textSlot{n, attr, len(parts)})
			p.Fragments = append(p.Fragments, parts...)
			p.Characters += utf8.RuneCountInString(s)
		}
		var walk func(*xhtml.Node)
		walk = func(n *xhtml.Node) {
			if n.Type == xhtml.TextNode {
				add(n, -1, n.Data)
			}
			if n.Type == xhtml.ElementNode && n.Data == "img" {
				for i, a := range n.Attr {
					if a.Key == "alt" {
						add(n, i, a.Val)
					}
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(root)
	}
	for i := 0; i < len(p.Fragments); {
		i += len(p.Chunk(i))
		p.Requests += 2
	}
	return p, nil
}
func (p Plan) Chunk(start int) []string {
	end, chars := start, 0
	for end < len(p.Fragments) && end-start < 80 {
		n := utf8.RuneCountInString(p.Fragments[end])
		if end > start && chars+n > 6000 {
			break
		}
		chars += n
		end++
	}
	return p.Fragments[start:end]
}
func (p Plan) Result(translated []string) ([]string, error) {
	if len(translated) != len(p.Fragments) {
		return nil, errors.New("incomplete translation")
	}
	offset := 0
	for _, slot := range p.Slots {
		value := strings.Join(translated[offset:offset+slot.pieces], "")
		offset += slot.pieces
		if slot.attr < 0 {
			slot.node.Data = value
		} else {
			slot.node.Attr[slot.attr].Val = value
		}
	}
	out := []string{}
	for i, n := range p.Fields {
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := xhtml.Render(&b, c); err != nil {
				return nil, err
			}
		}
		s := b.String()
		if i == 0 {
			s = html.UnescapeString(s)
		}
		out = append(out, s)
	}
	return out, nil
}
func translateChunk(ctx context.Context, c *news.Client, source []string, locale string, information ...bool) ([]string, news.Result, error) {
	var b strings.Builder
	for _, s := range source {
		b.WriteString("<div>")
		b.WriteString(html.EscapeString(s))
		b.WriteString("</div>")
	}
	translate := c.TranslateLibrary
	if len(information) > 0 && information[0] {
		translate = c.TranslateInformation
	}
	result, err := translate(ctx, b.String(), locale)
	if err != nil {
		return nil, result, err
	}
	root, err := parse(result.Body)
	if err != nil {
		return nil, result, err
	}
	out := []string{}
	for n := root.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != xhtml.ElementNode || n.Data != "div" {
			return nil, result, errors.New("invalid translation structure")
		}
		var text strings.Builder
		var walk func(*xhtml.Node)
		walk = func(n *xhtml.Node) {
			if n.Type == xhtml.TextNode {
				text.WriteString(n.Data)
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(n)
		out = append(out, text.String())
	}
	if len(out) != len(source) {
		return nil, result, errors.New("translation fragment count changed")
	}
	return out, result, nil
}
func (s *Store) Translations(ctx context.Context, kind, key string) ([]Translation, error) {
	t, _, fk := Table(kind)
	if t == "" {
		return nil, pgx.ErrNoRows
	}
	rows, err := s.Pool.Query(ctx, `SELECT l,coalesce(j.status,CASE WHEN t.locale IS NOT NULL THEN 'ready' ELSE 'missing' END),coalesce(jsonb_array_length(j.translated),0) FROM unnest(ARRAY['en','fr']) l LEFT JOIN `+t+`_translation t ON t.`+fk+`::text=$2 AND t.locale=l LEFT JOIN web.library_translation_job j ON j.kind=$1 AND j.entity_key=$2 AND j.locale=l ORDER BY l`, kind, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Translation{}
	for rows.Next() {
		var v Translation
		if err = rows.Scan(&v.Locale, &v.Status, &v.Done); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) Queue(ctx context.Context, kind, key, locale string, revision int64) error {
	if locale != "en" && locale != "fr" {
		return errors.New("unsupported locale")
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	r, err := read(ctx, tx, kind, key, true)
	if err != nil {
		return err
	}
	if r.Revision != revision {
		return ErrConflict
	}
	if (kind == "document" || kind == "information") && Plain(r.Body) == "" {
		return ErrNoText
	}
	_, err = tx.Exec(ctx, `INSERT INTO web.library_translation_job(kind,entity_key,locale,source) VALUES($1,$2,$3,$4) ON CONFLICT(kind,entity_key,locale) DO UPDATE SET source=excluded.source,status='pending',translated=CASE WHEN web.library_translation_job.source=excluded.source AND web.library_translation_job.status IN ('error','cancelled') THEN web.library_translation_job.translated ELSE '[]'::jsonb END,attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL WHERE web.library_translation_job.status NOT IN ('pending','working')`, kind, key, locale, r.Source())
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) Cancel(ctx context.Context, kind, key, locale string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE web.library_translation_job SET status='cancelled',lease=NULL,lease_until=NULL WHERE kind=$1 AND entity_key=$2 AND locale=$3 AND status IN ('pending','working')`, kind, key, locale)
	return err
}

type job struct {
	Kind, Key, Locale, Source, Lease string
	Translated                       []string
}

func (s *Store) claim(ctx context.Context) (job, error) {
	var j job
	var raw []byte
	if _, err := s.Pool.Exec(ctx, `UPDATE web.library_translation_job SET status='error',last_error='worker interrupted',lease=NULL,lease_until=NULL WHERE status='working' AND lease_until<now() AND attempts>=3`); err != nil {
		return j, err
	}
	err := s.Pool.QueryRow(ctx, `WITH candidate AS(SELECT kind,entity_key,locale FROM web.library_translation_job WHERE (status='pending' AND retry_at<=now()) OR (status='working' AND lease_until<now()) ORDER BY retry_at,entity_key,locale FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE web.library_translation_job j SET status='working',attempts=j.attempts+1,lease=gen_random_uuid(),lease_until=now()+interval '7 minutes' FROM candidate c WHERE j.kind=c.kind AND j.entity_key=c.entity_key AND j.locale=c.locale RETURNING j.kind,j.entity_key,j.locale,j.source,j.lease::text,j.translated`).Scan(&j.Kind, &j.Key, &j.Locale, &j.Source, &j.Lease, &raw)
	if err == nil {
		err = json.Unmarshal(raw, &j.Translated)
	}
	return j, err
}
func (s *Store) finish(ctx context.Context, j job, p Plan, chunk []string, result news.Result, failure error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	r, err := read(ctx, tx, j.Kind, j.Key, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if r.Source() != j.Source {
		return nil
	}
	message, status := "", "pending"
	if failure != nil {
		message = failure.Error()
		status = "error"
	} else {
		j.Translated = append(j.Translated, chunk...)
		if len(j.Translated) == len(p.Fragments) {
			status = "ready"
		}
	}
	if len(result.Usage) == 0 {
		result.Usage = json.RawMessage(`{}`)
	}
	raw, _ := json.Marshal(j.Translated)
	tag, err := tx.Exec(ctx, `UPDATE web.library_translation_job SET status=$6,translated=$7,attempts=CASE WHEN $8='' THEN 0 ELSE attempts END,last_error=$8,lease=NULL,lease_until=NULL,retry_at=now(),model=$9,usage=usage||jsonb_build_array($10::jsonb) WHERE kind=$1 AND entity_key=$2 AND locale=$3 AND source=$4 AND lease=$5::uuid`, j.Kind, j.Key, j.Locale, j.Source, j.Lease, status, raw, message, result.Model, result.Usage)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	if status == "ready" {
		fields, e := p.Result(j.Translated)
		if e != nil {
			return e
		}
		title, body, header, footer := fields[0], fields[1], fields[2], fields[3]
		switch j.Kind {
		case "information":
			_, err = tx.Exec(ctx, `INSERT INTO web.information_page_translation(page_path,locale,source_sha256,title,body) SELECT path,$2,source_sha256,$3,$4 FROM web.information_page WHERE path=$1 ON CONFLICT(page_path,locale) DO UPDATE SET source_sha256=excluded.source_sha256,title=excluded.title,body=excluded.body`, j.Key, j.Locale, title, Clean(body))
		case "section":
			_, err = tx.Exec(ctx, `INSERT INTO web.library_section_translation(section_id,locale,title) VALUES($1::integer,$2,$3) ON CONFLICT(section_id,locale) DO UPDATE SET title=excluded.title`, ID(j.Key), j.Locale, title)
		case "subsection":
			_, err = tx.Exec(ctx, `INSERT INTO web.library_subsection_translation(subsection_id,locale,title,header,footer) VALUES($1::integer,$2,$3,$4,$5) ON CONFLICT(subsection_id,locale) DO UPDATE SET title=excluded.title,header=excluded.header,footer=excluded.footer`, ID(j.Key), j.Locale, title, Clean(header), Clean(footer))
		case "entry":
			_, err = tx.Exec(ctx, `INSERT INTO web.library_entry_translation(entry_id,locale,title,search_text) VALUES($1::integer,$2,$3,coalesce((SELECT search_text FROM web.library_document_translation WHERE document_code=$4 AND locale=$2),'')) ON CONFLICT(entry_id,locale) DO UPDATE SET title=excluded.title,search_text=excluded.search_text`, ID(j.Key), j.Locale, title, r.DocumentCode)
		case "document":
			_, err = tx.Exec(ctx, `INSERT INTO web.library_document_translation(document_code,locale,title,body,search_text,note) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(document_code,locale) DO UPDATE SET title=excluded.title,body=excluded.body,search_text=excluded.search_text,note=excluded.note`, j.Key, j.Locale, title, Clean(body), Plain(body), map[string]string{"en": "Automatic translation of the Russian original, checked by an AI model.", "fr": "Traduction automatique de l’original russe, vérifiée par un modèle d’IA."}[j.Locale])
			if err == nil {
				_, err = tx.Exec(ctx, `UPDATE web.library_entry_translation t SET search_text=$3 FROM web.library_entry e WHERE e.id=t.entry_id AND e.document_code=$1 AND t.locale=$2`, j.Key, j.Locale, Plain(body))
			}
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func StartWorker(lc fx.Lifecycle, s *Store, c *news.Client) {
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
					j, err := s.claim(ctx)
					if errors.Is(err, pgx.ErrNoRows) {
						continue
					}
					if err != nil {
						log.Error().Err(err).Msg("Library translation queue failed")
						continue
					}
					p, err := NewPlan(j.Source)
					var chunk []string
					var result news.Result
					if err == nil && len(j.Translated) < len(p.Fragments) {
						jobCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
						chunk, result, err = translateChunk(jobCtx, c, p.Chunk(len(j.Translated)), j.Locale, j.Kind == "information")
						stop()
					}
					if err == nil && len(j.Translated) > len(p.Fragments) {
						err = errors.New("invalid saved translation progress")
					}
					if e := s.finish(ctx, j, p, chunk, result, err); e != nil {
						log.Error().Err(e).Msg("Library translation save failed")
						// Do not repeatedly pay for a chunk whose result cannot be stored.
						_, _ = s.Pool.Exec(ctx, `UPDATE web.library_translation_job SET status='error',last_error='translation result could not be saved',lease=NULL,lease_until=NULL WHERE kind=$1 AND entity_key=$2 AND locale=$3 AND lease=$4::uuid`, j.Kind, j.Key, j.Locale, j.Lease)
					}
				}
			}
		}()
		return nil
	}, OnStop: func(stop context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-stop.Done():
			return stop.Err()
		}
	}})
}

var Module = fx.Options(fx.Provide(NewStore, NewMedia), fx.Invoke(StartWorker))
