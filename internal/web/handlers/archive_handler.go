package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/legacy"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/web"
	"context"
	"encoding/xml"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"html/template"
	"net/http"
	"sort"
	"strings"
)

type archivePage struct{ Path, Source, Title, Body, Locale string }
type archiveRecording struct {
	Source, URL string
	Video       bool
}
type archiveStore interface {
	List(context.Context) ([]archivePage, error)
	Recordings(context.Context) ([]archiveRecording, error)
	Get(context.Context, string) (archivePage, error)
	Sitemap(context.Context) ([]string, error)
}
type archiveDB struct{ pool *pgxpool.Pool }

func (s archiveDB) Recordings(ctx context.Context) ([]archiveRecording, error) {
	rows, err := s.pool.Query(ctx, "SELECT source_path,url,video FROM web.archive_recording ORDER BY source_path")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []archiveRecording
	for rows.Next() {
		var r archiveRecording
		if err = rows.Scan(&r.Source, &r.URL, &r.Video); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s archiveDB) List(ctx context.Context) ([]archivePage, error) {
	rows, e := s.pool.Query(ctx, "SELECT path,source_path,title,locale FROM web.archive_page ORDER BY source_path")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []archivePage
	for rows.Next() {
		var p archivePage
		if e = rows.Scan(&p.Path, &p.Source, &p.Title, &p.Locale); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (s archiveDB) Get(ctx context.Context, path string) (archivePage, error) {
	var p archivePage
	e := s.pool.QueryRow(ctx, "SELECT path,source_path,title,body,locale FROM web.archive_page WHERE path=$1", path).Scan(&p.Path, &p.Source, &p.Title, &p.Body, &p.Locale)
	return p, e
}
func (s archiveDB) Sitemap(ctx context.Context) ([]string, error) {
	rows, e := s.pool.Query(ctx, `SELECT '/news/'||id FROM public.hram_news WHERE published
 UNION SELECT '/talks/'||id FROM public.hram_talk WHERE flag=1 AND COALESCE(answer,'')<>''
 UNION SELECT '/gallery/'||code FROM web.gallery_visible_category
 UNION SELECT '/lib/read/'||code FROM web.library_visible_document
 UNION SELECT path FROM web.information_page
 UNION SELECT path FROM web.archive_page
 UNION SELECT '/music/item/'||i.id FROM web.music_item i JOIN web.music_visible_item v ON v.id=i.id WHERE i.kind='score'`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if e = rows.Scan(&p); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type ArchiveHandler struct {
	BaseHandler
	Store archiveStore
}

func NewArchiveHandler(q *db.Queries, p *pgxpool.Pool, c *config.Config, r *render.Engine, t *translator.Translator) *ArchiveHandler {
	return &ArchiveHandler{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: archiveDB{p}}
}

type archiveView struct {
	Title, Locale, Search string
	Body                  template.HTML
	Pages                 []archivePage
	Recordings            []archiveRecording
	Detail, Foreign       bool
}

func (archiveView) ActiveMenuURL() string { return "/archive" }
func (h *ArchiveHandler) Register(r chi.Router) {
	r.Get("/archive", h.Page)
	r.Get("/archive/{code}", h.Page)
	r.Get("/search", h.Search)
	r.Get("/robots.txt", h.Robots)
	r.Get("/sitemap.xml", h.Sitemap)
	for _, name := range []string{"googlef4bfe30ecf1e214c.html", "yandex_1278feb2e6175845.html", "yandex_4c5f778db28206a2.txt"} {
		r.Get("/"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, web.Verification, "verification/"+strings.TrimPrefix(r.URL.Path, "/"))
		})
	}
}
func (h *ArchiveHandler) Page(w http.ResponseWriter, r *http.Request) {
	v := archiveView{Title: h.T(r, "archive.title"), Locale: GetLangFromCtx(r).String()}
	if chi.URLParam(r, "code") != "" {
		p, e := h.Store.Get(r.Context(), r.URL.Path)
		if errors.Is(e, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if e != nil {
			http.Error(w, "Internal Server Error", 500)
			return
		}
		v.Title = p.Title
		v.Locale = p.Locale
		v.Body = template.HTML(render.ArchivePolicy.Sanitize(p.Body))
		v.Detail = true
		v.Foreign = p.Locale != GetLangFromCtx(r).String()
	} else {
		var e error
		v.Pages, e = h.Store.List(r.Context())
		if e != nil {
			http.Error(w, "Internal Server Error", 500)
			return
		}
		v.Recordings, e = h.Store.Recordings(r.Context())
		if e != nil {
			http.Error(w, "Internal Server Error", 500)
			return
		}
	}
	h.RenderPage(w, r, "archive.html", v)
}
func (h *ArchiveHandler) Search(w http.ResponseWriter, r *http.Request) {
	h.RenderPage(w, r, "search.html", archiveView{Title: h.T(r, "search.title")})
}
func siteOrigin(r *http.Request) string {
	if strings.EqualFold(r.Host, "v2.derzhavnaya.spb.ru") {
		return "https://v2.derzhavnaya.spb.ru"
	}
	return "https://derzhavnaya.spb.ru"
}
func (h *ArchiveHandler) Robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /admin/\nDisallow: /login\nDisallow: /litchno/\nSitemap: " + siteOrigin(r) + "/sitemap.xml\n"))
}
func (h *ArchiveHandler) Sitemap(w http.ResponseWriter, r *http.Request) {
	paths, e := h.Store.Sitemap(r.Context())
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	paths = append(paths, legacy.PublicTargets()...)
	paths = append(paths, "/", "/news", "/talks", "/gallery", "/lib", "/music", "/archive", "/schedule", "/prayers")
	sort.Strings(paths)
	type entry struct {
		Loc string `xml:"loc"`
	}
	out := struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []entry  `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	previous := ""
	for _, path := range paths {
		if path == previous {
			continue
		}
		previous = path
		out.URLs = append(out.URLs, entry{siteOrigin(r) + path})
	}
	b, e := xml.Marshal(out)
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(append([]byte(xml.Header), b...))
}
