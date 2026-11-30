package handlers

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html"
)

type newsStore interface {
	ListNews(context.Context, db.ListNewsParams) ([]db.ListNewsRow, error)
	ListNewsYears(context.Context) ([]int32, error)
	ListGalleryLegacyPaths(context.Context) ([]db.ListGalleryLegacyPathsRow, error)
}

type NewsService struct{ Store newsStore }

func NewNewsService(queries *db.Queries) *NewsService { return &NewsService{Store: queries} }

func (s *NewsService) List(ctx context.Context, p db.ListNewsParams) ([]viewmodel.NewsItem, error) {
	rows, err := s.Store.ListNews(ctx, p)
	if err != nil {
		return nil, err
	}
	paths, err := s.Store.ListGalleryLegacyPaths(ctx)
	if err != nil {
		return nil, err
	}
	links := map[string]string{"/foto.html": "/gallery", "/news.html": "/news?section=church", "/cite_news.html": "/news?section=site"}
	for _, path := range []string{"/thought/", "/thought/index.html", "/mysli.html"} {
		links[path] = "/thoughts"
	}
	for _, path := range paths {
		links["/"+strings.TrimLeft(path.SourcePath.String, "/")] = galleryURL(path.Code)
	}
	items := make([]viewmodel.NewsItem, 0, len(rows))
	for _, row := range rows {
		item := viewmodel.NewsItem{URL: fmt.Sprintf("/news/%d", row.ID), Body: newsHTML(row.Body, links), BodyLang: row.BodyLang, Original: row.BodyLang != p.Locale, MoreURL: newsLink(row.Url, links), SectionKey: "news.church"}
		if row.Chapter == "НОВОСТИ САЙТА" {
			item.SectionKey = "news.site"
		}
		if row.Data.Valid {
			item.Date, item.DateISO = row.Data.Time.Format("02.01.2006"), row.Data.Time.Format("2006-01-02")
		}
		items = append(items, item)
	}
	return items, nil
}

// Keep links to migrated gallery albums on v2. Other historical relative links
// still belong to the original site, not to similarly named v2 routes.
func newsLink(raw string, gallery map[string]string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\\\x00\r\n") {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Opaque != "" {
		return ""
	}
	base, _ := url.Parse("https://derzhavnaya.spb.ru/")
	u = base.ResolveReference(u)
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	if u.Host == "" {
		return ""
	}
	host := strings.ToLower(u.Host)
	if host == "derzhavnaya.spb.ru" || host == "www.derzhavnaya.spb.ru" {
		if target, ok := gallery[u.Path]; ok && u.RawQuery == "" {
			return target
		}
		u.Scheme, u.Host = "https", "derzhavnaya.spb.ru"
	}
	return u.String()
}

func newsHTML(raw string, links map[string]string) template.HTML {
	clean := render.UgcPolicy.Sanitize(raw)
	doc, err := html.Parse(strings.NewReader(clean))
	if err != nil {
		return template.HTML(clean)
	}
	var body *html.Node
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "body" {
			body = n
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			attrs := n.Attr[:0]
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					attr.Val = newsLink(attr.Val, links)
					if attr.Val == "" {
						continue
					}
				}
				attrs = append(attrs, attr)
			}
			n.Attr = attrs
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(doc)
	if body == nil {
		return ""
	}
	var result strings.Builder
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		_ = html.Render(&result, child)
	}
	return template.HTML(result.String())
}

type NewsHandler struct {
	BaseHandler
	News *NewsService
}

func NewNewsHandler(queries *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator, news *NewsService) *NewsHandler {
	return &NewsHandler{BaseHandler: BaseHandler{DB: queries, Cfg: cfg, Renderer: renderer, Translator: trans}, News: news}
}

func (h *NewsHandler) Register(r chi.Router) {
	r.Get("/news", h.NewsPage)
	r.Get("/news/", h.NewsPage)
	r.Get("/news/{id}", h.NewsPage)
}

func (h *NewsHandler) NewsPage(w http.ResponseWriter, r *http.Request) {
	const pageSize = 20
	p := db.ListNewsParams{Locale: GetLangFromCtx(r).String(), PageLimit: pageSize + 1}
	view := viewmodel.NewsView{Title: h.T(r, "menu.item.news"), Section: r.URL.Query().Get("section")}
	page := int64(1)
	if id := chi.URLParam(r, "id"); id != "" {
		parsed, err := strconv.ParseInt(id, 10, 32)
		if err != nil || parsed <= 0 {
			http.NotFound(w, r)
			return
		}
		p.NewsID, p.PageLimit, view.Detail = int32(parsed), 1, true
	} else {
		if raw := r.URL.Query().Get("page"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || parsed < 1 || parsed > 1000000 {
				http.Error(w, "Invalid page", 400)
				return
			}
			page = parsed
		}
		if raw := r.URL.Query().Get("year"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || parsed < 1 || parsed > 9999 {
				http.Error(w, "Invalid year", 400)
				return
			}
			p.NewsYear, view.Year = int32(parsed), int32(parsed)
		}
		switch view.Section {
		case "", "all":
			view.Section = "all"
		case "church":
			p.Chapter = "ОБЩЕЦЕРКОВНЫЕ"
		case "site":
			p.Chapter = "НОВОСТИ САЙТА"
		default:
			http.Error(w, "Invalid section", 400)
			return
		}
		p.PageOffset = int32(page-1) * pageSize
		years, err := h.News.Store.ListNewsYears(r.Context())
		if err != nil {
			h.newsError(w, err)
			return
		}
		view.Years = years
	}
	items, err := h.News.List(r.Context(), p)
	if err != nil {
		h.newsError(w, err)
		return
	}
	if len(items) == 0 && (view.Detail || page > 1) {
		http.NotFound(w, r)
		return
	}
	pageURL := func(number int64) string {
		query := url.Values{"page": {strconv.FormatInt(number, 10)}}
		if view.Year != 0 {
			query.Set("year", strconv.Itoa(int(view.Year)))
		}
		if view.Section != "all" {
			query.Set("section", view.Section)
		}
		return "/news?" + query.Encode()
	}
	if len(items) > pageSize {
		view.NextURL = pageURL(page + 1)
		items = items[:pageSize]
	}
	if page > 1 {
		view.PreviousURL = pageURL(page - 1)
	}
	view.Items = items
	if view.Detail {
		view.Title += " — " + items[0].Date
	}
	h.RenderPage(w, r, "news.html", view)
}

func (h *NewsHandler) newsError(w http.ResponseWriter, err error) {
	log.Error().Err(err).Msg("Failed to load news")
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
