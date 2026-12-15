package handlers

import (
	"context"
	"errors"
	"html"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/talks"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
)

type talksFixture struct {
	talksEditorStore
	doc            talks.Document
	submits, saves int
	submitError    error
	now            time.Time
}

func (f *talksFixture) List(context.Context, string, string, int) ([]talks.Document, error) {
	return []talks.Document{f.doc}, nil
}
func (f *talksFixture) Get(context.Context, int64) (talks.Document, error) { return f.doc, nil }
func (f *talksFixture) Save(_ context.Context, d *talks.Document, actor string) error {
	if d.Revision != f.doc.Revision {
		return talks.ErrConflict
	}
	if actor == "" {
		return errors.New("missing actor")
	}
	f.saves++
	d.Revision++
	f.doc = *d
	return nil
}
func (f *talksFixture) Submit(context.Context, string, string, string, string, string) error {
	f.submits++
	return f.submitError
}
func talksEditorRouter(f *talksFixture, role string) http.Handler {
	tr := translator.NewTranslator(nil)
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		content, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(content), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	tr.DB = dictionary
	f.now = time.Now()
	h := &TalksEditor{BaseHandler: BaseHandler{Translator: tr, Renderer: render.NewEngine(tr)}, Store: f, Tokens: talks.NewFormTokenSigner([]byte(strings.Repeat("test-only-key", 4))), Now: func() time.Time { return f.now }}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	return r
}
func TestQuestionsPublicFormAndModeration(t *testing.T) {
	f := &talksFixture{doc: talks.Document{ID: 42, Revision: 1, Name: "Имя", Email: "private@example.test", Question: "<p>Вопрос</p><script>bad()</script>", Answer: "", State: "pending", ScreeningStatus: "ready", ScreeningVerdict: "suspicious", ScreeningReason: "<script>assessment()</script>"}}
	for _, role := range []string{"", "reader", "admin"} {
		t.Run(role, func(t *testing.T) {
			ts := httptest.NewTLSServer(talksEditorRouter(f, role))
			defer ts.Close()
			client := ts.Client()
			client.Jar, _ = cookiejar.New(nil)
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			get := func(path string) (int, string) {
				t.Helper()
				r, e := client.Get(ts.URL + path)
				if e != nil {
					t.Fatal(e)
				}
				defer r.Body.Close()
				b, _ := io.ReadAll(r.Body)
				return r.StatusCode, string(b)
			}
			input := func(body, name string) string {
				t.Helper()
				m := regexp.MustCompile(`name="` + name + `" value="([^"]*)"`).FindStringSubmatch(body)
				if len(m) != 2 {
					t.Fatal("missing input", name)
				}
				return html.UnescapeString(m[1])
			}
			post := func(path string, data url.Values) (int, string) {
				t.Helper()
				r, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(data.Encode()))
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				r.Header.Set("Origin", ts.URL)
				res, e := client.Do(r)
				if e != nil {
					t.Fatal(e)
				}
				defer res.Body.Close()
				b, _ := io.ReadAll(res.Body)
				return res.StatusCode, string(b)
			}
			status, body := get("/talks/ask")
			if status != 200 || strings.Contains(body, "private@example.test") {
				t.Fatal("public form exposed private data")
			}
			if dir := os.Getenv("TALKS_PREVIEW_DIR"); dir != "" {
				os.MkdirAll(dir, 0755)
				os.WriteFile(filepath.Join(dir, "ask.html"), []byte(body), 0600)
			}
			data := url.Values{"csrf_token": {input(body, "csrf_token")}, "request_id": {input(body, "request_id")}, "name": {"Анна"}, "email": {""}, "question": {"Можно ли прийти?"}, "consent": {"yes"}}
			data.Set("form_token", input(body, "form_token"))
			before := f.submits
			status, fastBody := post("/talks/ask", data)
			if status != 200 || f.submits != before || !strings.Contains(fastBody, "Можно ли прийти?") {
				t.Fatal("fast submission accepted or text lost")
			}
			f.now = f.now.Add(4 * time.Second)
			missing := maps.Clone(data)
			missing.Del("form_token")
			status, _ = post("/talks/ask", missing)
			if status != 200 || f.submits != before {
				t.Fatal("missing token accepted")
			}
			bad := maps.Clone(data)
			bad.Del("csrf_token")
			status, _ = post("/talks/ask", bad)
			if status != 400 || f.submits != before {
				t.Fatal("csrf bypass", status, f.submits, before)
			}
			bad = maps.Clone(data)
			bad.Del("consent")
			status, _ = post("/talks/ask", bad)
			if status != 200 || f.submits != before {
				t.Fatal("consent bypass")
			}
			bad = maps.Clone(data)
			bad.Set("website", "spam")
			status, _ = post("/talks/ask", bad)
			if status != 303 || f.submits != before {
				t.Fatal("honeypot bypass")
			}
			f.submitError = errors.New("database unavailable")
			status, body = post("/talks/ask", data)
			if status != 200 || !strings.Contains(body, "Можно ли прийти?") {
				t.Fatal("lost question on storage error")
			}
			f.submitError = nil
			// An expired form is refreshed without losing text or idempotency ID.
			f.now = f.now.Add(25 * time.Hour)
			status, body = post("/talks/ask", data)
			if status != 200 || !strings.Contains(body, "Можно ли прийти?") || input(body, "request_id") != data.Get("request_id") {
				t.Fatal("expired form recovery failed")
			}
			data.Set("form_token", input(body, "form_token"))
			f.now = f.now.Add(4 * time.Second)
			status, _ = post("/talks/ask", data)
			if status != 303 {
				t.Fatal("valid submission rejected", status)
			}
			for _, path := range []string{"/admin/talks", "/admin/talks/42"} {
				status, body = get(path)
				if role != "admin" {
					want := 403
					if role == "" {
						want = 303
					}
					if status != want || strings.Contains(body, "private@example.test") {
						t.Fatal("unauthorized admin access", role, path, status)
					}
					continue
				}
				if status != 200 {
					t.Fatal("admin page failed", status, body)
				}
				if !strings.Contains(body, "Подозрительный вопрос") || strings.Contains(body, "<script>assessment()") {
					t.Fatal("missing or unsafe assessment")
				}
				if dir := os.Getenv("TALKS_PREVIEW_DIR"); dir != "" {
					os.WriteFile(filepath.Join(dir, strings.ReplaceAll(path, "/", "_")+".html"), []byte(body), 0600)
				}
			}
			if role != "admin" {
				status, _ = post("/admin/talks/save", data)
				if status != 401 && status != 403 {
					t.Fatal("unauthorized write", status)
				}
				return
			}
			_, body = get("/admin/talks/42")
			if strings.Contains(body, "<script>bad()") || !strings.Contains(body, "private@example.test") {
				t.Fatal("unsafe or incomplete admin content")
			}
			edit := url.Values{"csrf_token": {input(body, "csrf_token")}, "id": {"42"}, "revision": {"1"}, "name": {"Имя"}, "email": {"private@example.test"}, "question": {"Вопрос"}, "answer": {""}, "state": {"published"}, "action": {"save"}}
			beforeSaves := f.saves
			status, _ = post("/admin/talks/save", edit)
			if status != 200 || f.saves != beforeSaves {
				t.Fatal("published without answer")
			}
			edit.Set("answer", "Ответ")
			edit.Set("action", "preview")
			status, _ = post("/admin/talks/save", edit)
			if status != 200 || f.saves != beforeSaves {
				t.Fatal("preview wrote data")
			}
			edit.Set("action", "save")
			status, _ = post("/admin/talks/save", edit)
			if status != 303 || f.saves != beforeSaves+1 {
				t.Fatal("save failed", status)
			}
			status, body = post("/admin/talks/save", edit)
			if status != 200 || f.saves != beforeSaves+1 || !strings.Contains(body, "другой вкладке") {
				t.Fatal("stale edit not protected")
			}
		})
	}
}
