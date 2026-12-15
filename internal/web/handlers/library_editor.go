package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/library"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"context"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type libraryEditorStore interface {
	Get(context.Context, string, string) (library.Record, error)
	List(context.Context, string, string, int, int) ([]library.Record, error)
	Save(context.Context, *library.Record) error
	Delete(context.Context, string, string, int64) error
	Translations(context.Context, string, string) ([]library.Translation, error)
	Queue(context.Context, string, string, string, int64) error
	Cancel(context.Context, string, string, string) error
}
type libraryMedia interface {
	Upload(context.Context, []byte, string) (music.Asset, error)
}
type LibraryEditor struct {
	BaseHandler
	Store libraryEditorStore
	Media libraryMedia
}

func NewLibraryEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *library.Store, m *library.Media) *LibraryEditor {
	return &LibraryEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Media: m}
}

type libraryEditorView struct {
	Title, Kind, Search, Error, PublicURL, Previous, Next string
	Doc                                                   library.Record
	Items, Parents, Documents                             []library.Record
	Translations                                          []library.Translation
	Body, Header, Footer                                  template.HTML
	Characters, Requests, Fragments                       int
	Saved                                                 bool
}

func (libraryEditorView) ActiveMenuURL() string { return "/admin/library" }
func (h *LibraryEditor) Register(r chi.Router) {
	r.Route("/admin/library", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.Edit)
		r.Get("/{kind}/{key}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/upload", h.Upload)
		r.Post("/{kind}/{key}/delete", h.Delete)
		r.Post("/{kind}/{key}/translate", h.Translate)
		r.Post("/{kind}/{key}/cancel", h.Cancel)
	})
}
func libraryAdminURL(kind, key string) string {
	return "/admin/library/" + kind + "/" + url.PathEscape(key)
}
func libraryKind(kind string) bool {
	t, _, _ := library.Table(kind)
	return t != "" && kind != "information"
}
func (h *LibraryEditor) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, library.ErrNoText) {
		http.Error(w, err.Error(), 400)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, library.ErrConflict) || errors.Is(err, library.ErrNotEmpty) {
		http.Error(w, err.Error(), 409)
		return
	}
	log.Error().Err(err).Msg("Library editor failed")
	http.Error(w, "Не удалось выполнить действие.", 500)
}
func (h *LibraryEditor) List(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if !libraryKind(kind) {
		kind = "entry"
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 1000 {
		http.Error(w, "Search too long", 400)
		return
	}
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		var err error
		page, err = strconv.Atoi(raw)
		if err != nil || page < 1 || page > 100000 {
			http.Error(w, "Invalid page", 400)
			return
		}
	}
	rows, err := h.Store.List(r.Context(), kind, search, (page-1)*50, 51)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	v := libraryEditorView{Title: "Редактор библиотеки", Kind: kind, Search: search, Items: rows, Saved: r.URL.Query().Get("saved") == "1"}
	pageURL := func(n int) string {
		return "/admin/library?" + url.Values{"kind": {kind}, "q": {search}, "page": {strconv.Itoa(n)}}.Encode()
	}
	if len(rows) > 50 {
		v.Items = rows[:50]
		v.Next = pageURL(page + 1)
	}
	if page > 1 {
		v.Previous = pageURL(page - 1)
	}
	h.RenderPage(w, r, "library_admin.html", v)
}
func (h *LibraryEditor) Edit(w http.ResponseWriter, r *http.Request) {
	key, kind := chi.URLParam(r, "key"), chi.URLParam(r, "kind")
	d := library.Record{Kind: r.URL.Query().Get("kind"), EntryKind: "article"}
	if key != "" {
		if !libraryKind(kind) {
			http.NotFound(w, r)
			return
		}
		var err error
		d, err = h.Store.Get(r.Context(), kind, key)
		if err != nil {
			h.fail(w, r, err)
			return
		}
	} else {
		if !libraryKind(d.Kind) {
			d.Kind = "entry"
		}
		d.ParentID, _ = strconv.Atoi(r.URL.Query().Get("parent"))
		d.DocumentCode = r.URL.Query().Get("document")
		if d.Kind == "entry" && d.DocumentCode != "" {
			doc, err := h.Store.Get(r.Context(), "document", d.DocumentCode)
			if err != nil {
				h.fail(w, r, err)
				return
			}
			d.Title = doc.Title
		}
	}
	h.form(w, r, d, "", 200)
}
func (h *LibraryEditor) form(w http.ResponseWriter, r *http.Request, d library.Record, message string, status int) {
	v := libraryEditorView{Title: "Редактор библиотеки", Kind: d.Kind, Doc: d, Error: message, Saved: r.URL.Query().Get("saved") == "1", Body: template.HTML(library.Clean(d.Body)), Header: template.HTML(library.Clean(d.Header)), Footer: template.HTML(library.Clean(d.Footer))}
	var err error
	parentKind := ""
	if d.Kind == "subsection" {
		parentKind = "section"
	}
	if d.Kind == "entry" {
		parentKind = "subsection"
	}
	if parentKind != "" {
		v.Parents, err = h.Store.List(r.Context(), parentKind, "", 0, 10000)
		if err != nil {
			h.fail(w, r, err)
			return
		}
	}
	if d.Kind == "entry" {
		sections, e := h.Store.List(r.Context(), "section", "", 0, 10000)
		if e != nil {
			h.fail(w, r, e)
			return
		}
		names := map[int]string{}
		for _, section := range sections {
			names[library.ID(section.Key)] = section.Title
		}
		for i := range v.Parents {
			if title := names[v.Parents[i].ParentID]; title != "" {
				v.Parents[i].Title = title + " / " + v.Parents[i].Title
			}
		}
		v.Documents, err = h.Store.List(r.Context(), "document", "", 0, 10000)
		if err != nil {
			h.fail(w, r, err)
			return
		}
	}
	if d.Key != "" {
		v.Translations, err = h.Store.Translations(r.Context(), d.Kind, d.Key)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		switch d.Kind {
		case "document":
			v.PublicURL = "/lib/read/" + d.Key
		case "section":
			v.PublicURL = "/lib/section/" + d.Key
		case "subsection":
			v.PublicURL = "/lib/section/" + strconv.Itoa(d.ParentID) + "?sub=" + d.Key
		case "entry":
			v.PublicURL = d.URL
		}
	}
	p, err := library.NewPlan(d.Source())
	if err == nil {
		v.Characters = p.Characters
		v.Requests = p.Requests
		v.Fragments = len(p.Fragments)
	}
	h.RenderPageStatus(w, r, "library_edit.html", v, status)
}
func (h *LibraryEditor) Save(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	if r.ParseForm() != nil {
		http.Error(w, "Форма слишком велика.", 400)
		return
	}
	f := r.PostForm
	rev, re := strconv.ParseInt(f.Get("revision"), 10, 64)
	parent, pe := strconv.Atoi(f.Get("parent"))
	position, poe := strconv.Atoi(f.Get("position"))
	size, se := strconv.ParseInt(f.Get("size"), 10, 64)
	d := library.Record{Kind: f.Get("kind"), Key: f.Get("key"), Revision: rev, ParentID: parent, Position: position, Size: size, Title: f.Get("title"), Body: f.Get("body"), Header: f.Get("header"), Footer: f.Get("footer"), URL: f.Get("url"), DocumentCode: f.Get("document"), EntryKind: f.Get("entry_kind"), Format: f.Get("format"), Published: f.Get("published") == "on"}
	if !libraryKind(d.Kind) || re != nil || pe != nil || poe != nil || se != nil || (d.Key != "" && rev < 1) {
		http.Error(w, "Некорректная форма.", 400)
		return
	}
	check := d
	if err := check.Validate(); err != nil {
		h.form(w, r, d, err.Error(), 400)
		return
	}
	if err := h.Store.Save(r.Context(), &d); err != nil {
		message := "Не удалось сохранить. Текст остался в форме; проверьте родительский раздел и статью."
		if errors.Is(err, library.ErrConflict) {
			message = err.Error()
		}
		h.form(w, r, d, message, 409)
		return
	}
	http.Redirect(w, r, libraryAdminURL(d.Kind, d.Key)+"?saved=1", 303)
}
func (h *LibraryEditor) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, library.MaxFileBytes+(1<<20))
	if r.ParseMultipartForm(1<<20) != nil {
		http.Error(w, "Не удалось прочитать файл до 30 МБ.", 400)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Выберите файл.", 400)
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, library.MaxFileBytes+1))
	if err != nil {
		http.Error(w, "Не удалось прочитать файл.", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	a, err := h.Media.Upload(ctx, b, header.Filename)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a)
}
func (h *LibraryEditor) Delete(w http.ResponseWriter, r *http.Request) {
	kind, key := chi.URLParam(r, "kind"), chi.URLParam(r, "key")
	revision, err := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	if err != nil || revision < 1 || !libraryKind(kind) || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Требуется подтверждение.", 400)
		return
	}
	if err = h.Store.Delete(r.Context(), kind, key, revision); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/library?kind="+kind+"&saved=1", 303)
}
func (h *LibraryEditor) Translate(w http.ResponseWriter, r *http.Request) {
	kind, key, locale := chi.URLParam(r, "kind"), chi.URLParam(r, "key"), r.PostFormValue("locale")
	revision, err := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	if err != nil || revision < 1 || !libraryKind(kind) || (locale != "en" && locale != "fr") || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Подтвердите запуск перевода.", 400)
		return
	}
	if err = h.Store.Queue(r.Context(), kind, key, locale, revision); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, libraryAdminURL(kind, key), 303)
}
func (h *LibraryEditor) Cancel(w http.ResponseWriter, r *http.Request) {
	kind, key, locale := chi.URLParam(r, "kind"), chi.URLParam(r, "key"), r.PostFormValue("locale")
	if !libraryKind(kind) || (locale != "en" && locale != "fr") {
		http.Error(w, "Invalid request", 400)
		return
	}
	if err := h.Store.Cancel(r.Context(), kind, key, locale); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, libraryAdminURL(kind, key), 303)
}
