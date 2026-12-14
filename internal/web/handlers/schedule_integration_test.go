package handlers

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/schedule"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestScheduleFormPostgres(t *testing.T) {
	dsn := os.Getenv("SCHEDULE_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated schedule_test database required")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "schedule_test" {
		t.Fatal("requires schedule_test")
	}
	ctx := context.Background()
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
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
	store := schedule.NewStore(pool)
	h := NewScheduleHandler(db.New(pool), nil, render.NewEngine(tr), tr, store)
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), types.UserKey, models.User{ID: "00000000-0000-0000-0000-000000000001", Role: "admin"}))
			next.ServeHTTP(w, r)
		})
	})
	h.Register(r)
	server := httptest.NewTLSServer(auth.CSRF(r))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := server.Client()
	client.Jar = jar
	get := func(path string) string {
		t.Helper()
		resp, e := client.Get(server.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s: %d", path, resp.StatusCode)
		}
		return string(b)
	}
	tokenRE := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`)
	page := get("/admin/schedule/new")
	token := tokenRE.FindStringSubmatch(page)
	if len(token) != 2 {
		t.Fatal("no CSRF token")
	}
	form := url.Values{"csrf_token": {html.UnescapeString(token[1])}, "id": {"0"}, "revision": {"0"}, "date": {"2090-06-12"}, "title": {"Тест расписания"}, "notes": {"Исповедь после службы"}, "service_time": {"17:00"}, "service_name": {"Всенощное бдение"}, "published": {"on"}}
	post := func(path string) string {
		t.Helper()
		req, e := http.NewRequest("POST", server.URL+path, strings.NewReader(form.Encode()))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", server.URL)
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("POST %s: %d %s", path, resp.StatusCode, b)
		}
		return string(b)
	}
	page = post("/admin/schedule/save")
	if !strings.Contains(page, "Сохранено.") {
		t.Fatal("form save failed", page)
	}
	var id int64
	if e = pool.QueryRow(ctx, `SELECT id FROM web.schedule_document WHERE day='2090-06-12'`).Scan(&id); e != nil {
		t.Fatal(e)
	}
	defer pool.Exec(ctx, `DELETE FROM web.schedule_document WHERE id=$1`, id)
	public := get("/schedule?month=2090-06")
	if !strings.Contains(public, "Всенощное бдение") || !strings.Contains(public, "17:00") {
		t.Fatal("published form not visible")
	}
	edit := get("/admin/schedule/" + strconv.FormatInt(id, 10))
	token = tokenRE.FindStringSubmatch(edit)
	form.Set("csrf_token", html.UnescapeString(token[1]))
	form.Set("id", strconv.FormatInt(id, 10))
	form.Set("revision", "1")
	form.Set("title", "Изменено")
	form.Del("published")
	post("/admin/schedule/save")
	if strings.Contains(get("/schedule?month=2090-06"), "Изменено") {
		t.Fatal("unpublished entry visible")
	}
	page = post("/admin/schedule/save")
	if !strings.Contains(page, "Запись уже изменена") || !strings.Contains(page, `value="Изменено"`) {
		t.Fatal("stale edit/data retention failed")
	}
}
