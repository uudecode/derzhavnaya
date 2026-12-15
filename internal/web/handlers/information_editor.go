package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/library"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
)

// Reuse the bounded uploader and resumable translation engine, while keeping
// fixed information pages separate from the library catalogue in the UI.
type InformationEditor struct{ LibraryEditor }

func NewInformationEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *library.Store, m *library.Media) *InformationEditor {
	return &InformationEditor{LibraryEditor: *NewLibraryEditor(q, c, r, t, s, m)}
}

type informationEditorView struct {
	Title, Search, Error            string
	Doc                             library.Record
	Items                           []library.Record
	Translations                    []library.Translation
	Body                            template.HTML
	Characters, Requests, Fragments int
	Saved                           bool
}

func (informationEditorView) ActiveMenuURL() string { return "/admin/pages" }
func (h *InformationEditor) Register(r chi.Router) {
	r.Route("/admin/pages", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/edit", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/preview", h.Preview)
		r.Post("/upload", h.Upload)
		r.Post("/translate", h.Translate)
		r.Post("/cancel", h.Cancel)
	})
}
func pageEditorURL(key string) string {
	return "/admin/pages/edit?" + url.Values{"path": {key}}.Encode()
}
func (h *InformationEditor) List(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 1000 {
		http.Error(w, "Слишком длинный запрос.", 400)
		return
	}
	items, err := h.Store.List(r.Context(), "information", search, 0, 1000)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.RenderPage(w, r, "information_admin.html", informationEditorView{Title: "Страницы сайта", Search: search, Items: items})
}
func (h *InformationEditor) Edit(w http.ResponseWriter, r *http.Request) {
	d, err := h.Store.Get(r.Context(), "information", r.URL.Query().Get("path"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.form(w, r, d, "", 200)
}
func (h *InformationEditor) form(w http.ResponseWriter, r *http.Request, d library.Record, message string, status int) {
	v := informationEditorView{Title: "Редактор страницы", Doc: d, Error: message, Body: template.HTML(library.Clean(d.Body)), Saved: r.URL.Query().Get("saved") == "1"}
	var err error
	v.Translations, err = h.Store.Translations(r.Context(), "information", d.Key)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	// The estimate always refers to the saved revision, including on a failed save.
	saved, err := h.Store.Get(r.Context(), "information", d.Key)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if p, err := library.NewPlan(saved.Source()); err == nil {
		v.Characters = p.Characters
		v.Requests = p.Requests
		v.Fragments = len(p.Fragments)
	}
	h.RenderPageStatus(w, r, "information_edit.html", v, status)
}
func informationForm(w http.ResponseWriter, r *http.Request) (library.Record, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	if err := r.ParseForm(); err != nil {
		return library.Record{}, err
	}
	rev, err := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	d := library.Record{Kind: "information", Key: r.PostForm.Get("key"), Revision: rev, Title: r.PostForm.Get("title"), Body: r.PostForm.Get("body"), Published: true}
	if err != nil || rev < 1 || d.Key == "" {
		return d, errors.New("Некорректная форма.")
	}
	return d, nil
}
func (h *InformationEditor) Save(w http.ResponseWriter, r *http.Request) {
	d, err := informationForm(w, r)
	if err != nil {
		http.Error(w, "Некорректная форма.", 400)
		return
	}
	if _, err = h.Store.Get(r.Context(), "information", d.Key); err != nil {
		h.fail(w, r, err)
		return
	}
	check := d
	if err = check.Validate(); err != nil {
		h.form(w, r, d, err.Error(), 400)
		return
	}
	if err = h.Store.Save(r.Context(), &d); err != nil {
		message := "Не удалось сохранить. Ваш текст остался в форме."
		if errors.Is(err, library.ErrConflict) {
			message = err.Error() + " Скопируйте свой текст перед обновлением страницы."
		}
		h.form(w, r, d, message, 409)
		return
	}
	http.Redirect(w, r, pageEditorURL(d.Key)+"&saved=1", 303)
}
func (h *InformationEditor) Preview(w http.ResponseWriter, r *http.Request) {
	d, err := informationForm(w, r)
	if err == nil {
		err = d.Validate()
	}
	if err != nil {
		http.Error(w, "Проверьте название и текст страницы.", 400)
		return
	}
	if _, err = h.Store.Get(r.Context(), "information", d.Key); err != nil {
		h.fail(w, r, err)
		return
	}
	body, _ := libraryArticle(d.Body)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Title string        `json:"title"`
		Body  template.HTML `json:"body"`
	}{d.Title, body})
}
func (h *InformationEditor) Translate(w http.ResponseWriter, r *http.Request) {
	key, locale := r.PostFormValue("key"), r.PostFormValue("locale")
	revision, err := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	if err != nil || revision < 1 || key == "" || (locale != "en" && locale != "fr") || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Подтвердите запуск перевода сохранённого текста.", 400)
		return
	}
	if err = h.Store.Queue(r.Context(), "information", key, locale, revision); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, pageEditorURL(key), 303)
}
func (h *InformationEditor) Cancel(w http.ResponseWriter, r *http.Request) {
	key, locale := r.PostFormValue("key"), r.PostFormValue("locale")
	if key == "" || (locale != "en" && locale != "fr") {
		http.Error(w, "Некорректная форма.", 400)
		return
	}
	if err := h.cancel(r.Context(), key, locale); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, pageEditorURL(key), 303)
}
func (h *InformationEditor) cancel(ctx context.Context, key, locale string) error {
	if _, err := h.Store.Get(ctx, "information", key); err != nil {
		return err
	}
	return h.Store.Cancel(ctx, "information", key, locale)
}
