package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestLanguageSwitch(t *testing.T) {
	for _, tc := range []struct {
		name, lang, referer, location string
		status                        int
	}{
		{"same site with pagination", "fr", "https://church.test/talks?cursor_id=12", "/talks?cursor_id=12", 303},
		{"relative", "en", "/gallery/our-church", "/gallery/our-church", 303},
		{"no referer", "ru", "", "/", 303},
		{"external", "en", "https://other.test/path", "/", 303},
		{"protocol relative", "en", "//other.test/path", "/", 303},
		{"double slash path", "en", "https://church.test//other.test/path", "/", 303},
		{"switch loop", "en", "https://church.test/set-lang/fr", "/", 303},
		{"unsupported", "de", "/talks", "", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := chi.NewRouter()
			NewLanguageHandler().Register(router)
			req := httptest.NewRequest("GET", "https://church.test/set-lang/"+tc.lang, nil)
			req.Header.Set("Referer", tc.referer)
			out := httptest.NewRecorder()
			router.ServeHTTP(out, req)
			if out.Code != tc.status || out.Header().Get("Location") != tc.location {
				t.Fatalf("status=%d location=%q", out.Code, out.Header().Get("Location"))
			}
			cookies := out.Result().Cookies()
			if tc.status == 400 {
				if len(cookies) != 0 {
					t.Fatal("unsupported language persisted")
				}
			} else if len(cookies) != 1 || cookies[0].Value != tc.lang || cookies[0].Path != "/" || !cookies[0].HttpOnly {
				t.Fatalf("unexpected cookie: %+v", cookies)
			}
		})
	}
}

func TestLanguageMiddleware(t *testing.T) {
	for _, lang := range []string{"", "ru", "en", "fr", "de"} {
		req := httptest.NewRequest("GET", "/", nil)
		if lang != "" {
			req.AddCookie(&http.Cookie{Name: "lang", Value: lang})
		}
		expected := lang
		if lang == "" || lang == "de" {
			expected = "ru"
		}
		handler := LanguageMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := GetLangFromCtx(r).String(); got != expected {
				t.Errorf("cookie %q: got %q", lang, got)
			}
		}))
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
}
