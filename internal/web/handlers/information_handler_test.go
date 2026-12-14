package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type informationFixture struct {
	rows map[string]db.GetInformationPageRow
	err  error
}

func (f *informationFixture) GetInformationPage(_ context.Context, p db.GetInformationPageParams) (db.GetInformationPageRow, error) {
	if f.err != nil {
		return db.GetInformationPageRow{}, f.err
	}
	r, ok := f.rows[p.Locale+p.Path]
	if !ok {
		return r, pgx.ErrNoRows
	}
	return r, nil
}
func informationRouter(t *testing.T) (*chi.Mux, *informationFixture) {
	t.Helper()
	f := &informationFixture{rows: map[string]db.GetInformationPageRow{}}
	var source struct {
		Pages []struct {
			Path, Section, Title, Body string
			SourcePath                 string `json:"source_path"`
		}
	}
	var localized struct {
		Translations []struct {
			Path                string `json:"page_path"`
			Locale, Title, Body string
		}
	}
	for _, folder := range []string{"../../../data/information/", "../../../data/information/community/", "../../../data/information/history/", "../../../data/information/ruined/", "../../../data/information/relics/"} {
		for path, target := range map[string]any{folder + "catalogue.json": &source, folder + "localized.json": &localized} {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal(b, target); err != nil {
				t.Fatal(err)
			}
		}
		for _, p := range source.Pages {
			r := db.GetInformationPageRow{Path: p.Path, Section: p.Section, SourcePath: p.SourcePath, Title: p.Title, Body: p.Body, ContentLang: "ru"}
			f.rows["ru"+p.Path] = r
		}
		for _, p := range localized.Translations {
			r := f.rows["ru"+p.Path]
			r.Title, r.Body, r.ContentLang = p.Title, p.Body, p.Locale
			f.rows[p.Locale+p.Path] = r
		}
	}
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\((?:E)?'([^']+)',\s*(?:E)?'(ru|en|fr)',\s*(?:E)?'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	h := &InformationHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: f}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			menu := []models.MenuItem{{Label: "menu.item.lib", Url: "/lib"}, {Label: "menu.item.lawyer", Url: "/lawyer"}, {Label: "menu.item.pilgrims", Url: "/pilgrims"}, {Label: "menu.item.contacts", Url: "/contacts"}, {Label: "menu.item.helios", Url: "/helios"}, {Label: "menu.item.history", Url: "/history"}, {Label: "menu.item.ruined", Url: "/ruined"}, {Label: "menu.item.relics", Url: "/relics"}}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), types.MenuKey, menu)))
		})
	})
	h.Register(r)
	return r, f
}

