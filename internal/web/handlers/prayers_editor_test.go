package handlers

import (
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/prayers"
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

type prayerEditorFixture struct {
	e              prayers.Entry
	saves, deletes int
}

func (f *prayerEditorFixture) List(context.Context, string) ([]prayers.Entry, error) {
	return []prayers.Entry{f.e}, nil
}
func (f *prayerEditorFixture) Get(context.Context, string) (prayers.Entry, error) { return f.e, nil }
func (f *prayerEditorFixture) Save(_ context.Context, e *prayers.Entry) error {
	if e.Code != "" && e.Revision != f.e.Revision {
		return prayers.ErrConflict
	}
	if err := e.Validate(); err != nil {
		return err
	}
	e.Code = "test"
	e.Revision++
	f.e = *e
	f.saves++
	return nil
}
func (f *prayerEditorFixture) Delete(context.Context, string, int64) error { f.deletes++; return nil }
func prayerEditorRouter(f *prayerEditorFixture, role string) http.Handler {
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
	h := &PrayerEditor{BaseHandler: BaseHandler{Renderer: render.NewEngine(tr), Translator: tr}, Store: f}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.admin_prayers", Url: "/admin/prayers"}})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	return r
}
func TestPrayerEditor(t *testing.T) {
	f := &prayerEditorFixture{e: prayers.Entry{Code: "test", Kind: "living", Type: "name", Text: "болящей Татианы", EN: "Tatiana, who is ill", FR: "Tatiana, malade", Position: 10, Revision: 1, Published: true}}
	for _, role := range []string{"", "guest"} {
		r := prayerEditorRouter(f, role)
		for _, path := range []string{"/admin/prayers", "/admin/prayers/new", "/admin/prayers/test"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			want := 303
			if role != "" {
				want = 403
			}
			if w.Code != want {
				t.Fatal("access", role, w.Code)
			}
		}
	}
	ts := httptest.NewTLSServer(prayerEditorRouter(f, "admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	csrf := ""
	for _, path := range []string{"/admin/prayers", "/admin/prayers/new", "/admin/prayers/test"} {
		resp, err := client.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("render", resp.StatusCode)
		}
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(string(b))
		if len(m) == 2 {
			csrf = html.UnescapeString(m[1])
		}
		if dir := os.Getenv("PRAYER_EDITOR_PREVIEW_DIR"); dir != "" {
			os.MkdirAll(dir, 0755)
			os.WriteFile(filepath.Join(dir, strings.ReplaceAll(path, "/", "_")+".html"), b, 0600)
		}
	}
	post := func(path string, v url.Values) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(v.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", ts.URL)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	v := url.Values{"code": {"test"}, "revision": {"1"}, "kind": {"living"}, "type": {"name"}, "text": {"Марии <script>evil()</script>"}, "position": {"20"}}
	if status, _ := post("/admin/prayers/save", v); status != 400 || f.saves != 0 {
		t.Fatal("CSRF bypass", status)
	}
	v.Set("csrf_token", csrf)
	if status, _ := post("/admin/prayers/save", v); status != 303 || f.saves != 1 || f.e.Published {
		t.Fatal("save/hide", status)
	}
	if status, body := post("/admin/prayers/save", v); status != 409 || strings.Contains(body, "<script>evil()</script>") || !strings.Contains(body, "Марии") {
		t.Fatal("stale/XSS form", status)
	}
	if status, _ := post("/admin/prayers/test/delete", url.Values{"csrf_token": {csrf}, "revision": {"2"}}); status != 400 || f.deletes != 0 {
		t.Fatal("unconfirmed delete")
	}
	if status, _ := post("/admin/prayers/test/delete", url.Values{"csrf_token": {csrf}, "revision": {"2"}, "confirm": {"yes"}}); status != 303 || f.deletes != 1 {
		t.Fatal("confirmed delete", status)
	}
}
