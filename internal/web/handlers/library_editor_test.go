package handlers

import (
	"Derzhavnaya/internal/library"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"context"
	"github.com/go-chi/chi/v5"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type libraryEditorFixture struct {
	d                      library.Record
	saves, queues, deletes int
}

func (f *libraryEditorFixture) Get(context.Context, string, string) (library.Record, error) {
	return f.d, nil
}
func (f *libraryEditorFixture) List(_ context.Context, kind, search string, offset, limit int) ([]library.Record, error) {
	if kind == "document" {
		return []library.Record{f.d}, nil
	}
	return []library.Record{{Kind: kind, Key: "10", Title: "Духовное чтение", Published: true}}, nil
}
func (f *libraryEditorFixture) Save(_ context.Context, d *library.Record) error {
	if d.Key != "" && d.Revision != f.d.Revision {
		return library.ErrConflict
	}
	if err := d.Validate(); err != nil {
		return err
	}
	d.Key = "article-test"
	d.Revision++
	f.d = *d
	f.saves++
	return nil
}
func (f *libraryEditorFixture) Delete(context.Context, string, string, int64) error {
	f.deletes++
	return nil
}
func (f *libraryEditorFixture) Translations(context.Context, string, string) ([]library.Translation, error) {
	return []library.Translation{{Locale: "en", Status: "missing"}, {Locale: "fr", Status: "ready"}}, nil
}
func (f *libraryEditorFixture) Queue(_ context.Context, kind, key, locale string, revision int64) error {
	if revision != f.d.Revision {
		return library.ErrConflict
	}
	f.queues++
	return nil
}
func (f *libraryEditorFixture) Cancel(context.Context, string, string, string) error { return nil }
func (f *libraryEditorFixture) Upload(_ context.Context, b []byte, name string) (music.Asset, error) {
	_, _, a, e := library.Prepare(b, name)
	return a, e
}
func TestLibraryEditor(t *testing.T) {
	f := &libraryEditorFixture{d: library.Record{Kind: "document", Key: "article-test", Title: "О церковной жизни", Body: `<h2 id="chapter">Вступление</h2><p>Текст статьи со <strong>сносками</strong>.</p>`, Published: true, Revision: 1}}
	for _, role := range []string{"", "guest"} {
		router := libraryEditorRouter(f, role)
		for _, path := range []string{"/admin/library", "/admin/library/new", "/admin/library/document/article-test"} {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			want := 303
			if role != "" {
				want = 403
			}
			if w.Code != want {
				t.Fatal("access", role, w.Code)
			}
		}
	}
	ts := httptest.NewTLSServer(libraryEditorRouter(f, "admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	csrf := ""
	for _, path := range []string{"/admin/library", "/admin/library?kind=document", "/admin/library/new?kind=section", "/admin/library/new?kind=subsection", "/admin/library/new?kind=entry", "/admin/library/document/article-test"} {
		resp, err := client.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("render", path, resp.StatusCode, string(b))
		}
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(string(b))
		if len(m) == 2 {
			csrf = html.UnescapeString(m[1])
		}
		if dir := os.Getenv("LIBRARY_EDITOR_PREVIEW_DIR"); dir != "" {
			os.MkdirAll(dir, 0755)
			os.WriteFile(filepath.Join(dir, strings.NewReplacer("/", "_", "?", "_", "&", "_").Replace(path)+".html"), b, 0600)
		}
	}
	post := func(path string, v url.Values) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(v.Encode()))
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	v := url.Values{"kind": {"document"}, "key": {"article-test"}, "revision": {"1"}, "parent": {"0"}, "position": {"0"}, "size": {"0"}, "title": {"Название <script>evil()</script>"}, "body": {"<p>Новый текст 2026</p>"}}
	if status, _ := post("/admin/library/save", v); status != 400 || f.saves != 0 {
		t.Fatal("CSRF bypass")
	}
	v.Set("csrf_token", csrf)
	if status, _ := post("/admin/library/save", v); status != 303 || f.saves != 1 || f.queues != 0 || f.d.Published {
		t.Fatal("save auto-queued or failed", status)
	}
	if status, b := post("/admin/library/save", v); status != 409 || strings.Contains(b, "<script>evil()</script>") || !strings.Contains(b, "Новый текст") {
		t.Fatal("stale edit/XSS", status)
	}
	tr := url.Values{"csrf_token": {csrf}, "locale": {"en"}, "revision": {"2"}}
	if status, _ := post("/admin/library/document/article-test/translate", tr); status != 400 || f.queues != 0 {
		t.Fatal("unconfirmed paid translation")
	}
	tr.Set("confirm", "yes")
	tr.Set("revision", "1")
	if status, _ := post("/admin/library/document/article-test/translate", tr); status != 409 || f.queues != 0 {
		t.Fatal("stale estimate accepted")
	}
	tr.Set("revision", "2")
	if status, _ := post("/admin/library/document/article-test/translate", tr); status != 303 || f.queues != 1 {
		t.Fatal("confirmed translation", status)
	}
}
func libraryEditorRouter(f *libraryEditorFixture, role string, pages ...*InformationEditor) http.Handler {
	tr := translator.NewTranslator(nil)
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	tr.DB = dictionary
	h := &LibraryEditor{BaseHandler: BaseHandler{Renderer: render.NewEngine(tr), Translator: tr}, Store: f, Media: f}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			menu := models.MenuItem{Label: "menu.item.admin_library", Url: "/admin/library"}
			if len(pages) > 0 {
				menu = models.MenuItem{Label: "menu.item.admin_pages", Url: "/admin/pages"}
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{menu})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	for _, page := range pages {
		page.BaseHandler = h.BaseHandler
		page.Register(r)
	}
	return r
}
