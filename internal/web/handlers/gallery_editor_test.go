package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/gallery"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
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

type galleryEditorFixture struct {
	galleryEditorStore
	album                   gallery.Album
	photo                   gallery.Photo
	saves, uploads, deletes int
}

func (f *galleryEditorFixture) Albums(context.Context) ([]gallery.Album, error) {
	return []gallery.Album{f.album}, nil
}
func (f *galleryEditorFixture) Album(context.Context, int64) (gallery.Album, error) {
	return f.album, nil
}
func (f *galleryEditorFixture) Photos(context.Context, int64, int) ([]gallery.Photo, error) {
	return []gallery.Photo{f.photo}, nil
}
func (f *galleryEditorFixture) Photo(context.Context, int64) (gallery.Photo, error) {
	return f.photo, nil
}
func (f *galleryEditorFixture) SaveAlbum(_ context.Context, a *gallery.Album) error {
	if a.ID > 0 && a.Revision != f.album.Revision {
		return gallery.ErrConflict
	}
	if e := a.Validate(); e != nil {
		return e
	}
	f.saves++
	a.ID = 10
	a.Revision++
	f.album = *a
	return nil
}
func (f *galleryEditorFixture) SavePhoto(_ context.Context, p *gallery.Photo) error {
	if p.Revision != f.photo.Revision {
		return gallery.ErrConflict
	}
	if e := p.Validate(); e != nil {
		return e
	}
	p.Revision++
	f.photo = *p
	f.saves++
	return nil
}
func (f *galleryEditorFixture) DeleteAlbum(context.Context, int64, int64) error {
	f.deletes++
	return nil
}
func (f *galleryEditorFixture) DeletePhoto(context.Context, int64, int64) error {
	f.deletes++
	return nil
}
func (f *galleryEditorFixture) Upload(_ context.Context, b []byte) (gallery.Asset, error) {
	_, _, a, e := gallery.Prepare(b)
	a.Key = "gallery/uploads/test.png"
	if e == nil {
		f.uploads++
	}
	return a, e
}
func (f *galleryEditorFixture) AddPhoto(_ context.Context, id int64, a gallery.Asset) (gallery.Photo, error) {
	return gallery.Photo{ID: 20, AlbumID: id, Key: a.Key, Width: a.Width, Height: a.Height}, nil
}
func galleryEditorRouter(f *galleryEditorFixture, role string) http.Handler {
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
	h := &GalleryEditor{BaseHandler: BaseHandler{Cfg: &config.Config{S3: config.S3Config{PublicBaseURL: "http://[::1]:8772"}}, Renderer: render.NewEngine(tr), Translator: tr}, Store: f, Media: f}
	r := chi.NewRouter()
	r.Use(auth.CSRF)
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: "actor", Role: role})
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.admin_gallery", Url: "/admin/gallery"}})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Register(r)
	return r
}
func galleryEditorSample() *galleryEditorFixture {
	return &galleryEditorFixture{album: gallery.Album{ID: 10, Revision: 1, Code: "album", Title: "Паломничество в монастырь", Description: `<p>Паломническая поездка <strong>прихожан</strong>.</p><script>evil()</script>`, Published: true, PhotoCount: 1}, photo: gallery.Photo{ID: 20, AlbumID: 10, Revision: 1, Key: "static/images/nika.png", Width: 800, Height: 600, Caption: "Богослужение в храме", Alt: "Иконостас", Published: true}}
}
func TestGalleryEditorAccess(t *testing.T) {
	for _, role := range []string{"", "guest"} {
		r := galleryEditorRouter(galleryEditorSample(), role)
		for _, path := range []string{"/admin/gallery", "/admin/gallery/new", "/admin/gallery/10", "/admin/gallery/photo/20"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			want := 303
			if role != "" {
				want = 403
			}
			if w.Code != want {
				t.Fatal("access allowed", role, path, w.Code)
			}
		}
	}
	r := galleryEditorRouter(galleryEditorSample(), "admin")
	for _, path := range []string{"/admin/gallery/save", "/admin/gallery/10/upload", "/admin/gallery/10/cover", "/admin/gallery/10/delete", "/admin/gallery/10/retry", "/admin/gallery/photo/20", "/admin/gallery/photo/20/delete", "/admin/gallery/photo/20/retry"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != 400 {
			t.Fatal("missing CSRF accepted", path, w.Code)
		}
	}
}
func TestGalleryEditorForms(t *testing.T) {
	f := galleryEditorSample()
	ts := httptest.NewTLSServer(galleryEditorRouter(f, "admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	get := func(path string) string {
		t.Helper()
		resp, e := client.Get(ts.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 || strings.Contains(string(b), "<script>evil()</script>") {
			t.Fatal("render failed", path, resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("editor cached")
		}
		return string(b)
	}
	token := func(b string) string {
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(b)
		if len(m) != 2 {
			t.Fatal("missing CSRF")
		}
		return html.UnescapeString(m[1])
	}
	for _, path := range []string{"/admin/gallery", "/admin/gallery/new", "/admin/gallery/10", "/admin/gallery/photo/20"} {
		b := get(path)
		if preview := os.Getenv("GALLERY_EDITOR_PREVIEW_DIR"); preview != "" {
			os.MkdirAll(preview, 0755)
			if e := os.WriteFile(filepath.Join(preview, strings.ReplaceAll(path, "/", "_")+".html"), []byte(b), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	csrf := token(get("/admin/gallery/10"))
	post := func(path string, values url.Values) (int, string) {
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", ts.URL)
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	data := url.Values{"csrf_token": {csrf}, "id": {"10"}, "revision": {"1"}, "parent": {"0"}, "cover": {"0"}, "sort": {"1"}, "title": {"Изменённый альбом"}, "description": {"<p>Новый текст</p>"}, "published": {"on"}}
	code, _ := post("/admin/gallery/save", data)
	if code != 303 || f.saves != 1 {
		t.Fatal("save failed", code)
	}
	code, body := post("/admin/gallery/save", data)
	if code != 409 || !strings.Contains(body, "Новый текст") {
		t.Fatal("stale save lost text", code)
	}
	code, _ = post("/admin/gallery/10/delete", url.Values{"csrf_token": {csrf}, "revision": {"2"}})
	if code != 400 || f.deletes != 0 {
		t.Fatal("delete without confirmation")
	}
	data = url.Values{"csrf_token": {csrf}, "id": {"20"}, "revision": {"1"}, "sort": {"4"}, "caption": {"Новая подпись"}, "alt": {"Описание"}}
	code, _ = post("/admin/gallery/photo/20", data)
	if code != 303 || f.photo.Published || f.photo.Caption != "Новая подпись" {
		t.Fatal("photo edit failed", code)
	}
	upload := func(payload []byte) int {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		part, _ := mw.CreateFormFile("photo", "test.png")
		part.Write(payload)
		mw.Close()
		req, _ := http.NewRequest("POST", ts.URL+"/admin/gallery/10/upload", &b)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("X-CSRF-Token", csrf)
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 6)))
	if code = upload(b.Bytes()); code != 200 || f.uploads != 1 {
		t.Fatal("valid photo failed", code)
	}
	if code = upload([]byte(`<svg onload="evil()"></svg>`)); code != 400 || f.uploads != 1 {
		t.Fatal("unsafe image accepted", code)
	}
}
