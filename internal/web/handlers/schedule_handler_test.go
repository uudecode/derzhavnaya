package handlers

import (
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/schedule"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/justinas/nosurf"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type scheduleFixture struct {
	scheduleStore
	docs []schedule.Document
}

func (f scheduleFixture) List(context.Context, string, string, bool) ([]schedule.Document, error) {
	return f.docs, nil
}
func (f scheduleFixture) Get(context.Context, int64) (schedule.Document, error) {
	return f.docs[0], nil
}

func TestScheduleRendering(t *testing.T) {
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, f := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + f.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	tr := translator.NewTranslator(nil)
	tr.DB = dictionary
	d := schedule.Document{ID: 2, Revision: 1, Kind: "day", Date: "2026-12-20", Title: "Воскресенье <script>alert(1)</script>", Notes: "Исповедь после вечерней службы.", Published: true, Services: []schedule.Service{{Time: "17:00", Name: "Всенощное бдение"}}}
	d.Translations = []schedule.Translation{{Locale: "en", Status: "ready", Text: schedule.Text{Title: "Sunday", Notes: "Confession after the evening service.", Services: []string{"All-Night Vigil"}}}, {Locale: "fr", Status: "ready", Text: schedule.Text{Title: "Dimanche", Notes: "Confession après l’office du soir.", Services: []string{"Vigiles"}}}}
	f := scheduleFixture{docs: []schedule.Document{d}}
	h := ScheduleHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(tr), Translator: tr}, Store: f}
	for _, lang := range []string{"ru", "en", "fr"} {
		for _, path := range []string{"/schedule", "/admin/schedule", "/admin/schedule/2"} {
			r := chi.NewRouter()
			r.Use(LanguageMiddleware)
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					ctx := context.WithValue(r.Context(), types.UserKey, models.User{ID: "test", Role: "admin"})
					ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.home", Url: "/"}, {Label: "menu.item.schedule", Url: "/schedule"}, {Label: "menu.item.admin_schedule", Url: "/admin/schedule"}})
					next.ServeHTTP(w, r.WithContext(ctx))
				})
			})
			h.Register(r)
			req := httptest.NewRequest("GET", path+"?month=2026-12", nil)
			req.AddCookie(&http.Cookie{Name: "lang", Value: lang})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != 200 || strings.Contains(body, "<script>alert(1)</script>") || strings.Contains(body, "ZgotmplZ") {
				t.Fatalf("render %s %s: %d", lang, path, w.Code)
			}
			if path == "/schedule" && (!strings.Contains(body, `lang="`+lang+`"`) || !strings.Contains(body, "17:00")) {
				t.Fatal("language/time lost")
			}
			if strings.Contains(body, ">schedule.") {
				t.Fatal("untranslated interface")
			}
			if preview := os.Getenv("SCHEDULE_PREVIEW_DIR"); preview != "" {
				os.MkdirAll(preview, 0755)
				name := lang + strings.ReplaceAll(path, "/", "_") + ".html"
				if e := os.WriteFile(filepath.Join(preview, name), w.Body.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}

func TestScheduleAdminAuthorization(t *testing.T) {
	for _, tc := range []struct {
		role, method, path string
		want               int
	}{{"", "GET", "/admin/schedule", 303}, {"", "POST", "/admin/schedule/save", 401}, {"guest", "GET", "/admin/schedule/new", 403}, {"editor", "POST", "/admin/schedule/1/delete", 403}, {"guest", "POST", "/admin/schedule/copy-week", 403}, {"admin", "GET", "/admin/schedule", 204}} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.role != "" {
			r = r.WithContext(context.WithValue(r.Context(), types.UserKey, models.User{ID: "user", Role: tc.role}))
		}
		w := httptest.NewRecorder()
		requireScheduleAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%+v got %d", tc, w.Code)
		}
	}
}
func TestScheduleRoutesRequireAuthAndCSRF(t *testing.T) {
	h := &ScheduleHandler{}
	r := chi.NewRouter()
	h.Register(r)
	for _, path := range []string{"/admin/schedule", "/admin/schedule/", "/admin/schedule/new", "/admin/schedule/1"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 303 {
			t.Errorf("%s %d", path, w.Code)
		}
	}
	for _, path := range []string{"/admin/schedule/save", "/admin/schedule/1/delete", "/admin/schedule/1/retry", "/admin/schedule/copy-week"} {
		req := httptest.NewRequest("POST", path, nil)
		req = req.WithContext(context.WithValue(req.Context(), types.UserKey, models.User{ID: "user", Role: "admin"}))
		w := httptest.NewRecorder()
		nosurf.New(r).ServeHTTP(w, req)
		if w.Code != 400 {
			t.Errorf("CSRF bypass %s %d", path, w.Code)
		}
	}
}
