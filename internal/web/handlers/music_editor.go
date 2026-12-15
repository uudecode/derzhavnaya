package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/news"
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
	"strconv"
	"strings"
	"time"
)

type musicEditorStore interface {
	List(context.Context) ([]music.Document, error)
	Get(context.Context, string, int) (music.Document, error)
	Save(context.Context, *music.Document) error
	Delete(context.Context, string, int, int64) error
	Retry(context.Context, string, int) error
}
type musicMedia interface {
	Upload(context.Context, []byte) (music.Asset, error)
}
type MusicEditor struct {
	BaseHandler
	Store musicEditorStore
	Media musicMedia
}

func NewMusicEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *music.EditorStore, m *music.Media) *MusicEditor {
	return &MusicEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Media: m}
}

type musicOption struct {
	music.Document
	Label string
}
type musicEditorView struct {
	Title, Error, Search, Kind, PublicURL, Pages, MIDI, Audio string
	Doc                                                       music.Document
	Items, Parents                                            []musicOption
	Body                                                      template.HTML
	Saved                                                     bool
}

func (musicEditorView) ActiveMenuURL() string { return "/admin/music" }
func (h *MusicEditor) Register(r chi.Router) {
	r.Route("/admin/music", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.Edit)
		r.Get("/{kind}/{id}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/upload", h.Upload)
		r.Post("/{kind}/{id}/delete", h.Delete)
		r.Post("/{kind}/{id}/retry", h.Retry)
	})
}
func musicAdminURL(kind string, id int) string {
	return "/admin/music/" + kind + "/" + strconv.Itoa(id)
}
func validMusicKind(kind string) bool {
	return kind == "section" || kind == "subsection" || kind == "item"
}
func (h *MusicEditor) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, music.ErrConflict) || errors.Is(err, music.ErrNotEmpty) {
		http.Error(w, err.Error(), 409)
		return
	}
	log.Error().Err(err).Msg("Music editor failed")
	http.Error(w, "Не удалось выполнить действие. Попробуйте ещё раз.", 500)
}
func musicOptions(rows []music.Document) []musicOption {
	names := map[string]string{}
	out := []musicOption{}
	for _, d := range rows {
		label := d.Title
		if d.Kind == "subsection" {
			label = names[musicAdminURL("section", d.ParentID)] + " / " + label
		} else if d.Kind == "item" {
			label = names[musicAdminURL("subsection", d.ParentID)] + " / " + label
		}
		names[musicAdminURL(d.Kind, d.ID)] = label
		out = append(out, musicOption{d, label})
	}
	return out
}
func (h *MusicEditor) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.List(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	kind := r.URL.Query().Get("kind")
	if !validMusicKind(kind) {
		kind = "item"
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	items := []musicOption{}
	for _, d := range musicOptions(rows) {
		if d.Kind == kind && (search == "" || strings.Contains(strings.ToLower(d.Label), strings.ToLower(search))) {
			items = append(items, d)
		}
	}
	h.RenderPage(w, r, "music_admin.html", musicEditorView{Title: "Редактор нотного стана", Items: items, Kind: kind, Search: search, Saved: r.URL.Query().Get("saved") == "1"})
}
func (h *MusicEditor) Edit(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	idraw := chi.URLParam(r, "id")
	d := music.Document{Kind: r.URL.Query().Get("kind"), ItemKind: "score", Pages: json.RawMessage(`[]`), MIDI: json.RawMessage(`[]`), Audio: json.RawMessage(`[]`)}
	if idraw != "" {
		id, err := strconv.Atoi(idraw)
		if err != nil || id < 1 || !validMusicKind(kind) {
			http.NotFound(w, r)
			return
		}
		d, err = h.Store.Get(r.Context(), kind, id)
		if err != nil {
			h.fail(w, r, err)
			return
		}
	} else {
		if !validMusicKind(d.Kind) {
			d.Kind = "item"
		}
		d.ParentID, _ = strconv.Atoi(r.URL.Query().Get("parent"))
	}
	h.form(w, r, d, "", 200)
}
func (h *MusicEditor) form(w http.ResponseWriter, r *http.Request, d music.Document, message string, status int) {
	rows, err := h.Store.List(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	v := musicEditorView{Title: "Редактор нотного стана", Doc: d, Kind: d.Kind, Error: message, Body: template.HTML(news.Clean(d.Body)), Pages: string(d.Pages), MIDI: string(d.MIDI), Audio: string(d.Audio), Saved: r.URL.Query().Get("saved") == "1"}
	for _, parent := range musicOptions(rows) {
		if (d.Kind == "subsection" && parent.Kind == "section") || (d.Kind == "item" && parent.Kind == "subsection") {
			v.Parents = append(v.Parents, parent)
		}
	}
	if d.ID > 0 {
		if d.Kind == "section" {
			v.PublicURL = musicURL("section", d.ID)
		} else if d.Kind == "subsection" {
			v.PublicURL = musicURL("section", d.ParentID) + "#_subsection" + strconv.Itoa(d.ID)
		} else if d.ItemKind == "score" {
			v.PublicURL = musicURL("item", d.ID)
		} else {
			v.PublicURL = d.FileURL
		}
	}
	h.RenderPageStatus(w, r, "music_edit.html", v, status)
}
func (h *MusicEditor) Save(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	id, ie := strconv.Atoi(r.PostForm.Get("id"))
	rev, re := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	parent, pe := strconv.Atoi(r.PostForm.Get("parent"))
	position, poe := strconv.Atoi(r.PostForm.Get("position"))
	size, se := strconv.ParseInt(r.PostForm.Get("size"), 10, 64)
	kind := r.PostForm.Get("kind")
	if ie != nil || re != nil || pe != nil || poe != nil || se != nil || id < 0 || !validMusicKind(kind) || (id > 0 && rev < 1) {
		http.Error(w, "Invalid form", 400)
		return
	}
	d := music.Document{ID: id, Revision: rev, Kind: kind, ParentID: parent, Position: position, Size: size, Title: r.PostForm.Get("title"), Body: r.PostForm.Get("body"), LibraryURL: r.PostForm.Get("library"), ItemKind: r.PostForm.Get("item_kind"), FileURL: r.PostForm.Get("file_url"), Format: r.PostForm.Get("format"), Pages: json.RawMessage(r.PostForm.Get("pages")), MIDI: json.RawMessage(r.PostForm.Get("midi")), Audio: json.RawMessage(r.PostForm.Get("audio")), Published: r.PostForm.Get("published") == "on"}
	if id > 0 {
		stored, err := h.Store.Get(r.Context(), kind, id)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		d.Titles = stored.Titles
		d.Bodies = stored.Bodies
		d.Status = stored.Status
	}
	checked := d
	if err := checked.Validate(); err != nil {
		h.form(w, r, d, err.Error(), 400)
		return
	}
	if err := h.Store.Save(r.Context(), &d); err != nil {
		message := "Не удалось сохранить. Ваш текст остался в форме; проверьте родительский раздел."
		if errors.Is(err, music.ErrConflict) {
			message = err.Error()
		}
		h.form(w, r, d, message, 409)
		return
	}
	http.Redirect(w, r, musicAdminURL(d.Kind, d.ID)+"?saved=1", 303)
}
func (h *MusicEditor) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, music.MaxFileBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "Не удалось прочитать файл до 30 МБ.", 400)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Выберите файл.", 400)
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, music.MaxFileBytes+1))
	if err != nil {
		http.Error(w, "Не удалось прочитать файл.", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	a, err := h.Media.Upload(ctx, b)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a)
}
func (h *MusicEditor) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	kind := chi.URLParam(r, "kind")
	rev, re := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	if err != nil || re != nil || rev < 1 || !validMusicKind(kind) || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	if err = h.Store.Delete(r.Context(), kind, int(id), rev); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/music?kind="+kind+"&saved=1", 303)
}
func (h *MusicEditor) Retry(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	kind := chi.URLParam(r, "kind")
	if err != nil || !validMusicKind(kind) {
		http.NotFound(w, r)
		return
	}
	if err = h.Store.Retry(r.Context(), kind, int(id)); err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, musicAdminURL(kind, int(id)), 303)
}
