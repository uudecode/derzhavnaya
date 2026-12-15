package handlers

import (
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"bytes"
	"context"
	"encoding/json"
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

type musicEditorFixture struct {
	e              music.Document
	saves, deletes int
}

func (f *musicEditorFixture) List(context.Context) ([]music.Document, error) {
	return []music.Document{{Kind: "section", ID: 12, Title: "Богослужебные песнопения"}, {Kind: "subsection", ID: 18, ParentID: 12, Title: "Литургия"}, f.e}, nil
}
func (f *musicEditorFixture) Get(context.Context, string, int) (music.Document, error) {
	return f.e, nil
}
func (f *musicEditorFixture) Save(_ context.Context, e *music.Document) error {
	if e.ID != 0 && e.Revision != f.e.Revision {
		return music.ErrConflict
	}
	if err := e.Validate(); err != nil {
		return err
	}
	e.ID = 80
	e.Revision++
	f.e = *e
	f.saves++
	return nil
}
func (f *musicEditorFixture) Delete(context.Context, string, int, int64) error {
	f.deletes++
	return nil
}
func musicEditorRouter(f *musicEditorFixture, role string) http.Handler {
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
	h := &MusicEditor{BaseHandler: BaseHandler{Renderer: render.NewEngine(tr), Translator: tr}, Store: f, Media: f}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.admin_music", Url: "/admin/music"}})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	return r
}

func (f *musicEditorFixture) Retry(context.Context, string, int) error { return nil }
func (f *musicEditorFixture) Upload(_ context.Context, b []byte) (music.Asset, error) {
	_, _, a, err := music.PrepareFile(b)
	a.URL = "https://media.derzhavnaya.spb.ru/music/test.png"
	return a, err
}
func TestMusicEditor(t *testing.T) {
	f := &musicEditorFixture{e: music.Document{ID: 80, Kind: "item", ParentID: 18, Title: "Божественная литургия", Body: "Ноты для приходского хора", ItemKind: "score", FileURL: "https://media.derzhavnaya.spb.ru/test.pdf", Format: "PDF", Pages: json.RawMessage(`[]`), MIDI: json.RawMessage(`[]`), Audio: json.RawMessage(`[]`), Revision: 1, Published: true, Titles: music.Text{"ru": "Божественная литургия", "en": "Divine Liturgy", "fr": "Divine Liturgie"}}}
	for _, role := range []string{"", "guest"} {
		r := musicEditorRouter(f, role)
		for _, path := range []string{"/admin/music", "/admin/music/new", "/admin/music/item/80"} {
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
	ts := httptest.NewTLSServer(musicEditorRouter(f, "admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	csrf := ""
	for _, path := range []string{"/admin/music", "/admin/music/new", "/admin/music/new?kind=section", "/admin/music/new?kind=subsection&parent=12", "/admin/music/item/80"} {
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
		if dir := os.Getenv("MUSIC_EDITOR_PREVIEW_DIR"); dir != "" {
			os.MkdirAll(dir, 0755)
			os.WriteFile(filepath.Join(dir, strings.NewReplacer("/", "_", "?", "_", "&", "_").Replace(path)+".html"), b, 0600)
		}
	}
	var pngFile bytes.Buffer
	if err := png.Encode(&pngFile, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		data   []byte
		token  string
		status int
	}{
		{"image.png", pngFile.Bytes(), csrf, 200},
		{"fake.png", []byte("<html>not an image</html>"), csrf, 400},
		{"image.png", pngFile.Bytes(), "", 400},
	} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", tc.name)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(tc.data)
		writer.Close()
		req, _ := http.NewRequest("POST", ts.URL+"/admin/music/upload", &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("X-CSRF-Token", tc.token)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Fatalf("upload %s: %d, %s", tc.name, resp.StatusCode, response)
		}
		if tc.status == 200 {
			var asset music.Asset
			if json.Unmarshal(response, &asset) != nil || asset.Category != "image" || asset.Width != 8 || asset.URL == "" {
				t.Fatal("invalid upload response", string(response))
			}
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
	v := url.Values{"kind": {"item"}, "id": {"80"}, "revision": {"1"}, "parent": {"18"}, "position": {"20"}, "size": {"0"}, "title": {"Песнопение <script>evil()</script>"}, "body": {"Новое описание"}, "item_kind": {"score"}, "file_url": {"https://media.derzhavnaya.spb.ru/test.pdf"}, "format": {"PDF"}, "pages": {"[]"}, "midi": {"[]"}, "audio": {"[]"}}
	if status, _ := post("/admin/music/save", v); status != 400 || f.saves != 0 {
		t.Fatal("CSRF bypass", status)
	}
	v.Set("csrf_token", csrf)
	if status, _ := post("/admin/music/save", v); status != 303 || f.saves != 1 || f.e.Published {
		t.Fatal("save/hide", status)
	}
	if status, body := post("/admin/music/save", v); status != 409 || strings.Contains(body, "<script>evil()</script>") || !strings.Contains(body, "Песнопение") {
		t.Fatal("stale/XSS form", status)
	}
	if status, _ := post("/admin/music/item/80/delete", url.Values{"csrf_token": {csrf}, "revision": {"2"}}); status != 400 || f.deletes != 0 {
		t.Fatal("unconfirmed delete")
	}
	if status, _ := post("/admin/music/item/80/delete", url.Values{"csrf_token": {csrf}, "revision": {"2"}, "confirm": {"yes"}}); status != 303 || f.deletes != 1 {
		t.Fatal("confirmed delete", status)
	}
}
