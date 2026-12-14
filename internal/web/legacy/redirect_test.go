package legacy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestLegacyRedirect(t *testing.T) {
	h := Redirect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct{ method, path, target string }{
		{"GET", "/talk.html?answer=123", "/talks/123"},
		{"HEAD", "/talk/answer/123.html", "/talks/123"},
		{"GET", "/stan2.html?parent=10", "/music/section/10"},
		{"GET", "/libary.html?parent=13", "/lib/section/13"},
		{"GET", "/eng/index.html", "/"},
		{"GET", "/fr/timetable.html", "/schedule"},
		{"GET", "/talk.html?answer=//evil.test", "/talks"},
		{"POST", "/talk.html", ""}, {"GET", "/news/1", ""},
		{"GET", "/no-such-old-page.html", ""},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if tc.target == "" {
				if w.Code != 204 {
					t.Fatal(w.Code)
				}
				return
			}
			if w.Code != 308 || w.Header().Get("Location") != tc.target {
				t.Fatal(w.Code, w.Header())
			}
			if tc.path == "/eng/index.html" || tc.path == "/fr/timetable.html" {
				cookies := w.Result().Cookies()
				if len(cookies) != 1 || cookies[0].Name != "lang" || !cookies[0].Secure {
					t.Fatal(cookies)
				}
			}
		})
	}
	// Every local registry destination must settle on a modern route in one hop.
	for old, target := range registry.Paths {
		u, err := url.Parse(target)
		if err != nil {
			t.Fatal(old, err)
		}
		if u.Host != "" || u.Scheme != "" {
			continue
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
		if w.Code != 204 {
			t.Fatalf("redirect chain or loop: %s -> %s -> %s", old, target, w.Header().Get("Location"))
		}
	}
}
