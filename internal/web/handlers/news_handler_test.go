package handlers

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type newsFixture struct {
	last db.ListNewsParams
	fail bool
}

func (f *newsFixture) ListNews(_ context.Context, p db.ListNewsParams) ([]db.ListNewsRow, error) {
	f.last = p
	if f.fail {
		return nil, errors.New("test database unavailable")
	}
	if p.NewsID == 999 || p.PageOffset > 20 || p.NewsYear == 1999 {
		return nil, nil
	}
	count := 21
	if p.NewsID != 0 || p.PageOffset > 0 {
		count = 1
	}
	rows := make([]db.ListNewsRow, count)
	for i := range rows {
		rows[i] = db.ListNewsRow{ID: int32(100 - i), Data: pgtype.Date{Time: time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC), Valid: true}, Chapter: "ОБЩЕЦЕРКОВНЫЕ", Body: `<p>News <script>alert(1)</script><a href="/foto-church.html" onclick="bad()">album</a></p>`, Url: "/article.html", BodyLang: "ru"}
	}
	return rows, nil
}
func (f *newsFixture) ListNewsYears(context.Context) ([]int32, error) {
	return []int32{2026, 2025}, nil
}
func (f *newsFixture) ListGalleryLegacyPaths(context.Context) ([]db.ListGalleryLegacyPathsRow, error) {
	return []db.ListGalleryLegacyPathsRow{{SourcePath: pgtype.Text{String: "foto-church.html", Valid: true}, Code: "our-church"}}, nil
}

func TestNewsHTTP(t *testing.T) {
	trans := translator.NewTranslator(nil)
	trans.DB = galleryStrings{}
	fixture := &newsFixture{}
	h := &NewsHandler{BaseHandler: BaseHandler{Translator: trans, Renderer: render.NewEngine(trans)}, News: &NewsService{Store: fixture}}
	router := chi.NewRouter()
	router.Use(LanguageMiddleware)
	h.Register(router)
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/news", 200}, {"/news/", 200}, {"/news/100", 200}, {"/news/999", 404}, {"/news/nope", 404}, {"/news/0", 404},
		{"/news?year=2026&section=church", 200}, {"/news?year=1999", 200}, {"/news?page=2", 200}, {"/news?page=3", 404},
		{"/news?page=-1", 400}, {"/news?page=1000001", 400}, {"/news?year=oops", 400}, {"/news?year=10000", 400}, {"/news?section=bad", 400},
	} {
		t.Run(test.path, func(t *testing.T) {
			r := httptest.NewRequest("GET", test.path, nil)
			r.Header.Set("Cookie", "lang=en")
			out := httptest.NewRecorder()
			router.ServeHTTP(out, r)
			if out.Code != test.status {
				t.Fatalf("status %d, expected %d: %s", out.Code, test.status, out.Body.String())
			}
			if test.path == "/news?year=2026&section=church" {
				body := out.Body.String()
				if strings.Count(body, `<article `) != 20 || !strings.Contains(body, `/news?page=2&amp;section=church&amp;year=2026`) {
					t.Fatal("pagination/filter not retained")
				}
				if fixture.last.NewsYear != 2026 || fixture.last.Chapter != "ОБЩЕЦЕРКОВНЫЕ" || fixture.last.Locale != "en" {
					t.Fatal("incorrect database filters")
				}
				for _, want := range []string{`href="/gallery/our-church"`, `lang="ru"`, "news.original"} {
					if !strings.Contains(body, want) {
						t.Errorf("missing %s", want)
					}
				}
				if strings.Contains(body, `href="https://derzhavnaya.spb.ru`) || strings.Contains(body, `class="news-link" href="/article.html"`) {
					t.Fatal("Link to unmigrated old article")
				}
				if strings.Contains(body, "<script>") || strings.Contains(body, "onclick=") {
					t.Fatal("unsafe source HTML escaped sanitizer")
				}
			}
		})
	}
	fixture.fail = true
	out := httptest.NewRecorder()
	router.ServeHTTP(out, httptest.NewRequest("GET", "/news", nil))
	if out.Code != 500 {
		t.Fatal("database failure not reported")
	}
}

func TestNewsLinks(t *testing.T) {
	links := map[string]string{"/foto.html": "/gallery"}
	for _, test := range []struct{ raw, want string }{
		{"/foto.html", "/gallery"}, {"http://www.derzhavnaya.spb.ru/foto.html", "/gallery"},
		{"news/2004/story.html", ""},
		{"/libary2.html?parent=5#part", "/lib/section/5"},
		{"https://example.org/a?q=1", "https://example.org/a?q=1"},
		{"javascript:alert(1)", ""}, {"data:text/html,bad", ""}, {"https://user:pass@example.org/", ""}, {"//example.org\\bad", ""}, {"", ""},
	} {
		if got := newsLink(test.raw, links); got != test.want {
			t.Errorf("%q: %q, want %q", test.raw, got, test.want)
		}
	}
}
