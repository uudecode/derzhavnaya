package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

type IndexHandler struct {
	BaseHandler
	News *NewsService
}

func NewIndexHandler(queries *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator, news *NewsService) *IndexHandler {
	return &IndexHandler{
		News: news,
		BaseHandler: BaseHandler{
			DB:         queries,
			Renderer:   renderer,
			Cfg:        cfg,
			Translator: trans,
		},
	}
}

func (h *IndexHandler) Register(r chi.Router) {
	r.Get("/", h.Index)
}

func (h *IndexHandler) Index(w http.ResponseWriter, r *http.Request) {

	data := map[string]any{
		"MainIconURL": h.Cfg.S3.PublicBaseURL + "/icons/derzhavnaya_main.jpg",
		"CurrentPath": "/",
	}
	items, err := h.News.List(r.Context(), db.ListNewsParams{Locale: GetLangFromCtx(r).String(), Chapter: "ОБЩЕЦЕРКОВНЫЕ", PageLimit: 3})
	if err != nil {
		log.Error().Err(err).Msg("Failed to load homepage news")
		data["NewsUnavailable"] = true
	}
	data["LatestNews"] = items

	h.RenderPage(w, r, "index.html", data)
}
