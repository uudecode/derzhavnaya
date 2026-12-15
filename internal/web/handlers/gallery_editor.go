package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/gallery"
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

type galleryEditorStore interface {
	Albums(context.Context) ([]gallery.Album, error)
	Album(context.Context, int64) (gallery.Album, error)
	Photos(context.Context, int64, int) ([]gallery.Photo, error)
	Photo(context.Context, int64) (gallery.Photo, error)
	SaveAlbum(context.Context, *gallery.Album) error
	AddPhoto(context.Context, int64, gallery.Asset) (gallery.Photo, error)
	SavePhoto(context.Context, *gallery.Photo) error
	DeleteAlbum(context.Context, int64, int64) error
	DeletePhoto(context.Context, int64, int64) error
	Retry(context.Context, string, int64) error
}
type galleryMedia interface {
	Upload(context.Context, []byte) (gallery.Asset, error)
}
type GalleryEditor struct {
	BaseHandler
	Store galleryEditorStore
	Media galleryMedia
}

func NewGalleryEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *gallery.Store, m *gallery.Media) *GalleryEditor {
	return &GalleryEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Media: m}
}

type albumOption struct {
	gallery.Album
	Label string
}
type galleryEditorPhoto struct {
	gallery.Photo
	URL string
}
type galleryTranslationView struct {
	gallery.Translation
	HTML template.HTML
}
type galleryEditorView struct {
	Title, Error, Search, Previous, Next, PublicURL string
	Album                                           gallery.Album
	Photo                                           galleryEditorPhoto
	Albums                                          []albumOption
	Photos                                          []galleryEditorPhoto
	Translations                                    []galleryTranslationView
	Description                                     template.HTML
	Saved                                           bool
}

