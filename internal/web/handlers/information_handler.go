package handlers

import (
	"context"
	"errors"
	"net/http"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

type informationStore interface {
	GetInformationPage(context.Context, db.GetInformationPageParams) (db.GetInformationPageRow, error)
}

type InformationHandler struct {
	BaseHandler
	Store informationStore
}

func NewInformationHandler(q *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *InformationHandler {
	return &InformationHandler{BaseHandler: BaseHandler{DB: q, Cfg: cfg, Renderer: renderer, Translator: trans}, Store: q}
}

func (h *InformationHandler) Register(r chi.Router) {
	r.Get("/relics", h.Page)
	r.Get("/relics/{slug}", h.Page)
	for _, path := range []string{"/ruined", "/history", "/contacts", "/helios", "/pilgrims", "/lawyer", "/lawyer/common", "/lawyer/common/federal-law-125", "/lawyer/common/legal-positions"} {
		r.Get(path, h.Page)
	}
	for old, target := range map[string]string{
		"/relics/": "/relics", "/svytany.html": "/relics",
		"/svytany1.html": "/relics/alexei-life", "/svytany2.html": "/relics/sovereign-history",
		"/svytany3.html": "/relics/diveyevo", "/svytany4.html": "/relics/sovereign-icon",
		"/svytany4-.html": "/relics/sovereign-icon", "/svytany_derzhavnaya-.html": "/relics/sovereign-icon",
		"/svytany_derzhavnaya_history.html": "/relics/sovereign-history",
		"/svytany5.html":                    "/relics/recollections", "/svytany6.html": "/relics/pererva",
		"/svytany7.html": "/relics/zharov", "/svytany8.html": "/relics/akathist-excerpts",
		"/svytany9.html": "/relics/prayers", "/svytany10.html": "/relics/appeal",
		"/svytany11.html": "/relics/alexei-icon", "/svytany12.html": "/relics/alexei-troparion",
		"/svytany13.html": "/relics/alexei-kontakion", "/svytany14.html": "/relics/diveyevo-troparion",
		"/svytany15.html": "/relics/diveyevo-kontakion", "/svytany-marche.html": "/relics/procession-2004",
		"/ruined/": "/ruined", "/rh.html": "/ruined",
		"/history/": "/history", "/history.html": "/history",
		"/contacts/": "/contacts", "/contact.html": "/contacts",
		"/helios/": "/helios", "/road.html": "/helios",
		"/pilgrims/": "/pilgrims", "/pelerinage.html": "/pilgrims",
		"/lawyer/": "/lawyer", "/lawyer/index.html": "/lawyer",
		"/lawyer/common/": "/lawyer/common", "/lawyer/common/index.html": "/lawyer/common",
		"/lawyer/common/federal_law_125.html": "/lawyer/common/federal-law-125",
		"/lawyer/common/legal_positions.html": "/lawyer/common/legal-positions",
	} {
		r.Get(old, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
		})
	}
}

func (h *InformationHandler) Page(w http.ResponseWriter, r *http.Request) {
	lang := GetLangFromCtx(r).String()
	page, err := h.Store.GetInformationPage(r.Context(), db.GetInformationPageParams{Path: r.URL.Path, Locale: lang})
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Error().Err(err).Msg("Failed to load information page")
		http.Error(w, "Internal Server Error", 500)
		return
	}
	v := viewmodel.InformationView{Title: page.Title, ContentLang: page.ContentLang, Section: page.Section, Translated: page.ContentLang != "ru"}
	v.Body, v.Contents = libraryArticle(page.Body)
	if page.Path != "/"+page.Section {
		v.Trail = append(v.Trail, viewmodel.LibraryLink{Title: h.T(r, "menu.item."+page.Section), URL: "/" + page.Section})
		if page.Section == "lawyer" && page.Path != "/lawyer/common" {
			v.Trail = append(v.Trail, viewmodel.LibraryLink{Title: h.T(r, "information.common"), URL: "/lawyer/common"})
		}
	}
	h.RenderPage(w, r, "information.html", v)
}
