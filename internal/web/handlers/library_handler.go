package handlers

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html"
)

type libraryStore interface {
	ListLibrarySections(context.Context, string) ([]db.ListLibrarySectionsRow, error)
	ListLibrarySubsections(context.Context, db.ListLibrarySubsectionsParams) ([]db.ListLibrarySubsectionsRow, error)
	ListLibraryEntries(context.Context, db.ListLibraryEntriesParams) ([]db.ListLibraryEntriesRow, error)
	GetLibraryDocument(context.Context, db.GetLibraryDocumentParams) (db.GetLibraryDocumentRow, error)
	GetLibraryDocumentTrail(context.Context, db.GetLibraryDocumentTrailParams) ([]db.GetLibraryDocumentTrailRow, error)
}
type LibraryHandler struct {
	BaseHandler
	Store libraryStore
}

func NewLibraryHandler(q *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *LibraryHandler {
	return &LibraryHandler{BaseHandler: BaseHandler{DB: q, Cfg: cfg, Renderer: renderer, Translator: trans}, Store: q}
}
func (h *LibraryHandler) Register(r chi.Router) {
	r.Get("/lib", h.Catalogue)
	r.Get("/lib/", h.Catalogue)
	r.Get("/lib/section/{id}", h.Catalogue)
	r.Get("/lib/read/{code}", h.Article)
	for _, path := range []string{"/thoughts", "/thought", "/thought/", "/mysli.html"} {
		r.Get(path, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/lib/section/13", http.StatusPermanentRedirect)
		})
	}
}
func librarySectionURL(id int32) string { return fmt.Sprintf("/lib/section/%d", id) }
func librarySubsectionURL(section, sub int32) string {
	return fmt.Sprintf("/lib/section/%d?sub=%d", section, sub)
}

func (h *LibraryHandler) Catalogue(w http.ResponseWriter, r *http.Request) {
	const pageSize = 30
	lang := GetLangFromCtx(r).String()
	v := viewmodel.LibraryView{Title: h.T(r, "menu.item.lib"), TitleLang: lang, ContentLang: "ru", Search: strings.TrimSpace(r.URL.Query().Get("q")), SearchAction: "/lib", RussianNotice: lang != "ru" && r.URL.Query().Get("q") == ""}
	if !utf8.ValidString(v.Search) || utf8.RuneCountInString(v.Search) > 200 {
		http.Error(w, "Search too long", 400)
		return
	}
	p := db.ListLibraryEntriesParams{Locale: lang, Search: v.Search, PageLimit: pageSize + 1}
	page := int32(1)
	for key, target := range map[string]*int32{"page": &page, "sub": &p.SubsectionID} {
		if raw := r.URL.Query().Get(key); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || n == 0 || (key == "page" && (n < 1 || n > 1000000)) {
				http.Error(w, "Invalid parameter", 400)
				return
			}
			*target = int32(n)
		}
	}
	if raw := chi.URLParam(r, "id"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 1 {
			http.NotFound(w, r)
			return
		}
		p.SectionID = int32(n)
	}
	if p.SectionID == 0 && p.SubsectionID != 0 {
		http.Error(w, "Subsection requires section", 400)
		return
	}
	sections, err := h.Store.ListLibrarySections(r.Context(), lang)
	if err != nil {
		h.libraryError(w, err)
		return
	}
	found := p.SectionID == 0
	for _, s := range sections {
		target := librarySectionURL(s.ID)
		if s.Url != "" {
			target = s.Url
		}
		if s.ItemCount > 0 || s.Url != "" {
			v.Sections = append(v.Sections, viewmodel.LibraryLink{Title: s.Title, Lang: s.TitleLang, URL: target, Count: s.ItemCount})
		}
		if s.ID == p.SectionID {
			found = true
			v.Title, v.TitleLang = s.Title, s.TitleLang
			v.SearchAction = librarySectionURL(s.ID)
			v.RussianNotice = lang != "ru" && s.TitleLang == "ru"
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	v.SectionID, v.SubsectionID = p.SectionID, p.SubsectionID
	v.Root = p.SectionID == 0 && v.Search == ""
	if v.Root && page != 1 {
		http.NotFound(w, r)
		return
	}
	if p.SectionID != 0 {
		subs, err := h.Store.ListLibrarySubsections(r.Context(), db.ListLibrarySubsectionsParams{Locale: lang, SectionID: p.SectionID})
		if err != nil {
			h.libraryError(w, err)
			return
		}
		found = p.SubsectionID == 0
		for _, s := range subs {
			v.Subsections = append(v.Subsections, viewmodel.LibraryLink{Title: s.Title, Lang: s.TitleLang, URL: librarySubsectionURL(p.SectionID, s.ID), Count: s.ItemCount})
			if s.ID == p.SubsectionID {
				found = true
				v.Trail = append(v.Trail, viewmodel.LibraryLink{Title: v.Title, Lang: v.TitleLang, URL: librarySectionURL(p.SectionID)})
				v.Title, v.TitleLang = s.Title, s.TitleLang
				v.ContentLang = s.TitleLang
				v.RussianNotice = lang != "ru" && s.TitleLang == "ru"
				v.Header = template.HTML(render.LibraryPolicy.Sanitize(s.Header))
				v.Footer = template.HTML(render.LibraryPolicy.Sanitize(s.Footer))
			}
		}
		if !found {
			http.NotFound(w, r)
			return
		}
	}
	if !v.Root {
		p.PageOffset = (page - 1) * pageSize
		rows, err := h.Store.ListLibraryEntries(r.Context(), p)
		if err != nil {
			h.libraryError(w, err)
			return
		}
		if len(rows) == 0 && page > 1 {
			http.NotFound(w, r)
			return
		}
		pageURL := func(number int32) string {
			q := url.Values{"page": {strconv.Itoa(int(number))}}
			if v.Search != "" {
				q.Set("q", v.Search)
			}
			if p.SubsectionID != 0 {
				q.Set("sub", strconv.Itoa(int(p.SubsectionID)))
			}
			return v.SearchAction + "?" + q.Encode()
		}
		if len(rows) > pageSize {
			v.NextURL = pageURL(page + 1)
			rows = rows[:pageSize]
		}
		if page > 1 {
			v.PreviousURL = pageURL(page - 1)
		}
		for _, row := range rows {
			item := viewmodel.LibraryItem{Title: row.Title, Lang: row.ContentLang, SubsectionLang: row.SubsectionLang, URL: row.Url, Kind: row.Kind, Format: row.Format, SubsectionTitle: row.SubsectionTitle, SubsectionURL: librarySubsectionURL(row.SectionID, row.SubsectionID)}
			if row.Size > 0 {
				item.Size = fmt.Sprintf("%.1f MB", float64(row.Size)/(1024*1024))
				if row.Size < 1024*1024 {
					item.Size = fmt.Sprintf("%d KB", (row.Size+1023)/1024)
				}
			}
			if v.Search != "" {
				item.Excerpt = row.Excerpt
			}
			v.Items = append(v.Items, item)
			if lang != "ru" && row.ContentLang == "ru" {
				v.RussianNotice = true
			}
		}
		if p.SectionID == 0 {
			v.Title = h.T(r, "library.results")
		}
	}
	h.RenderPage(w, r, "library.html", v)
}

func (h *LibraryHandler) Article(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	lang := GetLangFromCtx(r).String()
	doc, err := h.Store.GetLibraryDocument(r.Context(), db.GetLibraryDocumentParams{Code: code, Locale: lang})
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.libraryError(w, err)
		return
	}
	v := viewmodel.LibraryView{Title: doc.Title, TitleLang: doc.ContentLang, ContentLang: doc.ContentLang, TranslationNote: doc.TranslationNote, Reader: true, RussianNotice: lang != "ru" && doc.ContentLang == "ru", SourceURL: newsLink("/"+doc.SourcePath, nil)}
	v.Body, v.Contents = libraryArticle(doc.Body)
	trail, err := h.Store.GetLibraryDocumentTrail(r.Context(), db.GetLibraryDocumentTrailParams{Code: pgtype.Text{String: code, Valid: true}, Locale: lang})
	if err != nil {
		h.libraryError(w, err)
		return
	}
	if len(trail) > 0 {
		t := trail[0]
		v.SectionID, v.SubsectionID = t.SectionID, t.SubsectionID
		v.Trail = []viewmodel.LibraryLink{{Title: t.SectionTitle, Lang: t.SectionLang, URL: librarySectionURL(t.SectionID)}, {Title: t.SubsectionTitle, Lang: t.SubsectionLang, URL: librarySubsectionURL(t.SectionID, t.SubsectionID)}}
	}
	h.RenderPage(w, r, "library.html", v)
}

