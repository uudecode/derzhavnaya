package handlers

import (
	"context"
	"net/http"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

type prayerStore interface {
	ListPrayerLists(context.Context) ([]db.WebPrayerList, error)
	ListPrayerEntries(context.Context, string) ([]db.ListPrayerEntriesRow, error)
}

type PrayersHandler struct {
	BaseHandler
	Store prayerStore
}

func NewPrayersHandler(q *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *PrayersHandler {
	return &PrayersHandler{BaseHandler: BaseHandler{DB: q, Cfg: cfg, Renderer: renderer, Translator: trans}, Store: q}
}

func (h *PrayersHandler) Register(r chi.Router) {
	r.Get("/prayers", h.Page)
	r.Get("/prayers/", h.Page)
	for _, path := range []string{"/pray_for", "/pray_for/", "/pray_for/index.html"} {
		r.Get(path, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/prayers", http.StatusPermanentRedirect)
		})
	}
}

func (h *PrayersHandler) Page(w http.ResponseWriter, r *http.Request) {
	lang := GetLangFromCtx(r).String()
	lists, err := h.Store.ListPrayerLists(r.Context())
	if err != nil {
		h.prayersError(w, err)
		return
	}
	rows, err := h.Store.ListPrayerEntries(r.Context(), lang)
	if err != nil {
		h.prayersError(w, err)
		return
	}
	v := viewmodel.PrayersView{Title: h.T(r, "menu.item.prayers"), Translated: lang != "ru"}
	for _, kind := range []string{"living", "departed"} {
		section := viewmodel.PrayerSection{Kind: kind}
		published := false
		for _, list := range lists {
			if list.Kind == kind {
				published = true
			}
		}
		if published {
			hiddenGroup := false
			for _, row := range rows {
				if row.ListKind != kind {
					continue
				}
				if row.EntryType == "heading" {
					hiddenGroup = !row.Published
					if hiddenGroup {
						continue
					}
					section.Groups = append(section.Groups, viewmodel.PrayerGroup{Heading: row.Text, Lang: row.TextLang})
					continue
				}
				if !row.Published || hiddenGroup {
					continue
				}
				if len(section.Groups) == 0 {
					section.Groups = append(section.Groups, viewmodel.PrayerGroup{})
				}
				name := viewmodel.PrayerName{Text: row.Text, Lang: row.TextLang}
				if row.TextLang != "ru" {
					name.Original = row.OriginalText
				}
				group := &section.Groups[len(section.Groups)-1]
				group.Names = append(group.Names, name)
			}
		}
		v.Sections = append(v.Sections, section)
	}
	h.RenderPage(w, r, "prayers.html", v)
}

func (h *PrayersHandler) prayersError(w http.ResponseWriter, err error) {
	log.Error().Err(err).Msg("Failed to load prayer lists")
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
