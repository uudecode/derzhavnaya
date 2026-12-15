package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
)

type prayerFixture struct {
	rows              []db.ListPrayerEntriesRow
	translations      map[string]map[string]string
	listErr, entryErr error
	empty             bool
}

func (f *prayerFixture) ListPrayerLists(context.Context) ([]db.WebPrayerList, error) {
	if f.empty {
		return nil, f.listErr
	}
	return []db.WebPrayerList{{Kind: "living"}, {Kind: "departed"}}, f.listErr
}
func (f *prayerFixture) ListPrayerEntries(_ context.Context, locale string) ([]db.ListPrayerEntriesRow, error) {
	rows := append([]db.ListPrayerEntriesRow(nil), f.rows...)
	for i := range rows {
		rows[i].Text, rows[i].TextLang = rows[i].OriginalText, "ru"
		if text := f.translations[rows[i].OriginalText][locale]; text != "" {
			rows[i].Text, rows[i].TextLang = text, locale
		}
	}
	return rows, f.entryErr
}

func prayerTestRouter(t *testing.T) (*chi.Mux, *prayerFixture) {
	t.Helper()
	f := &prayerFixture{}
	var source struct{ Files []struct{ Path, Text string } }
	for path, target := range map[string]any{"../../../data/prayers/source.json": &source, "../../../data/prayers/translations.json": &f.translations} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, target); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range source.Files {
		kind := "living"
		if strings.HasSuffix(file.Path, "o_upokoenii.txt") {
			kind = "departed"
		} else if !strings.HasSuffix(file.Path, "o_zdravii.txt") {
			continue
		}
		for i, line := range strings.Split(file.Text, "\n") {
			text := strings.TrimSpace(line)
			if text == "" {
				continue
			}
			entryType := "name"
			if strings.HasSuffix(text, ":") {
				entryType = "heading"
			}
			f.rows = append(f.rows, db.ListPrayerEntriesRow{ListKind: kind, SourceLine: int32(i + 1), EntryType: entryType, OriginalText: text, Published: true})
		}
	}
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	h := &PrayersHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: f}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			menu := []models.MenuItem{{Label: "menu.item.home", Url: "/", Icon: "🏠"}, {Label: "menu.item.lib", Url: "/lib", Icon: "📖"}, {Label: "menu.item.prayers", Url: "/prayers", Icon: "🙏"}}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), types.MenuKey, menu)))
		})
	})
	h.Register(r)
	return r, f
}

func TestPrayersArchiveAndLanguages(t *testing.T) {
	r, f := prayerTestRouter(t)
	for _, lang := range []string{"ru", "en", "fr"} {
		req := httptest.NewRequest("GET", "/prayers", nil)
		req.Header.Set("Cookie", "lang="+lang)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		body := html.UnescapeString(w.Body.String())
		if w.Code != 200 || strings.Contains(body, "ZgotmplZ") {
			t.Fatalf("%s: %d", lang, w.Code)
		}
		position := 0
		for _, row := range f.rows {
			text := row.OriginalText
			if lang != "ru" {
				text = f.translations[text][lang]
			}
			index := strings.Index(body[position:], text)
			if index < 0 {
				t.Fatalf("Lost or reordered %s: %s", lang, text)
			}
			position += index + len(text)
			if lang != "ru" && row.EntryType == "name" && !strings.Contains(body, `class="prayers-original" lang="ru">`+row.OriginalText) {
				t.Error("Lost original: " + row.OriginalText)
			}
		}
		if strings.Count(body, "болящей Татианы") != 2 {
			t.Error("Duplicate names lost")
		}
		if root := os.Getenv("PRAYERS_PREVIEW_DIR"); root != "" {
			if err := os.MkdirAll(root, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, lang+".html"), w.Body.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestPrayersFallbackEscapingErrorsAndAliases(t *testing.T) {
	r, f := prayerTestRouter(t)
	f.rows = []db.ListPrayerEntriesRow{{ListKind: "living", EntryType: "name", OriginalText: `Имя<script>alert(1)</script>`, Published: true}}
	req := httptest.NewRequest("GET", "/prayers", nil)
	req.Header.Set("Cookie", "lang=fr")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 || strings.Contains(w.Body.String(), "<script>alert") || !strings.Contains(w.Body.String(), `lang="ru">Имя&lt;script&gt;`) {
		t.Fatal("Unsafe output or missing fallback")
	}
	f.empty = true
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if strings.Contains(w.Body.String(), "Имя") || !strings.Contains(w.Body.String(), "La liste n’a pas encore été publiée.") {
		t.Fatal("Unpublished list leaked")
	}
	f.empty = false
	for _, entryFailure := range []bool{false, true} {
		if entryFailure {
			f.entryErr = errors.New("unavailable")
		} else {
			f.listErr = errors.New("unavailable")
		}
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 500 {
			t.Fatal("Database failure not handled")
		}
		f.listErr = nil
	}
	for _, path := range []string{"/pray_for", "/pray_for/", "/pray_for/index.html"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 308 || w.Header().Get("Location") != "/prayers" {
			t.Fatal("Bad legacy redirect")
		}
	}
}

func TestPrayersHiddenGroup(t *testing.T) {
	r, f := prayerTestRouter(t)
	f.rows = []db.ListPrayerEntriesRow{
		{ListKind: "living", EntryType: "name", OriginalText: "Visible before", Published: true},
		{ListKind: "living", EntryType: "heading", OriginalText: "Hidden group", Published: false},
		{ListKind: "living", EntryType: "name", OriginalText: "Private name", Published: true},
		{ListKind: "living", EntryType: "heading", OriginalText: "Visible group", Published: true},
		{ListKind: "living", EntryType: "name", OriginalText: "Visible after", Published: true},
		{ListKind: "living", EntryType: "name", OriginalText: "Hidden individual", Published: false},
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/prayers", nil))
	b := w.Body.String()
	for _, text := range []string{"Hidden group", "Private name", "Hidden individual"} {
		if strings.Contains(b, text) {
			t.Fatal("hidden prayer leaked", text)
		}
	}
	for _, text := range []string{"Visible before", "Visible group", "Visible after"} {
		if !strings.Contains(b, text) {
			t.Fatal("visible prayer missing", text)
		}
	}
}