func (galleryEditorView) ActiveMenuURL() string { return "/admin/gallery" }
func (h *GalleryEditor) Register(r chi.Router) {
	r.Route("/admin/gallery", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.EditAlbum)
		r.Get("/{id}", h.EditAlbum)
		r.Post("/save", h.SaveAlbum)
		r.Post("/{id}/upload", h.Upload)
		r.Post("/{id}/cover", h.Cover)
		r.Post("/{id}/delete", h.DeleteAlbum)
		r.Post("/{id}/retry", func(w http.ResponseWriter, r *http.Request) { h.Retry(w, r, "album") })
		r.Get("/photo/{id}", h.EditPhoto)
		r.Post("/photo/{id}", h.SavePhoto)
		r.Post("/photo/{id}/delete", h.DeletePhoto)
		r.Post("/photo/{id}/retry", func(w http.ResponseWriter, r *http.Request) { h.Retry(w, r, "photo") })
	})
}
func albumAdminURL(id int64) string { return "/admin/gallery/" + strconv.FormatInt(id, 10) }
func photoAdminURL(id int64) string { return "/admin/gallery/photo/" + strconv.FormatInt(id, 10) }
func albumOptions(albums []gallery.Album) []albumOption {
	byID := map[int64]gallery.Album{}
	for _, a := range albums {
		byID[a.ID] = a
	}
	out := []albumOption{}
	for _, a := range albums {
		parts := []string{a.Title}
		seen := map[int64]bool{a.ID: true}
		p := a.ParentID
		for p != 0 && !seen[p] {
			seen[p] = true
			parent, ok := byID[p]
			if !ok {
				break
			}
			parts = append([]string{parent.Title}, parts...)
			p = parent.ParentID
		}
		out = append(out, albumOption{a, strings.Join(parts, " / ")})
	}
	return out
}
func galleryTranslations(rows []gallery.Translation) []galleryTranslationView {
	out := []galleryTranslationView{}
	for _, t := range rows {
		out = append(out, galleryTranslationView{t, template.HTML(news.Clean(t.Description))})
	}
	return out
}
func (h *GalleryEditor) fail(w http.ResponseWriter, r *http.Request, e error) {
	if errors.Is(e, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(e, gallery.ErrConflict) || errors.Is(e, gallery.ErrNotEmpty) || errors.Is(e, gallery.ErrTree) {
		http.Error(w, e.Error(), 409)
		return
	}
	log.Error().Err(e).Msg("Gallery editor failed")
	http.Error(w, "Не удалось выполнить действие. Обновите страницу и попробуйте ещё раз.", 500)
}
func (h *GalleryEditor) List(w http.ResponseWriter, r *http.Request) {
	albums, e := h.Store.Albums(r.Context())
	if e != nil {
		h.fail(w, r, e)
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	options := albumOptions(albums)
	filtered := []albumOption{}
	for _, a := range options {
		if search == "" || strings.Contains(strings.ToLower(a.Label), strings.ToLower(search)) {
			filtered = append(filtered, a)
		}
	}
	h.RenderPage(w, r, "gallery_admin.html", galleryEditorView{Title: "Редактор галереи", Albums: filtered, Search: search, Saved: r.URL.Query().Get("saved") == "1"})
}
func (h *GalleryEditor) EditAlbum(w http.ResponseWriter, r *http.Request) {
	var a gallery.Album
	if chi.URLParam(r, "id") != "" {
		id, e := idParam(r)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		a, e = h.Store.Album(r.Context(), id)
		if e != nil {
			h.fail(w, r, e)
			return
		}
	} else {
		a.ParentID, _ = strconv.ParseInt(r.URL.Query().Get("parent"), 10, 64)
	}
	h.albumForm(w, r, a, "", 200)
}
func (h *GalleryEditor) albumForm(w http.ResponseWriter, r *http.Request, a gallery.Album, message string, status int) {
	albums, e := h.Store.Albums(r.Context())
	if e != nil {
		h.fail(w, r, e)
		return
	}
	v := galleryEditorView{Title: "Редактор галереи", Album: a, Albums: albumOptions(albums), Error: message, Description: template.HTML(news.Clean(a.Description)), Saved: r.URL.Query().Get("saved") == "1", Translations: galleryTranslations(a.Translations)}
	if a.ID > 0 {
		v.PublicURL = galleryURL(a.Code)
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 || page > 100000 {
			page = 1
		}
		photos, e := h.Store.Photos(r.Context(), a.ID, (page-1)*36)
		if e != nil {
			h.fail(w, r, e)
			return
		}
		if len(photos) > 36 {
			photos = photos[:36]
			v.Next = albumAdminURL(a.ID) + "?page=" + strconv.Itoa(page+1)
		}
		if page > 1 {
			v.Previous = albumAdminURL(a.ID) + "?page=" + strconv.Itoa(page-1)
		}
		for _, p := range photos {
			v.Photos = append(v.Photos, galleryEditorPhoto{p, publicMediaURL(h.Cfg.S3.PublicBaseURL, p.Key)})
		}
	}
	h.RenderPageStatus(w, r, "gallery_edit.html", v, status)
}
func (h *GalleryEditor) SaveAlbum(w http.ResponseWriter, r *http.Request) {
	id, rev, e := newsForm(w, r)
	if e != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	parent, pe := strconv.ParseInt(r.PostForm.Get("parent"), 10, 64)
	sort, se := strconv.Atoi(r.PostForm.Get("sort"))
	cover, ce := strconv.ParseInt(r.PostForm.Get("cover"), 10, 64)
	if pe != nil || se != nil || ce != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	a := gallery.Album{ID: id, Revision: rev, ParentID: parent, CoverID: cover, Sort: sort, Title: r.PostForm.Get("title"), Description: r.PostForm.Get("description"), Published: r.PostForm.Get("published") == "on"}
	if a.ID > 0 {
		stored, err := h.Store.Album(r.Context(), a.ID)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		a.Code = stored.Code
		a.PhotoCount = stored.PhotoCount
		a.Children = stored.Children
		a.Translations = stored.Translations
	}
	checked := a
	if e = checked.Validate(); e != nil {
		h.albumForm(w, r, a, e.Error(), 400)
		return
	}
	if e = h.Store.SaveAlbum(r.Context(), &a); e != nil {
		message := "Не удалось сохранить альбом. Ваш текст остался в форме."
		if errors.Is(e, gallery.ErrConflict) || errors.Is(e, gallery.ErrTree) {
			message = e.Error()
		}
		h.albumForm(w, r, a, message, 409)
		return
	}
	http.Redirect(w, r, albumAdminURL(a.ID)+"?saved=1", 303)
}
func (h *GalleryEditor) EditPhoto(w http.ResponseWriter, r *http.Request) {
	id, e := idParam(r)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	p, e := h.Store.Photo(r.Context(), id)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	h.photoForm(w, r, p, "", 200)
}
func (h *GalleryEditor) photoForm(w http.ResponseWriter, r *http.Request, p gallery.Photo, message string, status int) {
	a, e := h.Store.Album(r.Context(), p.AlbumID)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	v := galleryEditorView{Title: "Фотография", Album: a, Photo: galleryEditorPhoto{p, publicMediaURL(h.Cfg.S3.PublicBaseURL, p.Key)}, Error: message, Saved: r.URL.Query().Get("saved") == "1", Translations: galleryTranslations(p.Translations)}
	h.RenderPageStatus(w, r, "gallery_photo_edit.html", v, status)
}
func (h *GalleryEditor) SavePhoto(w http.ResponseWriter, r *http.Request) {
	id, rev, e := newsForm(w, r)
	path, pe := idParam(r)
	if e != nil || pe != nil || id != path {
		http.Error(w, "Invalid form", 400)
		return
	}
	p, e := h.Store.Photo(r.Context(), id)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	p.Revision = rev
	p.Caption = r.PostForm.Get("caption")
	p.Alt = r.PostForm.Get("alt")
	p.Published = r.PostForm.Get("published") == "on"
	p.Sort, e = strconv.Atoi(r.PostForm.Get("sort"))
	if e != nil {
		http.Error(w, "Invalid order", 400)
		return
	}
	checked := p
	if e = checked.Validate(); e != nil {
		h.photoForm(w, r, p, e.Error(), 400)
		return
	}
	if e = h.Store.SavePhoto(r.Context(), &p); e != nil {
		message := "Не удалось сохранить фотографию. Ваш текст остался в форме."
		if errors.Is(e, gallery.ErrConflict) {
			message = e.Error()
		}
		h.photoForm(w, r, p, message, 409)
		return
	}
	http.Redirect(w, r, photoAdminURL(id)+"?saved=1", 303)
}
func (h *GalleryEditor) Upload(w http.ResponseWriter, r *http.Request) {
	id, e := idParam(r)
	if e != nil {
		http.Error(w, "Invalid album", 400)
		return
	}
	if _, e = h.Store.Album(r.Context(), id); e != nil {
		h.fail(w, r, e)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, gallery.MaxPhotoBytes+(1<<20))
	if e = r.ParseMultipartForm(gallery.MaxPhotoBytes + (1 << 20)); e != nil {
		http.Error(w, "Не удалось прочитать файл (максимум 10 МБ после подготовки).", 400)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, _, e := r.FormFile("photo")
	if e != nil {
		http.Error(w, "Выберите фотографию.", 400)
		return
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, gallery.MaxPhotoBytes+1))
	if e != nil {
		http.Error(w, "Не удалось прочитать файл.", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 70*time.Second)
	defer cancel()
	asset, e := h.Media.Upload(ctx, data)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	p, e := h.Store.AddPhoto(ctx, id, asset)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"id": p.ID, "url": publicMediaURL(h.Cfg.S3.PublicBaseURL, p.Key), "edit": photoAdminURL(p.ID)})
}
func galleryAction(r *http.Request) (int64, int64, error) {
	id, pe := idParam(r)
	rev, e := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	if e != nil || pe != nil || rev < 1 {
		return 0, 0, errors.New("invalid action")
	}
	return id, rev, nil
}
func (h *GalleryEditor) Cover(w http.ResponseWriter, r *http.Request) {
	id, rev, e := galleryAction(r)
	cover, ce := strconv.ParseInt(r.PostFormValue("photo"), 10, 64)
	if e != nil || ce != nil || cover < 0 {
		http.Error(w, "Invalid cover", 400)
		return
	}
	a, e := h.Store.Album(r.Context(), id)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	a.Revision = rev
	a.CoverID = cover
	if e = h.Store.SaveAlbum(r.Context(), &a); e != nil {
		h.fail(w, r, e)
		return
	}
	http.Redirect(w, r, albumAdminURL(id)+"?saved=1", 303)
}
func (h *GalleryEditor) DeleteAlbum(w http.ResponseWriter, r *http.Request) {
	id, rev, e := galleryAction(r)
	if e != nil || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	if e = h.Store.DeleteAlbum(r.Context(), id, rev); e != nil {
		h.fail(w, r, e)
		return
	}
	http.Redirect(w, r, "/admin/gallery?saved=1", 303)
}
func (h *GalleryEditor) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	id, rev, e := galleryAction(r)
	if e != nil || r.PostFormValue("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	p, e := h.Store.Photo(r.Context(), id)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	if e = h.Store.DeletePhoto(r.Context(), id, rev); e != nil {
		h.fail(w, r, e)
		return
	}
	http.Redirect(w, r, albumAdminURL(p.AlbumID)+"?saved=1", 303)
}
func (h *GalleryEditor) Retry(w http.ResponseWriter, r *http.Request, kind string) {
	id, e := idParam(r)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	if e = h.Store.Retry(r.Context(), kind, id); e != nil {
		h.fail(w, r, e)
		return
	}
	target := albumAdminURL(id)
	if kind == "photo" {
		target = photoAdminURL(id)
	}
	http.Redirect(w, r, target, 303)
}
