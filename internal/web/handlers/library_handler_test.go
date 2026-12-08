package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type libraryArchive struct {
	Sections []struct {
		ID         int32
		Title, URL string
		SortOrder  int `json:"sort_order"`
	}
	Subsections []struct {
		ID                    int32
		SectionID             int32 `json:"section_id"`
		Title, Header, Footer string
		SortOrder             int `json:"sort_order"`
	}
	Entries []struct {
		ID                       int32
		SubsectionID             int32 `json:"subsection_id"`
		Title, Kind, URL, Format string
		Size                     int64
		SearchText               string `json:"search_text"`
		DocumentCode             string `json:"document_code"`
	}
	Documents []struct {
		Code, Title, Body string
		SourcePath        string `json:"source_path"`
	}
}

func (a *libraryArchive) ListLibrarySections(context.Context, string) ([]db.ListLibrarySectionsRow, error) {
	var rows []db.ListLibrarySectionsRow
	for _, s := range a.Sections {
		var count int32
		for _, c := range a.Subsections {
			if c.SectionID == s.ID {
				for _, e := range a.Entries {
					if e.SubsectionID == c.ID {
						count++
					}
				}
			}
		}
		rows = append(rows, db.ListLibrarySectionsRow{ID: s.ID, Title: s.Title, TitleLang: "ru", Url: s.URL, ItemCount: count})
	}
	return rows, nil
}
func (a *libraryArchive) ListLibrarySubsections(_ context.Context, p db.ListLibrarySubsectionsParams) ([]db.ListLibrarySubsectionsRow, error) {
	var rows []db.ListLibrarySubsectionsRow
	for _, s := range a.Subsections {
		if s.SectionID == p.SectionID {
			var count int32
			for _, e := range a.Entries {
				if e.SubsectionID == s.ID {
					count++
				}
			}
			rows = append(rows, db.ListLibrarySubsectionsRow{ID: s.ID, SectionID: p.SectionID, Title: s.Title, TitleLang: "ru", Header: s.Header, Footer: s.Footer, ItemCount: count})
		}
	}
	return rows, nil
}
func (a *libraryArchive) GetLibraryDocument(_ context.Context, p db.GetLibraryDocumentParams) (db.GetLibraryDocumentRow, error) {
	for _, d := range a.Documents {
		if d.Code == p.Code {
			return db.GetLibraryDocumentRow{Code: p.Code, ContentLang: "ru", Title: d.Title, Body: d.Body, SourcePath: d.SourcePath}, nil
		}
	}
	return db.GetLibraryDocumentRow{}, pgx.ErrNoRows
}
func (a *libraryArchive) GetLibraryDocumentTrail(_ context.Context, p db.GetLibraryDocumentTrailParams) ([]db.GetLibraryDocumentTrailRow, error) {
	for _, e := range a.Entries {
		if e.DocumentCode == p.Code.String {
			for _, c := range a.Subsections {
				if c.ID == e.SubsectionID {
					for _, s := range a.Sections {
						if s.ID == c.SectionID {
							return []db.GetLibraryDocumentTrailRow{{SectionID: s.ID, SectionLang: "ru", SubsectionLang: "ru", SectionTitle: s.Title, SubsectionID: c.ID, SubsectionTitle: c.Title}}, nil
						}
					}
				}
			}
		}
	}
	return nil, nil
}
func (a *libraryArchive) ListLibraryEntries(_ context.Context, p db.ListLibraryEntriesParams) ([]db.ListLibraryEntriesRow, error) {
	var rows []db.ListLibraryEntriesRow
	for _, e := range a.Entries {
		for _, c := range a.Subsections {
			if c.ID != e.SubsectionID || (p.SectionID != 0 && p.SectionID != c.SectionID) || (p.SubsectionID != 0 && p.SubsectionID != c.ID) {
				continue
			}
			if p.Search != "" && !strings.Contains(strings.ToLower(e.Title+" "+e.SearchText), strings.ToLower(p.Search)) {
				continue
			}
			rows = append(rows, db.ListLibraryEntriesRow{ID: e.ID, ContentLang: "ru", SubsectionLang: "ru", Title: e.Title, Kind: e.Kind, Url: e.URL, Format: e.Format, Size: e.Size, SubsectionID: c.ID, SubsectionTitle: c.Title, SectionID: c.SectionID})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return strings.ToLower(rows[i].Title) < strings.ToLower(rows[j].Title) })
	if int(p.PageOffset) >= len(rows) {
		return nil, nil
	}
	return rows[p.PageOffset:min(int(p.PageOffset+p.PageLimit), len(rows))], nil
}

