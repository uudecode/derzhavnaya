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
		if strings.HasPrefix(r.URL.Path, "/admin/news") {
			r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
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