func TestInformationAllPagesLanguagesAndNavigation(t *testing.T) {
	r, f := informationRouter(t)
	for key, p := range f.rows {
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest("GET", p.Path, nil)
			req.AddCookie(&http.Cookie{Name: "lang", Value: p.ContentLang})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			body := html.UnescapeString(w.Body.String())
			if strings.Contains(body, `href="https://derzhavnaya.spb.ru/`) || strings.Contains(body, `href="http://derzhavnaya.spb.ru/`) {
				t.Fatal("Retired site link remains")
			}
			if p.Path == "/pilgrims" && !strings.Contains(body, `href="/contacts"`) {
				t.Fatal("Missing independent contact action")
			}
			if p.Path == "/helios" && strings.Count(body, `<img src="https://media.derzhavnaya.spb.ru/library/`) != 3 && strings.Count(body, `src="https://media.derzhavnaya.spb.ru/library/`) != 3 {
				t.Fatal("Missing migrated Helios images")
			}
			if p.Path == "/ruined" {
				if strings.Count(body, `data-gallery-photo=""`) != 34 || strings.Count(body, "<figcaption>") != 34 || strings.Count(body, `id="gallery-lightbox"`) != 1 {
					t.Fatal("Incomplete illustrated archive or lightbox")
				}
				if strings.Count(body, `href="#chapter-`) != 22 {
					t.Fatal("Missing church contents links")
				}
				if !strings.Contains(body, `src="/static/js/gallery-lightbox.js"`) {
					t.Fatal("Missing lightbox script")
				}
			}
			if p.Section == "relics" {
				if strings.Count(body, `id="gallery-lightbox"`) != 1 || !strings.Contains(body, `src="/static/js/gallery-lightbox.js"`) {
					t.Fatal("Missing relics lightbox")
				}
				if strings.Contains(body, `href="/lawyer/common"`) {
					t.Fatal("Unrelated lawyer breadcrumb")
				}
				if p.Path != "/relics" && !strings.Contains(body, `href="/relics"`) {
					t.Fatal("Missing relics breadcrumb")
				}
			}
			if p.Path == "/contacts" {
				for _, id := range []string{"7802154576", "784201001", "044030766", "40703810101000505592", "30101810400000000766", "1037858011960", "116963789425", "R506936892275", "Z565874080535", "E162288026904", "U172787073033", "B302292877084"} {
					if !strings.Contains(body, id) {
						t.Fatalf("Missing payment identifier: %s", id)
					}
				}
			}
			if w.Code != 200 || strings.Contains(body, "ZgotmplZ") {
				t.Fatalf("Bad rendering: %d", w.Code)
			}
			if !strings.Contains(body, `lang="`+p.ContentLang+`">`+p.Title) || !strings.Contains(body, `<article class="library-body" lang="`+p.ContentLang+`"`) {
				t.Fatal("Incorrect title or content language")
			}
			active := regexp.MustCompile(`<a[^>]*aria-current="page"[^>]*>`).FindAllString(body, -1)
			if len(active) != 1 || !strings.Contains(active[0], `href="/`+p.Section+`"`) {
				t.Fatalf("Wrong active navigation: %v", active)
			}
			nodes, err := xhtml.ParseFragment(strings.NewReader(p.Body), &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div})
			if err != nil {
				t.Fatal(err)
			}
			position := strings.Index(body, `<article class="library-body"`)
			var walk func(*xhtml.Node)
			walk = func(n *xhtml.Node) {
				if n.Type == xhtml.TextNode && strings.TrimSpace(n.Data) != "" {
					i := strings.Index(body[position:], n.Data)
					if i < 0 {
						t.Fatalf("Lost/reordered text: %q", n.Data)
					}
					position += i + len(n.Data)
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c)
				}
			}
			for _, n := range nodes {
				walk(n)
			}
			if dir := os.Getenv("INFORMATION_PREVIEW_DIR"); dir != "" && p.Section == "relics" {
				if e := os.MkdirAll(dir, 0700); e != nil {
					t.Fatal(e)
				}
				name := strings.ReplaceAll(p.Path, "/", "_") + "_" + p.ContentLang + ".html"
				if e := os.WriteFile(dir+"/"+name, w.Body.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
func TestInformationErrorsAliasesAndSanitization(t *testing.T) {
	r, f := informationRouter(t)
	for old, target := range map[string]string{"/ruined/": "/ruined", "/rh.html": "/ruined", "/history/": "/history", "/history.html": "/history", "/contacts/": "/contacts", "/contact.html": "/contacts", "/helios/": "/helios", "/road.html": "/helios", "/pilgrims/": "/pilgrims", "/pelerinage.html": "/pilgrims", "/lawyer/": "/lawyer", "/lawyer/index.html": "/lawyer", "/lawyer/common/": "/lawyer/common", "/lawyer/common/index.html": "/lawyer/common", "/lawyer/common/federal_law_125.html": "/lawyer/common/federal-law-125", "/lawyer/common/legal_positions.html": "/lawyer/common/legal-positions"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", old, nil))
		if w.Code != 308 || w.Header().Get("Location") != target {
			t.Fatal(old)
		}
	}
	p := f.rows["ru/pilgrims"]
	p.Body = `<p>Safe</p><script>alert(1)</script><a href="javascript:alert(1)">link</a>`
	f.rows["ru/pilgrims"] = p
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/pilgrims", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "alert(1)") {
		t.Fatal("Unsafe output")
	}
	for err, code := range map[error]int{pgx.ErrNoRows: 404, errors.New("offline"): 500} {
		f.err = err
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/pilgrims", nil))
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
}