func libraryTestRouter(t *testing.T) (*chi.Mux, *libraryArchive) {
	t.Helper()
	raw, err := os.ReadFile("../../../data/library/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	a := &libraryArchive{}
	if err = json.Unmarshal(raw, a); err != nil {
		t.Fatal(err)
	}
	sort.Slice(a.Sections, func(i, j int) bool {
		if a.Sections[i].SortOrder != a.Sections[j].SortOrder {
			return a.Sections[i].SortOrder > a.Sections[j].SortOrder
		}
		return strings.ToLower(a.Sections[i].Title) < strings.ToLower(a.Sections[j].Title)
	})
	sort.Slice(a.Subsections, func(i, j int) bool {
		if a.Subsections[i].SortOrder != a.Subsections[j].SortOrder {
			return a.Subsections[i].SortOrder > a.Subsections[j].SortOrder
		}
		return strings.ToLower(a.Subsections[i].Title) < strings.ToLower(a.Subsections[j].Title)
	})
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, f := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + f.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	h := &LibraryHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: a}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			menu := []models.MenuItem{{Label: "menu.item.home", Url: "/", Icon: "🏠"}, {Label: "menu.item.news", Url: "/news", Icon: "📰"}, {Label: "menu.item.lib", Url: "/lib", Icon: "📖"}, {Label: "menu.item.gallery", Url: "/gallery", Icon: "📸"}}
			menu = append(menu, models.MenuItem{Label: "menu.item.thoughts", Url: "/thoughts", Icon: "📜"})
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), types.MenuKey, menu)))
		})
	})
	h.Register(r)
	return r, a
}

