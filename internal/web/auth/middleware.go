package auth

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/models"
	"Derzhavnaya/internal/web/types"
	"context"
	"github.com/justinas/nosurf"
	"net/http"
	"strings"
)

// Share the form token across public pages, nested editors and /logout.
func CSRF(next http.Handler) http.Handler {
	h := nosurf.New(next)
	h.SetBaseCookie(http.Cookie{Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: nosurf.MaxAge})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/admin/users") || strings.HasPrefix(r.URL.Path, "/admin/prayers") || r.URL.Path == "/account/password" || r.URL.Path == "/login" {
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		}
		if strings.HasPrefix(r.URL.Path, "/admin/news") || strings.HasPrefix(r.URL.Path, "/admin/gallery") {
			r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		}
		if strings.HasPrefix(r.URL.Path, "/admin/music") || strings.HasPrefix(r.URL.Path, "/admin/library") || strings.HasPrefix(r.URL.Path, "/admin/pages") {
			r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
		}
		if strings.HasPrefix(r.URL.Path, "/admin/talks") {
			r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		} else if r.URL.Path == "/talks/ask" {
			r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
		}
		h.ServeHTTP(w, r)
	})
}

func LoadUser(queries *db.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_id")
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			dbUser, err := queries.GetUserBySessionID(r.Context(), cookie.Value)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			user := models.NewUserFromDB(dbUser)
			ctx := context.WithValue(r.Context(), types.UserKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Initial passwords are only usable to sign in and choose a personal password.
func RequirePasswordChange(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, _ := r.Context().Value(types.UserKey).(models.User)
		path := r.URL.Path
		if u.MustChangePassword && path != "/account/password" && path != "/logout" && !strings.HasPrefix(path, "/static/") && !strings.HasPrefix(path, "/set-lang/") && path != "/favicon.ico" {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				http.Redirect(w, r, "/account/password", http.StatusSeeOther)
			} else {
				http.Error(w, "Change your initial password first", http.StatusForbidden)
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}
