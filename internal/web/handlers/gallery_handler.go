package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"
)

type GalleryHandler struct {
	BaseHandler
	Store galleryStore
}

type galleryStore interface {
	GetGalleryCategory(context.Context, db.GetGalleryCategoryParams) (db.GetGalleryCategoryRow, error)
	ListGalleryCategories(context.Context, db.ListGalleryCategoriesParams) ([]db.ListGalleryCategoriesRow, error)
	ListGalleryPhotos(context.Context, db.ListGalleryPhotosParams) ([]db.ListGalleryPhotosRow, error)
	GetGalleryAncestors(context.Context, db.GetGalleryAncestorsParams) ([]db.GetGalleryAncestorsRow, error)
}

func NewGalleryHandler(queries *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *GalleryHandler {
	return &GalleryHandler{
		Store: queries,
		BaseHandler: BaseHandler{
			DB:         queries,
			Renderer:   renderer,
			Cfg:        cfg,
			Translator: trans,
		},
	}
}

func (h *GalleryHandler) Register(r chi.Router) {
	r.Get("/gallery", h.HandleGallery)
	r.Get("/gallery/", h.HandleGallery)
	r.Get("/gallery/{code}", h.HandleGallery)
}

func (h *GalleryHandler) HandleGallery(w http.ResponseWriter, r *http.Request) {
	const pageSize int32 = 36
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 1000000 {
			http.Error(w, "Invalid page", http.StatusBadRequest)
			return
		}
		page = parsed
	}
	lang := GetLangFromCtx(r).String()
	data := viewmodel.GalleryView{Title: h.T(r, "menu.item.gallery"), TitleLang: lang}
	var parent pgtype.Int4
	code := chi.URLParam(r, "code")
	if code != "" {
		category, err := h.Store.GetGalleryCategory(r.Context(), db.GetGalleryCategoryParams{Code: code, Locale: lang})
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			h.galleryError(w, r, err)
			return
		}
		parent = pgtype.Int4{Int32: category.ID, Valid: true}
		data.Title, data.TitleLang = category.Title, category.TitleLang
		data.Description = template.HTML(render.UgcPolicy.Sanitize(category.Description))
		data.DescriptionLang = category.DescriptionLang
		ancestors, err := h.Store.GetGalleryAncestors(r.Context(), db.GetGalleryAncestorsParams{CategoryID: category.ID, Locale: lang})
		if err != nil {
			h.galleryError(w, r, err)
			return
		}
		for _, a := range ancestors {
			data.Trail = append(data.Trail, viewmodel.GalleryLink{Title: a.Title, Lang: a.TitleLang, URL: galleryURL(a.Code)})
		}
		photos, err := h.Store.ListGalleryPhotos(r.Context(), db.ListGalleryPhotosParams{CategoryID: category.ID, Locale: lang, PageLimit: pageSize + 1, PageOffset: int32(page-1) * pageSize})
		if err != nil {
			h.galleryError(w, r, err)
			return
		}
		if page > 1 && len(photos) == 0 {
			http.NotFound(w, r)
			return
		}
		if len(photos) > int(pageSize) {
			data.NextURL = fmt.Sprintf("%s?page=%d", galleryURL(code), page+1)
			photos = photos[:pageSize]
		}
		if page > 1 {
			data.PreviousURL = fmt.Sprintf("%s?page=%d", galleryURL(code), page-1)
		}
		for _, p := range photos {
			original := publicMediaURL(h.Cfg.S3.PublicBaseURL, p.ObjectKey)
			thumb := publicMediaURL(h.Cfg.S3.PublicBaseURL, p.ThumbnailObjectKey)
			if thumb == "" {
				thumb = original
			}
			if original == "" {
				h.galleryError(w, r, fmt.Errorf("invalid media URL for photo %d", p.ID))
				return
			}
			data.Photos = append(data.Photos, viewmodel.GalleryPhoto{URL: original, ThumbnailURL: thumb, Width: p.Width, Height: p.Height, Caption: p.Caption, CaptionLang: p.CaptionLang, Alt: p.Alt, AltLang: p.AltLang})
		}
	} else if page != 1 {
		http.NotFound(w, r)
		return
	}
	albums, err := h.Store.ListGalleryCategories(r.Context(), db.ListGalleryCategoriesParams{ParentID: parent, Locale: lang})
	if err != nil {
		h.galleryError(w, r, err)
		return
	}
	for _, a := range albums {
		data.Albums = append(data.Albums, viewmodel.GalleryLink{Title: a.Title, Lang: a.TitleLang, URL: galleryURL(a.Code), CoverURL: publicMediaURL(h.Cfg.S3.PublicBaseURL, a.CoverKey)})
	}
	h.RenderPage(w, r, "gallery.html", data)
}

func (h *GalleryHandler) galleryError(w http.ResponseWriter, r *http.Request, err error) {
	log.Error().Err(err).Msg("Failed to load gallery")
	http.Error(w, h.T(r, "error.server_error"), http.StatusInternalServerError)
}

func galleryURL(code string) string { return "/gallery/" + url.PathEscape(code) }

func publicMediaURL(base, key string) string {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || key == "" || strings.ContainsAny(key, "\\\x00\r\n") {
		return ""
	}
	for _, part := range strings.Split(key, "/") {
		if part == "" || part == "." || part == ".." {
			return ""
		}
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/" + key
	u.RawPath = ""
	return u.String()
}