func TestLibraryArchive(t *testing.T) {
	r, a := libraryTestRouter(t)
	paths := []string{"/lib", "/lib?q=" + url.QueryEscape("литургия")}
	thoughtPaths := map[string]bool{librarySectionURL(13): true}
	for _, s := range a.Sections {
		paths = append(paths, librarySectionURL(s.ID))
	}
	for _, s := range a.Subsections {
		paths = append(paths, librarySubsectionURL(s.SectionID, s.ID))
		if s.SectionID == 13 {
			thoughtPaths[librarySubsectionURL(s.SectionID, s.ID)] = true
			for _, entry := range a.Entries {
				if entry.SubsectionID == s.ID && entry.DocumentCode != "" {
					thoughtPaths["/lib/read/"+entry.DocumentCode] = true
				}
			}
		}
	}
	for _, d := range a.Documents {
		paths = append(paths, "/lib/read/"+d.Code)
	}
	for _, lang := range []string{"ru", "en", "fr"} {
		for _, path := range paths {
			req := httptest.NewRequest("GET", path, nil)
			req.Header.Set("Cookie", "lang="+lang)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != 200 || strings.Contains(w.Body.String(), "ZgotmplZ") || strings.Contains(w.Body.String(), "<script>") {
				t.Fatalf("failed %s %s: %d", lang, path, w.Code)
			}
			active := regexp.MustCompile(`<a href="([^"]+)"\s+aria-current="page"`).FindAllStringSubmatch(w.Body.String(), -1)
			wantMenu := "/lib"
			if thoughtPaths[path] {
				wantMenu = "/thoughts"
			}
			if len(active) != 1 || active[0][1] != wantMenu {
				t.Fatalf("%s %s: active menu %v, want %s", lang, path, active, wantMenu)
			}
			if root := os.Getenv("LIBRARY_PREVIEW_DIR"); root != "" {
				dir := filepath.Join(root, lang)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, url.QueryEscape(path)+".html"), w.Body.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for _, tc := range []struct {
		path   string
		status int
	}{{"/lib/section/999999", 404}, {"/lib/section/5?sub=7", 404}, {"/lib?sub=7", 400}, {"/lib?page=-1", 400}, {"/lib/section/5?page=1000000", 404}, {"/lib/read/missing", 404}, {"/lib?q=" + strings.Repeat("a", 201), 400}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s: %d", tc.path, w.Code)
		}
	}
}

func TestLibraryArticleSafetyAndFootnotes(t *testing.T) {
	body, toc := libraryArticle(`<h2 id="chapter-1">First</h2><h3>Second</h3><p><a href="#footnote">1</a><a id="footnote"></a><sup>note</sup></p><script>bad()</script><img src="https://evil.example/x" onerror="bad()"><table><tr><td colspan="2">Table</td></tr></table>`)
	if len(toc) != 2 || toc[1].URL != "#chapter-2" {
		t.Fatalf("bad contents: %+v", toc)
	}
	for _, want := range []string{`href="#footnote"`, `id="footnote"`, `<sup>note</sup>`, `colspan="2"`} {
		if !strings.Contains(string(body), want) {
			t.Error("lost " + want)
		}
	}
	for _, bad := range []string{"evil.example", "onerror", "<script", "bad()"} {
		if strings.Contains(string(body), bad) {
			t.Error("unsafe " + bad)
		}
	}
}

func TestThoughtsAliases(t *testing.T) {
	r, _ := libraryTestRouter(t)
	for _, path := range []string{"/thoughts", "/thought", "/thought/", "/mysli.html"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != "/lib/section/13" {
			t.Fatalf("thoughts alias %s: %d", path, w.Code)
		}
	}
}

type localizedLibrary struct {
	*libraryArchive
	seen []string
}

func (a *localizedLibrary) GetLibraryDocument(ctx context.Context, p db.GetLibraryDocumentParams) (db.GetLibraryDocumentRow, error) {
	a.seen = append(a.seen, p.Locale)
	if p.Locale == "ru" || p.Code != "text-7e7aec7c08a13cde" {
		return a.libraryArchive.GetLibraryDocument(ctx, p)
	}
	return db.GetLibraryDocumentRow{Code: p.Code, Title: "Translated title", Body: `<h2 id="topic-1">Prayer</h2><p>Translated quotation</p><h2 id="topic-2">Love</h2><script>bad()</script>`, ContentLang: p.Locale, SourcePath: "thought/index.html", TranslationNote: "Translated from the parish archive."}, nil
}

func (a *localizedLibrary) GetLibraryDocumentTrail(ctx context.Context, p db.GetLibraryDocumentTrailParams) ([]db.GetLibraryDocumentTrailRow, error) {
	a.seen = append(a.seen, p.Locale)
	if p.Locale == "ru" {
		return a.libraryArchive.GetLibraryDocumentTrail(ctx, p)
	}
	return []db.GetLibraryDocumentTrailRow{{SectionID: 13, SubsectionID: -13, SectionTitle: "Wisdom", SubsectionTitle: "Topics", SectionLang: p.Locale, SubsectionLang: p.Locale}}, nil
}

func TestLibraryTranslatedReaderAndRussianFallback(t *testing.T) {
	_, archive := libraryTestRouter(t)
	store := &localizedLibrary{libraryArchive: archive}
	trans := translator.NewTranslator(nil)
	trans.DB = galleryStrings{}
	h := &LibraryHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: store}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	h.Register(r)
	for _, lang := range []string{"en", "fr", "ru"} {
		for _, code := range []string{"text-7e7aec7c08a13cde", "text-eb0bb86a4f0b2b51"} {
			store.seen = nil
			req := httptest.NewRequest("GET", "/lib/read/"+code, nil)
			req.Header.Set("Cookie", "lang="+lang)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			body := w.Body.String()
			contentLang := "ru"
			if lang != "ru" && code == "text-7e7aec7c08a13cde" {
				contentLang = lang
				for _, want := range []string{"Translated quotation", "Translated from the parish archive.", `href="#topic-1" lang="` + lang + `"`, `lang="` + lang + `">Wisdom`} {
					if !strings.Contains(body, want) {
						t.Error("Missing " + want)
					}
				}
			} else if !strings.Contains(body, "Церковь") && code == "text-eb0bb86a4f0b2b51" {
				t.Error("Lost Russian fallback")
			}
			if w.Code != 200 || !strings.Contains(body, `<article class="library-body" lang="`+contentLang+`">`) || strings.Contains(body, "bad()") || strings.Contains(body, "ZgotmplZ") {
				t.Fatalf("Invalid translated reader: %s/%s status %d", lang, code, w.Code)
			}
			if strings.Join(store.seen, ",") != lang+","+lang {
				t.Fatalf("Locale not passed to queries: %v", store.seen)
			}
		}
	}
}

type publishedFixture struct{}

func (publishedFixture) GetPublishedQuestion(_ context.Context, p db.GetPublishedQuestionParams) (db.GetPublishedQuestionRow, error) {
	if p.ID != 108 {
		return db.GetPublishedQuestionRow{}, pgx.ErrNoRows
	}
	return db.GetPublishedQuestionRow{ID: p.ID, Question: "Question", Answer: `Answer<script>bad()</script>`}, nil
}
func TestPublishedQuestionPermalink(t *testing.T) {
	trans := translator.NewTranslator(nil)
	trans.DB = galleryStrings{}
	h := &QuestionsHandler{BaseHandler: BaseHandler{Translator: trans, Renderer: render.NewEngine(trans)}, Published: publishedFixture{}}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	h.Register(r)
	for _, id := range []string{"108", "109", "0", "invalid"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/talks/"+id, nil))
		expected := 404
		if id == "108" {
			expected = 200
		}
		if w.Code != expected || strings.Contains(w.Body.String(), "bad()") {
			t.Fatal(fmt.Sprintf("question %s: %d", id, w.Code))
		}
	}
}
