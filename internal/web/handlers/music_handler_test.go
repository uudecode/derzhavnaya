package handlers

import (
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type musicFixture struct{ catalogue music.Catalogue }

func (f *musicFixture) Load(context.Context) (music.Catalogue, error) { return f.catalogue, nil }
func musicRouter(t *testing.T) (*chi.Mux, *musicFixture) {
	t.Helper()
	f := &musicFixture{}
	b, e := os.ReadFile("../../../data/music/catalogue.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &f.catalogue); e != nil {
		t.Fatal(e)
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
	h := &MusicHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: f}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			menu := []models.MenuItem{{Label: "menu.item.lib", Url: "/lib"}, {Label: "menu.item.music", Url: "/music", Icon: "🎶"}}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), types.MenuKey, menu)))
		})
	})
	h.Register(r)
	return r, f
}
func TestMusicCatalogueRendering(t *testing.T) {
	r, f := musicRouter(t)
	paths := []string{"/music"}
	for _, s := range f.catalogue.Sections {
		paths = append(paths, musicURL("section", s.ID))
	}
	for _, i := range f.catalogue.Items {
		if i.Kind == "score" {
			paths = append(paths, musicURL("item", i.ID))
		}
	}
	for _, lang := range []string{"ru", "en", "fr"} {
		for _, path := range paths {
			t.Run(lang+path, func(t *testing.T) {
				req := httptest.NewRequest("GET", path, nil)
				req.AddCookie(&http.Cookie{Name: "lang", Value: lang})
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				body := html.UnescapeString(w.Body.String())
				if w.Code != 200 || strings.Contains(body, "ZgotmplZ") || strings.Contains(body, ">music.") {
					t.Fatalf("render %d %s", w.Code, body)
				}
				active := regexp.MustCompile(`<a[^>]*aria-current="page"[^>]*>`).FindAllString(body, -1)
				if len(active) != 1 || !strings.Contains(active[0], `href="/music"`) {
					t.Fatal("wrong active menu", active)
				}
				if strings.Contains(body, `href="https://derzhavnaya.spb.ru/`) || strings.Contains(body, `href="http://derzhavnaya.spb.ru/`) {
					t.Fatal("legacy host")
				}
				for _, i := range f.catalogue.Items {
					if path == musicURL("item", i.ID) {
						if !strings.Contains(body, i.Title.In(lang)) || strings.Count(body, `<figcaption>`) != len(i.Pages) {
							t.Fatal("incomplete score")
						}
						for _, p := range i.Pages {
							if !strings.Contains(body, p.URL) {
								t.Fatal("missing score page")
							}
						}
						for _, m := range i.MIDI {
							if !strings.Contains(body, m.URL) {
								t.Fatal("missing MIDI")
							}
						}
					}
				}
				if dir := os.Getenv("MUSIC_PREVIEW_DIR"); dir != "" {
					if e := os.MkdirAll(dir, 0700); e != nil {
						t.Fatal(e)
					}
					name := strings.ReplaceAll(strings.Trim(path, "/"), "/", "_") + "_" + lang + ".html"
					if e := os.WriteFile(filepath.Join(dir, name), w.Body.Bytes(), 0600); e != nil {
						t.Fatal(e)
					}
				}
			})
		}
	}
}
func TestMusicSearchAndAliases(t *testing.T) {
	r, _ := musicRouter(t)
	for _, tc := range []struct {
		path, contains string
		status         int
	}{
		{"/music?q=" + url.QueryEscape("блаженны московский"), "/music/item/68", 200},
		{"/music?q=" + url.QueryEscape("жук"), "/music/section/10#_subsection24", 200},
		{"/music/section/12?q=Kastalsky", "/music/item/41", 200},
		{"/music?q=zzxxnotfound", "По этому запросу ничего не найдено", 200},
		{"/music?q=" + strings.Repeat("a", 201), "", 400},
		{"/music/item/999", "", 404}, {"/music/section/999", "", 404}, {"/music/item/67", "", 404},
		{"/stan2.html?parent=15", "/music/section/15", 308}, {"/stan.html", "/music", 308},
		{"/note/znam/derzhavnaya-kondak.html", "/music/item/79", 308},
	} {
		t.Run(fmt.Sprint(tc.path), func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != tc.status {
				t.Fatal(w.Code)
			}
			body := html.UnescapeString(w.Body.String()) + w.Header().Get("Location")
			if !strings.Contains(body, tc.contains) {
				t.Fatal("missing", tc.contains)
			}
		})
	}
}