func libraryArticle(raw string) (template.HTML, []viewmodel.LibraryLink) {
	doc, err := html.Parse(strings.NewReader(render.LibraryPolicy.Sanitize(raw)))
	if err != nil {
		return "", nil
	}
	var body *html.Node
	used := map[string]bool{}
	var walk func(*html.Node, func(*html.Node))
	walk = func(n *html.Node, f func(*html.Node)) {
		f(n)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, f)
		}
	}
	walk(doc, func(n *html.Node) {
		if n.Data == "body" {
			body = n
		}
		for _, a := range n.Attr {
			if a.Key == "id" {
				used[a.Val] = true
			}
		}
	})
	var toc []viewmodel.LibraryLink
	if body == nil {
		return "", nil
	}
	counter := 0
	walk(body, func(n *html.Node) {
		if n.Type != html.ElementNode || len(n.Data) != 2 || n.Data[0] != 'h' || n.Data[1] < '1' || n.Data[1] > '6' {
			return
		}
		var text strings.Builder
		walk(n, func(c *html.Node) {
			if c.Type == html.TextNode {
				text.WriteString(c.Data)
				text.WriteByte(' ')
			}
		})
		title := strings.Join(strings.Fields(text.String()), " ")
		if title == "" || utf8.RuneCountInString(title) > 240 {
			return
		}
		id := ""
		for _, a := range n.Attr {
			if a.Key == "id" {
				id = a.Val
			}
		}
		if id == "" {
			for {
				counter++
				id = fmt.Sprintf("chapter-%d", counter)
				if !used[id] {
					break
				}
			}
			used[id] = true
			n.Attr = append(n.Attr, html.Attribute{Key: "id", Val: id})
		}
		toc = append(toc, viewmodel.LibraryLink{Title: title, URL: "#" + id})
	})
	var out strings.Builder
	for n := body.FirstChild; n != nil; n = n.NextSibling {
		_ = html.Render(&out, n)
	}
	if len(toc) < 2 {
		toc = nil
	}
	return template.HTML(out.String()), toc
}
func (h *LibraryHandler) libraryError(w http.ResponseWriter, err error) {
	log.Error().Err(err).Msg("Failed to load library")
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
