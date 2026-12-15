package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/prayers"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"net/http"
	"net/url"
	"strconv"
)

type prayerEditorStore interface {
	List(context.Context, string) ([]prayers.Entry, error)
	Get(context.Context, string) (prayers.Entry, error)
	Save(context.Context, *prayers.Entry) error
	Delete(context.Context, string, int64) error
}
type PrayerEditor struct {
	BaseHandler
	Store prayerEditorStore
}

func NewPrayerEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *prayers.Store) *PrayerEditor {
	return &PrayerEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s}
}

type prayerEditorView struct {
	Title, Error, Kind string
	Entries            []prayers.Entry
	Entry              prayers.Entry
	Saved              bool
}

func (prayerEditorView) ActiveMenuURL() string { return "/admin/prayers" }
func (h *PrayerEditor) Register(r chi.Router) {
	r.Route("/admin/prayers", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.Edit)
		r.Get("/{code}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/{code}/delete", h.Delete)
	})
}
func prayerKind(r *http.Request) string {
	if r.URL.Query().Get("kind") == "departed" {
		return "departed"
	}
	return "living"
}
func (h *PrayerEditor) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, prayers.ErrConflict) || errors.Is(err, prayers.ErrHeading) {
		http.Error(w, err.Error(), 409)
		return
	}
	log.Error().Err(err).Msg("Prayer editor failed")
	http.Error(w, "Не удалось выполнить действие. Попробуйте ещё раз.", 500)
}
func (h *PrayerEditor) List(w http.ResponseWriter, r *http.Request) {
	kind := prayerKind(r)
	rows, err := h.Store.List(r.Context(), kind)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.RenderPage(w, r, "prayers_admin.html", prayerEditorView{Title: "Молитвенные списки", Kind: kind, Entries: rows, Saved: r.URL.Query().Get("saved") == "1"})
}
func (h *PrayerEditor) Edit(w http.ResponseWriter, r *http.Request) {
	e := prayers.Entry{Kind: prayerKind(r), Type: "name", Published: true, Position: 10}
	code := chi.URLParam(r, "code")
	if code != "" {
		var err error
		e, err = h.Store.Get(r.Context(), code)
		if err != nil {
			h.fail(w, r, err)
			return
		}
	} else {
		rows, err := h.Store.List(r.Context(), e.Kind)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		for _, row := range rows {
			if row.Position >= e.Position {
				e.Position = row.Position + 10
			}
		}
	}
	h.form(w, r, e, "", 200)
}
func (h *PrayerEditor) form(w http.ResponseWriter, r *http.Request, e prayers.Entry, message string, status int) {
	h.RenderPageStatus(w, r, "prayers_edit.html", prayerEditorView{Title: "Запись молитвенного списка", Entry: e, Kind: e.Kind, Error: message, Saved: r.URL.Query().Get("saved") == "1"}, status)
}
func (h *PrayerEditor) Save(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	position, pe := strconv.Atoi(r.PostForm.Get("position"))
	revision, re := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	code := r.PostForm.Get("code")
	if pe != nil || re != nil || len(code) > 100 || (code != "" && revision < 1) {
		http.Error(w, "Invalid form", 400)
		return
	}
	e := prayers.Entry{Code: code, Revision: revision, Kind: r.PostForm.Get("kind"), Type: r.PostForm.Get("type"), Text: r.PostForm.Get("text"), EN: r.PostForm.Get("en"), FR: r.PostForm.Get("fr"), Position: position, Published: r.PostForm.Get("published") == "on"}
	if err := e.Validate(); err != nil {
		h.form(w, r, e, err.Error(), 400)
		return
	}
	if err := h.Store.Save(r.Context(), &e); err != nil {
		message := "Не удалось сохранить запись. Ваш текст остался в форме."
		if errors.Is(err, prayers.ErrConflict) || errors.Is(err, prayers.ErrHeading) {
			message = err.Error()
		}
		h.form(w, r, e, message, 409)
		return
	}
	http.Redirect(w, r, "/admin/prayers/"+url.PathEscape(e.Code)+"?saved=1", 303)
}
func (h *PrayerEditor) Delete(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	revision, err := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	if err != nil || revision < 1 || r.PostForm.Get("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	code := chi.URLParam(r, "code")
	e, err := h.Store.Get(r.Context(), code)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err = h.Store.Delete(r.Context(), code, revision); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/prayers?kind="+e.Kind+"&saved=1", 303)
}
