package handlers

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func TestPublicMediaURL(t *testing.T) {
	for _, tc := range []struct{ base, key, want string }{
		{"https://media.derzhavnaya.spb.ru/", "gallery/photo 1.jpg", "https://media.derzhavnaya.spb.ru/gallery/photo%201.jpg"},
		{"https://media.test/base", "folder/фото#1.jpg", "https://media.test/base/folder/%D1%84%D0%BE%D1%82%D0%BE%231.jpg"},
		{"https://media.test", "../secret", ""}, {"https://media.test", "/absolute.jpg", ""},
		{"https://media.test", "a\\b.jpg", ""}, {"https://media.test?token=1", "a.jpg", ""},
		{"javascript:alert(1)", "a.jpg", ""}, {"https://user:pass@media.test", "a.jpg", ""},
	} {
		if got := publicMediaURL(tc.base, tc.key); got != tc.want {
			t.Errorf("%q + %q = %q, want %q", tc.base, tc.key, got, tc.want)
		}
	}
}

type galleryFixture struct{ last db.ListGalleryPhotosParams }

func (f *galleryFixture) GetGalleryCategory(_ context.Context, p db.GetGalleryCategoryParams) (db.GetGalleryCategoryRow, error) {
	if p.Code != "album" {
		return db.GetGalleryCategoryRow{}, pgx.ErrNoRows
	}
	return db.GetGalleryCategoryRow{ID: 1, Code: "album", Title: "Album", TitleLang: "en", Description: `<p>Description</p><script>alert(1)</script>`, DescriptionLang: "en"}, nil
}
func (f *galleryFixture) ListGalleryCategories(context.Context, db.ListGalleryCategoriesParams) ([]db.ListGalleryCategoriesRow, error) {
	return nil, nil
}
func (f *galleryFixture) GetGalleryAncestors(context.Context, db.GetGalleryAncestorsParams) ([]db.GetGalleryAncestorsRow, error) {
	return []db.GetGalleryAncestorsRow{{Code: "album", Title: "Album", TitleLang: "en"}}, nil
}
func (f *galleryFixture) ListGalleryPhotos(_ context.Context, p db.ListGalleryPhotosParams) ([]db.ListGalleryPhotosRow, error) {
	f.last = p
	if p.PageOffset > 0 {
		return nil, nil
	}
	rows := make([]db.ListGalleryPhotosRow, 37)
	for i := range rows {
		rows[i] = db.ListGalleryPhotosRow{ID: int32(i), ObjectKey: "gallery/original.jpg", ThumbnailObjectKey: "gallery/thumb.jpg", Width: 800, Height: 600, Caption: `<script>caption</script>`, CaptionLang: "ru", Alt: `a "quoted" photo`, AltLang: "en"}
	}
	return rows, nil
}

type galleryStrings struct{}

func (galleryStrings) GetTranslation(_ context.Context, p db.GetTranslationParams) (db.WebTranslation, error) {
	return db.WebTranslation{Value: p.Key}, nil
}

func TestGalleryHTTP(t *testing.T) {
	trans := translator.NewTranslator(nil)
	trans.DB = galleryStrings{}
	fixture := &galleryFixture{}
	handler := &GalleryHandler{BaseHandler: BaseHandler{Cfg: &config.Config{S3: config.S3Config{PublicBaseURL: "https://media.test"}}, Translator: trans, Renderer: render.NewEngine(trans)}, Store: fixture}
	router := chi.NewRouter()
	router.Use(LanguageMiddleware)
	handler.Register(router)
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/gallery", 200}, {"/gallery/album", 200}, {"/gallery/missing", 404},
		{"/gallery/album?page=2", 404}, {"/gallery/album?page=-1", 400},
		{"/gallery/album?page=9999999999999", 400}, {"/gallery?page=2", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			out := httptest.NewRecorder()
			router.ServeHTTP(out, httptest.NewRequest("GET", tc.path, nil))
			if out.Code != tc.status {
				t.Fatalf("status %d: %s", out.Code, out.Body.String())
			}
			if tc.path == "/gallery/album" {
				body := out.Body.String()
				if strings.Count(body, "<figure ") != 36 || !strings.Contains(body, `/gallery/album?page=2`) {
					t.Fatal("pagination failed")
				}
				if !strings.Contains(body, `src="https://media.test/gallery/original.jpg"`) || strings.Contains(body, `gallery/thumb.jpg`) || !strings.Contains(body, `href="https://media.test/gallery/original.jpg"`) {
					t.Fatal("incorrect media URLs")
				}
				if strings.Contains(body, "<script>") || strings.Contains(body, "alert(1)") || !strings.Contains(body, "&lt;script&gt;caption&lt;/script&gt;") {
					t.Fatal("unsafe HTML")
				}
				if fixture.last.PageLimit != 37 || fixture.last.PageOffset != 0 {
					t.Fatal("wrong database pagination")
				}
			}
		})
	}
}
