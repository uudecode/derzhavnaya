package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/news"
	"Derzhavnaya/internal/schedule"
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
	"time"
)

type newsEditorStore interface {
	List(context.Context, string, string, int) ([]news.Document, error)
	Get(context.Context, int64) (news.Document, error)
	Save(context.Context, *news.Document, string) error
	Delete(context.Context, int64, int64) error
	Retry(context.Context, int64, int64) error
}
type newsMedia interface {
	Upload(context.Context, []byte) (string, error)
}
type NewsEditor struct {
	BaseHandler
	Store newsEditorStore
	Media newsMedia
}

func NewNewsEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *news.Store, m *news.Media) *NewsEditor {
	return &NewsEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Media: m}
}

type newsAdminView struct {
	Title, Error, Search, State, Previous, Next string
	Items                                       []news.Document
	Doc                                         news.Document
	Editing, Saved                              bool
	Preview, EditorHTML                         template.HTML
	Translations                                []newsTranslationView
}

type newsTranslationView struct {
	news.Translation
	HTML template.HTML
}

func (newsAdminView) ActiveMenuURL() string { return "/admin/news" }
func (h *NewsEditor) Register(r chi.Router) {
	r.Route("/admin/news", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.Edit)
		r.Get("/{id}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/{id}/delete", h.Delete)
		r.Post("/{id}/retry", h.Retry)
		r.Post("/upload", h.Upload)
	})
}
func (h *NewsEditor) failure(w http.ResponseWriter, e error) {
	log.Error().Err(e).Msg("News editor storage failed")
	http.Error(w, "Internal Server Error", 500)
}
func (h *NewsEditor) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := 1
	if raw := q.Get("page"); raw != "" {
		var e error
		page, e = strconv.Atoi(raw)
		if e != nil || page < 1 || page > 100000 {
			http.Error(w, "Invalid page", 400)
			return
		}
	}
	search, state := q.Get("q"), q.Get("state")
	if len(search) > 200 || (state != "" && state != "draft" && state != "published") {
		http.Error(w, "Invalid filter", 400)
		return
	}
	docs, e := h.Store.List(r.Context(), search, state, (page-1)*30)
	if e != nil {
		h.failure(w, e)
		return
	}
	v := newsAdminView{Title: "Редактор новостей", Items: docs, Search: search, State: state, Saved: q.Get("saved") == "1"}
	link := func(p int) string {
		return "/admin/news?" + url.Values{"page": {strconv.Itoa(p)}, "q": {search}, "state": {state}}.Encode()
	}
	if len(docs) > 30 {
		v.Items = docs[:30]
		v.Next = link(page + 1)
	}
	if page > 1 {
		v.Previous = link(page - 1)
	}
	h.RenderPage(w, r, "news_admin.html", v)
}
func (h *NewsEditor) Edit(w http.ResponseWriter, r *http.Request) {
	d := news.Document{Date: time.Now().In(schedule.Moscow).Format("2006-01-02"), Chapter: news.Church}
	if chi.URLParam(r, "id") != "" {
		id, e := idParam(r)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		d, e = h.Store.Get(r.Context(), id)
		if errors.Is(e, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if e != nil {
			h.failure(w, e)
			return
		}
	}
	h.form(w, r, d, "", false)
}
func (h *NewsEditor) form(w http.ResponseWriter, r *http.Request, d news.Document, message string, preview bool) {
	v := newsAdminView{Title: "Редактор новостей", Doc: d, Editing: true, EditorHTML: template.HTML(news.Clean(d.Body)), Error: message, Saved: r.URL.Query().Get("saved") == "1"}
	for _, tr := range d.Translations {
		v.Translations = append(v.Translations, newsTranslationView{tr, newsHTML(tr.Body, nil)})
	}
	if preview {
		v.Preview = newsHTML(d.Body, nil)
	}
	h.RenderPage(w, r, "news_edit.html", v)
}
func newsForm(w http.ResponseWriter, r *http.Request) (int64, int64, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	if e := r.ParseForm(); e != nil {
		return 0, 0, e
	}
	id, e := strconv.ParseInt(r.PostForm.Get("id"), 10, 64)
	if e != nil || id < 0 {
		return 0, 0, errors.New("invalid id")
	}
	rev, e := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	if e != nil || rev < 0 {
		return 0, 0, errors.New("invalid revision")
	}
	return id, rev, nil
}
func (h *NewsEditor) Save(w http.ResponseWriter, r *http.Request) {
	id, rev, e := newsForm(w, r)
	if e != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	d := news.Document{ID: id, Revision: rev, Date: r.PostForm.Get("date"), Body: r.PostForm.Get("body"), URL: r.PostForm.Get("url"), Chapter: r.PostForm.Get("chapter"), Published: r.PostForm.Get("published") == "on"}
	candidate := d
	if e = candidate.Validate(); e != nil {
		h.form(w, r, d, e.Error(), false)
		return
	}
	if r.PostForm.Get("action") == "preview" {
		h.form(w, r, d, "", true)
		return
	}
	user, _ := GetUserFromContext(r)
	if e = h.Store.Save(r.Context(), &candidate, user.ID); e != nil {
		message := "Не удалось сохранить. Ваш текст остался в форме; попробуйте ещё раз."
		if errors.Is(e, news.ErrConflict) {
			message = "Новость уже изменена или удалена в другом окне. Ваш текст остался в форме. Откройте актуальную запись в другой вкладке и сравните изменения."
		} else {
			log.Error().Err(e).Msg("News save failed")
		}
		h.form(w, r, d, message, false)
		return
	}
	http.Redirect(w, r, "/admin/news/"+strconv.FormatInt(candidate.ID, 10)+"?saved=1", 303)
}
func (h *NewsEditor) Delete(w http.ResponseWriter, r *http.Request) {
	id, rev, e := newsForm(w, r)
	pathID, pe := idParam(r)
	if e != nil || pe != nil || id != pathID || r.PostForm.Get("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	if e = h.Store.Delete(r.Context(), id, rev); e != nil {
		if errors.Is(e, news.ErrConflict) {
			http.Error(w, "Новость уже изменена. Обновите страницу.", 409)
		} else {
			h.failure(w, e)
		}
		return
	}
	http.Redirect(w, r, "/admin/news?saved=1", 303)
}
func (h *NewsEditor) Retry(w http.ResponseWriter, r *http.Request) {
	id, rev, e := newsForm(w, r)
	pathID, pe := idParam(r)
	if e != nil || pe != nil || id != pathID {
		http.Error(w, "Invalid form", 400)
		return
	}
	if e = h.Store.Retry(r.Context(), id, rev); e != nil {
		if errors.Is(e, news.ErrConflict) {
			http.Error(w, "Новость уже изменена. Обновите страницу.", 409)
		} else {
			h.failure(w, e)
		}
		return
	}
	http.Redirect(w, r, "/admin/news/"+strconv.FormatInt(id, 10), 303)
}
func (h *NewsEditor) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, news.MaxPhotoBytes+(1<<20))
	if e := r.ParseMultipartForm(news.MaxPhotoBytes + (1 << 20)); e != nil {
		http.Error(w, "Не удалось прочитать файл (максимум 10 МБ)", 400)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, _, e := r.FormFile("photo")
	if e != nil {
		http.Error(w, "Выберите фотографию", 400)
		return
	}
	defer file.Close()
	data, e := io.ReadAll(io.LimitReader(file, news.MaxPhotoBytes+1))
	if e != nil {
		http.Error(w, "Не удалось прочитать файл", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	target, e := h.Media.Upload(ctx, data)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": target})
}
