package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type musicStore interface {
	Load(context.Context) (music.Catalogue, error)
}
type MusicHandler struct {
	BaseHandler
	Store musicStore
}

func NewMusicHandler(q *db.Queries, pool *pgxpool.Pool, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *MusicHandler {
	return &MusicHandler{BaseHandler: BaseHandler{DB: q, Cfg: cfg, Renderer: renderer, Translator: trans}, Store: music.Store{Pool: pool}}
}
func (h *MusicHandler) Register(r chi.Router) {
	r.Get("/music", h.Page)
	r.Get("/music/section/{id}", h.Page)
	r.Get("/music/item/{item}", h.Page)
	for _, p := range []string{"/music/", "/stan.html", "/stan2.html"} {
		r.Get(p, h.Legacy)
	}
	r.Get("/note/znam/derzhavnaya-kondak.html", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/music/item/79", http.StatusPermanentRedirect)
	})
}
func (h *MusicHandler) Legacy(w http.ResponseWriter, r *http.Request) {
	target := "/music"
	if r.URL.Path == "/stan2.html" {
		id, err := strconv.Atoi(r.URL.Query().Get("parent"))
		if err == nil {
			switch id {
			case 10, 11, 12, 13, 15, 16:
				target = fmt.Sprintf("/music/section/%d", id)
			}
		}
	}
	http.Redirect(w, r, target, http.StatusPermanentRedirect)
}
func musicURL(kind string, id int) string { return fmt.Sprintf("/music/%s/%d", kind, id) }
func musicSize(n int64) string {
	if n >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.0f KB", float64(n)/1024)
}
func musicSearch(value string) string { return strings.ReplaceAll(strings.ToLower(value), "ё", "е") }
func musicMatches(value, search string) bool {
	value = musicSearch(value)
	for _, term := range strings.Fields(musicSearch(search)) {
		if !strings.Contains(value, term) {
			return false
		}
	}
	return true
}
func musicProse(raw string) string {
	z := html.NewTokenizer(strings.NewReader(raw))
	var out strings.Builder
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind == html.TextToken {
			out.Write(z.Text())
			out.WriteByte(' ')
		}
	}
	return out.String()
}
func (h *MusicHandler) Page(w http.ResponseWriter, r *http.Request) {
	lang := GetLangFromCtx(r).String()
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if !utf8.ValidString(search) || utf8.RuneCountInString(search) > 200 {
		http.Error(w, "Invalid search", 400)
		return
	}
	sectionID, itemID := 0, 0
	for name, target := range map[string]*int{"id": &sectionID, "item": &itemID} {
		if raw := chi.URLParam(r, name); raw != "" {
			id, e := strconv.Atoi(raw)
			if e != nil || id <= 0 {
				http.NotFound(w, r)
				return
			}
			*target = id
		}
	}
	c, err := h.Store.Load(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("Load music catalogue")
		http.Error(w, "Internal Server Error", 500)
		return
	}
	sections := map[int]music.Section{}
	subsections := map[int]music.Subsection{}
	for _, s := range c.Sections {
		sections[s.ID] = s
	}
	for _, s := range c.Subsections {
		subsections[s.ID] = s
	}
	v := viewmodel.MusicView{Title: h.T(r, "menu.item.music"), Search: search, SearchAction: "/music", Root: sectionID == 0 && itemID == 0, Searching: search != "", Foreign: lang != "ru"}
	convert := func(item music.Item) viewmodel.MusicItem {
		sub := subsections[item.SubsectionID]
		section := sections[sub.SectionID]
		u := item.FileURL
		if item.Kind == "score" {
			u = musicURL("item", item.ID)
		}
		return viewmodel.MusicItem{ID: item.ID, Title: item.Title.In(lang), OriginalTitle: item.Title.In("ru"), URL: u, FileURL: item.FileURL, Kind: item.Kind, Format: item.Format, Size: musicSize(item.Size), Description: item.Description.In(lang), Pages: item.Pages, MIDI: item.MIDI, Audio: item.Audio, SectionTitle: section.Title.In(lang), SectionURL: musicURL("section", section.ID)}
	}
	if itemID != 0 {
		for _, item := range c.Items {
			if item.ID == itemID && item.Kind == "score" {
				i := convert(item)
				v.Item = &i
				v.Title = i.Title
				v.Trail = []viewmodel.LibraryLink{{Title: i.SectionTitle, URL: i.SectionURL}}
				break
			}
		}
		if v.Item == nil {
			http.NotFound(w, r)
			return
		}
	} else {
		if sectionID != 0 {
			s, ok := sections[sectionID]
			if !ok {
				http.NotFound(w, r)
				return
			}
			v.Title = s.Title.In(lang)
			v.LibraryURL = s.LibraryURL
			v.SearchAction = musicURL("section", sectionID)
		}
		for _, s := range c.Sections {
			v.Sections = append(v.Sections, viewmodel.LibraryLink{Title: s.Title.In(lang), URL: musicURL("section", s.ID)})
		}
		for _, sub := range c.Subsections {
			if sectionID != 0 && sub.SectionID != sectionID {
				continue
			}
			bodyLang := "ru"
			if sub.BodyTranslations[lang] != "" {
				bodyLang = lang
			}
			group := viewmodel.MusicGroup{BodyLang: bodyLang, ID: sub.ID, Title: sub.Title.In(lang), Body: template.HTML(render.LibraryPolicy.Sanitize(musicBody(sub, lang)))}
			if search != "" && sub.Body != "" && musicMatches(musicProse(sub.Body+" "+musicBody(sub, lang)), search) {
				s := sections[sub.SectionID]
				v.Results = append(v.Results, viewmodel.MusicItem{Title: sub.Title.In(lang), OriginalTitle: sub.Title.In("ru"), Kind: "article", URL: musicURL("section", s.ID) + fmt.Sprintf("#_subsection%d", sub.ID), SectionTitle: s.Title.In(lang), SectionURL: musicURL("section", s.ID)})
			}
			for _, item := range c.Items {
				if item.SubsectionID != sub.ID {
					continue
				}
				i := convert(item)
				if search != "" {
					haystack := musicSearch(strings.Join([]string{item.Title.In("ru"), item.Title.In("en"), item.Title.In("fr"), sub.Title.In(lang)}, " "))
					if musicMatches(haystack, search) {
						v.Results = append(v.Results, i)
					}
				} else {
					group.Items = append(group.Items, i)
				}
			}
			if !v.Root && !v.Searching {
				v.Groups = append(v.Groups, group)
			}
		}
	}
	h.RenderPage(w, r, "music.html", v)
}

func musicBody(sub music.Subsection, lang string) string {
	if body := sub.BodyTranslations[lang]; body != "" {
		return body
	}
	return sub.Body
}
