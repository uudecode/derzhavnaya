package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type newsArchive struct {
	News []struct {
		ID                       int32
		Data, News, URL, Chapter string
		Translations             map[string]string
	}
}
type newsArchiveStore struct {
	archive newsArchive
	gallery []db.ListGalleryLegacyPathsRow
}

func (s *newsArchiveStore) ListNews(_ context.Context, p db.ListNewsParams) ([]db.ListNewsRow, error) {
	var rows []db.ListNewsRow
	for _, n := range s.archive.News {
		date, _ := time.Parse("2006-01-02", n.Data)
		if (p.NewsID != 0 && p.NewsID != n.ID) || (p.NewsYear != 0 && int(p.NewsYear) != date.Year()) || (p.Chapter != "" && p.Chapter != n.Chapter) {
			continue
		}
		body, lang := n.News, "ru"
		if n.Translations[p.Locale] != "" {
			body, lang = n.Translations[p.Locale], p.Locale
		}
		rows = append(rows, db.ListNewsRow{ID: n.ID, Data: pgtype.Date{Time: date, Valid: true}, Url: n.URL, Chapter: n.Chapter, Body: body, BodyLang: lang})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Data.Time.Equal(rows[j].Data.Time) {
			return rows[i].ID > rows[j].ID
		}
		return rows[i].Data.Time.After(rows[j].Data.Time)
	})
	if int(p.PageOffset) >= len(rows) {
		return nil, nil
	}
	end := min(int(p.PageOffset+p.PageLimit), len(rows))
	return rows[p.PageOffset:end], nil
}
func (s *newsArchiveStore) ListNewsYears(context.Context) ([]int32, error) {
	years := map[int32]bool{}
	for _, n := range s.archive.News {
		date, _ := time.Parse("2006-01-02", n.Data)
		years[int32(date.Year())] = true
	}
	var result []int32
	for year := range years {
		result = append(result, year)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] > result[j] })
	return result, nil
}
func (s *newsArchiveStore) ListGalleryLegacyPaths(context.Context) ([]db.ListGalleryLegacyPathsRow, error) {
	return s.gallery, nil
}

type newsArchiveDictionary map[string]string

func (d newsArchiveDictionary) GetTranslation(_ context.Context, p db.GetTranslationParams) (db.WebTranslation, error) {
	value, ok := d[p.Lang+":"+p.Key]
	if !ok {
		return db.WebTranslation{}, fmt.Errorf("missing translation %s/%s", p.Lang, p.Key)
	}
	return db.WebTranslation{Value: value}, nil
}

func TestNewsArchive(t *testing.T) {
	s := &newsArchiveStore{}
	data, err := os.ReadFile("../../../data/news/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &s.archive); err != nil {
		t.Fatal(err)
	}
	for _, n := range s.archive.News {
		for _, lang := range []string{"en", "fr"} {
			if strings.TrimSpace(n.News) != "" && strings.TrimSpace(n.Translations[lang]) == "" {
				t.Fatalf("news %d has no %s translation", n.ID, lang)
			}
		}
	}
	var gallery struct {
		Categories []struct {
			SourcePath string `json:"source_path"`
			Code       string
		}
	}
	data, err = os.ReadFile("../../../data/gallery/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &gallery); err != nil {
		t.Fatal(err)
	}
	for _, c := range gallery.Categories {
		s.gallery = append(s.gallery, db.ListGalleryLegacyPathsRow{SourcePath: pgtype.Text{String: c.SourcePath, Valid: true}, Code: c.Code})
	}
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		content, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(content), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	base := BaseHandler{Translator: trans, Renderer: render.NewEngine(trans), Cfg: &config.Config{S3: config.S3Config{PublicBaseURL: "https://media.derzhavnaya.spb.ru"}}}
	service := &NewsService{Store: s}
	h := &NewsHandler{BaseHandler: base, News: service}
	index := &IndexHandler{BaseHandler: base, News: service}
	router := chi.NewRouter()
	router.Use(LanguageMiddleware)
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			menu := []models.MenuItem{{Label: "menu.item.home", Url: "/", Icon: "🏠"}, {Label: "menu.item.news", Url: "/news", Icon: "📰"}, {Label: "menu.item.gallery", Url: "/gallery", Icon: "📸"}, {Label: "menu.item.talks", Url: "/talks", Icon: "💬"}}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), types.MenuKey, menu)))
		})
	})
	h.Register(router)
	index.Register(router)
	years, _ := s.ListNewsYears(context.Background())
	paths := map[string]string{"/": "index.html", "/news": "news.html", "/news?page=2": "news-page-2.html", "/news?section=site": "news-site.html"}
	for _, year := range years {
		paths[fmt.Sprintf("/news?year=%d", year)] = fmt.Sprintf("news-%d.html", year)
	}
	for _, n := range s.archive.News {
		paths[fmt.Sprintf("/news/%d", n.ID)] = fmt.Sprintf("news-id-%d.html", n.ID)
	}
	for _, lang := range []string{"ru", "en", "fr"} {
		for path, name := range paths {
			r := httptest.NewRequest("GET", path, nil)
			r.Header.Set("Cookie", "lang="+lang)
			out := httptest.NewRecorder()
			router.ServeHTTP(out, r)
			body := out.Body.String()
			if out.Code != 200 || strings.Contains(body, "ZgotmplZ") || strings.Contains(body, "<script>") {
				t.Fatalf("render failed %s %s status %d", lang, path, out.Code)
			}
			if !strings.Contains(body, `<html lang="`+lang+`">`) {
				t.Fatal("wrong page language")
			}
			if root := os.Getenv("NEWS_PREVIEW_DIR"); root != "" {
				dir := filepath.Join(root, lang)
				if err = os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(dir, name), out.Body.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
