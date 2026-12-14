package handlers

import (
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/news"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"bytes"
	"context"
	"github.com/go-chi/chi/v5"
	"html"
	"image"
	"image/png"
	"io"
	"mime/multipart"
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

type newsEditorFixture struct {
	newsEditorStore
	doc            news.Document
	saves, uploads int
}

func (f *newsEditorFixture) List(context.Context, string, string, int) ([]news.Document, error) {
	return []news.Document{f.doc}, nil
}
func (f *newsEditorFixture) Get(context.Context, int64) (news.Document, error) { return f.doc, nil }
func (f *newsEditorFixture) Save(_ context.Context, d *news.Document, _ string) error {
	if d.ID > 0 && d.Revision != f.doc.Revision {
		return news.ErrConflict
	}
	if e := d.Validate(); e != nil {
		return e
	}
	f.saves++
	d.ID = 12
	d.Revision++
	f.doc = *d
	return nil
}
func (f *newsEditorFixture) Upload(_ context.Context, b []byte) (string, error) {
	_, _, e := news.Photo(b)
	if e == nil {
		f.uploads++
	}
	return "https://media.example/news/test.png", e
}
func editorRouter(f *newsEditorFixture, role string) http.Handler {
	tr := translator.NewTranslator(nil)
	tr.DB = galleryStrings{}
	h := NewsEditor{BaseHandler: BaseHandler{Translator: tr, Renderer: render.NewEngine(tr)}, Store: f, Media: f}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.admin_news", Url: "/admin/news"}})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	return r
}
func TestNewsEditorForms(t *testing.T) {
	f := &newsEditorFixture{doc: news.Document{ID: 12, Revision: 1, Date: "2026-12-14", Chapter: news.Church, Body: `<p>Приходские новости <strong>14 декабря</strong>.</p><img src="https://media.example/test.png" onerror="bad()"><script>bad()</script>`}}
	ts := httptest.NewTLSServer(editorRouter(f, "admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	read := func(path string) string {
		t.Helper()
		res, e := client.Get(ts.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != 200 {
			t.Fatalf("%s: %d %s", path, res.StatusCode, b)
		}
		return string(b)
	}
	token := func(body string) string {
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(body)
		if len(m) != 2 {
			t.Fatal("missing csrf")
		}
		return html.UnescapeString(m[1])
	}
	for _, path := range []string{"/admin/news", "/admin/news/new", "/admin/news/12"} {
		b := read(path)
		if strings.Contains(b, "<script>bad()") || strings.Contains(b, `onerror="bad()"`) {
			t.Fatal("unsafe HTML rendered")
		}
		if preview := os.Getenv("NEWS_PREVIEW_DIR"); preview != "" {
			os.MkdirAll(preview, 0755)
			if e := os.WriteFile(filepath.Join(preview, strings.ReplaceAll(path, "/", "_")+".html"), []byte(b), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	b := read("/admin/news/12")
	csrf := token(b)
	post := func(data url.Values) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+"/admin/news/save", strings.NewReader(data.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", ts.URL)
		res, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	data := url.Values{"csrf_token": {csrf}, "id": {"12"}, "revision": {"1"}, "date": {"2026-12-14"}, "chapter": {news.Church}, "body": {"<p>Новая новость</p>"}, "action": {"preview"}}
	code, b := post(data)
	if code != 200 || f.saves != 0 || !strings.Contains(b, "изменения ещё не сохранены") {
		t.Fatal("preview wrote data", code)
	}
	data.Set("action", "save")
	data.Set("published", "on")
	code, _ = post(data)
	if code != 200 || f.saves != 1 || !f.doc.Published {
		t.Fatal("save failed")
	}
	data.Set("body", "<p>Текст из старого окна</p>")
	_, b = post(data)
	if f.saves != 1 || !strings.Contains(b, "Новость уже изменена") || !strings.Contains(b, "Текст из старого окна") {
		t.Fatal("conflict lost edits")
	}
	data.Set("csrf_token", "bad")
	code, _ = post(data)
	if code != 400 || f.saves != 1 {
		t.Fatal("CSRF bypass", code, f.saves)
	}
	var photo bytes.Buffer
	png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("photo", "test.png")
	part.Write(photo.Bytes())
	mw.Close()
	req, _ := http.NewRequest("POST", ts.URL+"/admin/news/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", ts.URL)
	req.Header.Set("X-CSRF-Token", csrf)
	res, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || f.uploads != 1 {
		t.Fatal("upload failed", res.StatusCode)
	}
}
func TestNewsEditorAuthorization(t *testing.T) {
	for _, role := range []string{"", "guest", "editor"} {
		for _, path := range []string{"/admin/news", "/admin/news/new", "/admin/news/12"} {
			w := httptest.NewRecorder()
			editorRouter(&newsEditorFixture{}, role).ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			want := 403
			if role == "" {
				want = 303
			}
			if w.Code != want {
				t.Fatal(role, path, w.Code)
			}
		}
	}
}
