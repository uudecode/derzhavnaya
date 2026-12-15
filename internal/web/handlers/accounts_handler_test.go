package handlers

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/accounts"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/types"
	"Derzhavnaya/schema"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx/fxtest"
)

type accountsFixture struct {
	accountStore
	user             accounts.User
	creates, changes int
}

func (f *accountsFixture) List(context.Context, string, int) ([]accounts.User, error) {
	return []accounts.User{f.user}, nil
}
func (f *accountsFixture) Get(context.Context, string) (accounts.User, error) { return f.user, nil }
func (f *accountsFixture) Create(_ context.Context, actor, session string, u accounts.User, password string) (string, error) {
	f.creates++
	if e := u.Validate(); e != nil {
		return "", e
	}
	if !accounts.ValidPassword(password) {
		return "", accounts.ErrPassword
	}
	return f.user.ID, nil
}
func (f *accountsFixture) ChangePassword(_ context.Context, actor, session, current, next string) error {
	f.changes++
	if current == "correct-test-password" {
		return nil
	}
	return accounts.ErrCurrentPassword
}
func accountTestRouter(t *testing.T, f *accountsFixture, role string, forced bool) http.Handler {
	t.Helper()
	dictionary := newsArchiveDictionary{}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	files, _ := schema.MigrationsFS.ReadDir("migrations")
	for _, file := range files {
		b, _ := schema.MigrationsFS.ReadFile("migrations/" + file.Name())
		for _, m := range tuple.FindAllStringSubmatch(strings.Split(string(b), "-- +goose Down")[0], -1) {
			dictionary[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	tr := translator.NewTranslator(nil)
	tr.DB = dictionary
	h := &AccountsHandler{BaseHandler: BaseHandler{Translator: tr, Renderer: render.NewEngine(tr)}, Store: f, Limiter: auth.NewRateLimiter(fxtest.NewLifecycle(t))}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if role != "" {
				ctx = context.WithValue(ctx, types.UserKey, models.User{ID: f.user.ID, Email: f.user.Email, Role: role, MustChangePassword: forced})
			}
			ctx = context.WithValue(ctx, types.MenuKey, []models.MenuItem{{Label: "menu.item.admin_users", Url: "/admin/users"}})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Use(auth.RequirePasswordChange)
	r.Use(LanguageMiddleware)
	r.Use(auth.CSRF)
	h.Register(r)
	return r
}
func TestAccountsAccessAndForms(t *testing.T) {
	f := &accountsFixture{user: accounts.User{ID: "00000000-0000-0000-0000-000000000001", Email: "admin@example.org", Name: "<script>evil()</script>", Role: "admin", Active: true, Revision: 1}}
	for _, tc := range []struct {
		role, method, path string
		forced             bool
		want               int
	}{
		{"", "GET", "/admin/users", false, 303}, {"", "GET", "/account/password", false, 303},
		{"guest", "GET", "/admin/users", false, 403}, {"guest", "GET", "/admin/users/new", false, 403},
		{"guest", "GET", "/account/password", false, 200}, {"admin", "GET", "/admin/users", true, 303},
		{"admin", "POST", "/admin/users/create", true, 403}, {"admin", "GET", "/account/password", true, 200},
		{"admin", "POST", "/admin/users/create", false, 400}, {"admin", "POST", "/admin/users/save", false, 400}, {"guest", "POST", "/account/password", false, 400},
	} {
		w := httptest.NewRecorder()
		accountTestRouter(t, f, tc.role, tc.forced).ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.want {
			t.Fatalf("%+v got %d", tc, w.Code)
		}
	}
	if f.creates != 0 || f.changes != 0 {
		t.Fatal("blocked request reached store")
	}
	for _, lang := range []string{"ru", "en", "fr"} {
		router := accountTestRouter(t, f, "admin", false)
		for _, path := range []string{"/admin/users", "/admin/users/new", "/admin/users/" + f.user.ID, "/account/password"} {
			req := httptest.NewRequest("GET", path, nil)
			req.AddCookie(&http.Cookie{Name: "lang", Value: lang})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != 200 || strings.Contains(body, "<script>evil()</script>") || strings.Contains(body, "ZgotmplZ") || strings.Contains(body, ">account.") {
				t.Fatalf("bad rendering %s %s: %d", lang, path, w.Code)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("account page cached")
			}
			if preview := os.Getenv("ACCOUNTS_PREVIEW_DIR"); preview != "" {
				if e := os.MkdirAll(preview, 0755); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(filepath.Join(preview, lang+strings.ReplaceAll(path, "/", "_")+".html"), w.Body.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}
func TestAccountFormSecretsAndLimits(t *testing.T) {
	f := &accountsFixture{user: accounts.User{ID: "00000000-0000-0000-0000-000000000001", Email: "admin@example.org", Role: "admin", Active: true}}
	ts := httptest.NewTLSServer(accountTestRouter(t, f, "admin", false))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	token := func(path string) string {
		t.Helper()
		resp, e := client.Get(ts.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindSubmatch(b)
		if len(m) < 2 {
			t.Fatal("missing CSRF token")
		}
		return html.UnescapeString(string(m[1]))
	}
	post := func(path string, form url.Values) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(form.Encode()))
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
	csrf := token("/admin/users/new")
	password := "super secret initial pass"
	code, body := post("/admin/users/create", url.Values{"csrf_token": {csrf}, "email": {"bad"}, "role": {"admin"}, "password": {password}, "confirm": {password}})
	if code != 400 || strings.Contains(body, password) {
		t.Fatal("invalid create reflected password", code)
	}
	code, _ = post("/admin/users/create", url.Values{"csrf_token": {csrf}, "email": {"new@example.org"}, "role": {"admin"}, "password": {password}, "confirm": {password}})
	if code != 303 {
		t.Fatal("valid create failed", code)
	}
	csrf = token("/account/password")
	for i := 0; i < 6; i++ {
		code, body = post("/account/password", url.Values{"csrf_token": {csrf}, "current": {"wrong-secret-value"}, "password": {password}, "confirm": {password}})
		want := 400
		if i == 5 {
			want = 429
		}
		if code != want || strings.Contains(body, password) || strings.Contains(body, "wrong-secret-value") {
			t.Fatal("password attempts not protected", code, i)
		}
	}
	if f.changes != 5 {
		t.Fatal("password attempt limit bypassed")
	}
	before := f.creates
	code, _ = post("/admin/users/create", url.Values{"csrf_token": {csrf}, "name": {strings.Repeat("x", 70<<10)}})
	if code < 400 || f.creates != before {
		t.Fatal("oversized form accepted", code)
	}
}

func TestPasswordSuccessAndGuestCannotCreate(t *testing.T) {
	f := &accountsFixture{user: accounts.User{ID: "00000000-0000-0000-0000-000000000001", Email: "guest@example.org", Role: "guest", Active: true}}
	ts := httptest.NewTLSServer(accountTestRouter(t, f, "guest", false))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, e := client.Get(ts.URL + "/account/password")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindSubmatch(b)
	if len(m) != 2 {
		t.Fatal("missing token")
	}
	form := url.Values{"csrf_token": {html.UnescapeString(string(m[1]))}, "current": {"correct-test-password"}, "password": {"personal new password"}, "confirm": {"personal new password"}}
	for _, path := range []string{"/admin/users/create", "/admin/users/save", "/account/password"} {
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(form.Encode()))
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if path != "/account/password" {
			if resp.StatusCode != 403 || f.creates != 0 {
				t.Fatal("guest accessed user management", resp.StatusCode)
			}
			continue
		}
		if resp.StatusCode != 303 || resp.Header.Get("Location") != "/login?password=changed" || f.changes != 1 {
			t.Fatal("password success flow failed")
		}
		cleared := false
		for _, c := range resp.Cookies() {
			if c.Name == "session_id" && c.MaxAge < 0 && c.HttpOnly && c.Secure {
				cleared = true
			}
		}
		if !cleared {
			t.Fatal("session cookie not cleared")
		}
	}
}
