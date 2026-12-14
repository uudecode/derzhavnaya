package legacy

import (
	"net/http"
	"net/url"
	"strings"
)

// Redirect preserves bookmarked legacy paths as well as links within content.
// Only the checked registry and explicitly supported old query forms redirect.
// Modern routes and all writes continue to their normal handlers.
func Redirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			next.ServeHTTP(w, r)
			return
		}
		path := r.URL.Path
		known := registry.Paths[path] != "" || path == "/stan.html" || path == "/stan2.html" || (strings.HasPrefix(path, "/talk/answer/") && strings.HasSuffix(path, ".html"))
		if !known {
			next.ServeHTTP(w, r)
			return
		}
		target := Resolve(r.URL)
		if target == "" || target == r.URL.RequestURI() || target == path {
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(path, "/eng/") || strings.HasPrefix(path, "/fr/") {
			lang := "en"
			if strings.HasPrefix(path, "/fr/") {
				lang = "fr"
			}
			http.SetCookie(w, &http.Cookie{Name: "lang", Value: lang, Path: "/", MaxAge: 31536000, Secure: true, SameSite: http.SameSiteLaxMode})
		}
		http.Redirect(w, r, target, http.StatusPermanentRedirect)
	})
}

// PublicTargets seeds sitemap discovery; assets and external destinations are excluded.
func PublicTargets() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, target := range registry.Paths {
		u, err := url.Parse(target)
		if err != nil || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || seen[u.Path] {
			continue
		}
		if u.Path != "/" && !currentRoute.MatchString(u.Path) && !strings.HasPrefix(u.Path, "/archive/") {
			continue
		}
		seen[u.Path] = true
		out = append(out, u.Path)
	}
	return out
}
