package handlers

import (
	"Derzhavnaya/internal/web/types"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
)

type LanguageHandler struct{}

func NewLanguageHandler() *LanguageHandler {
	return &LanguageHandler{}
}

func (h *LanguageHandler) Register(r chi.Router) {
	r.Get("/set-lang/{lang}", SetLanguage)
}

func SetLanguage(w http.ResponseWriter, r *http.Request) {
	lang := chi.URLParam(r, "lang")
	if !types.Locale(lang).Valid() {
		http.Error(w, "Unsupported language", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "lang",
		Value:    lang,
		Path:     "/",
		MaxAge:   31536000, // 1 год
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	back := "/"
	if ref, err := url.Parse(r.Referer()); err == nil &&
		(ref.Host == "" || strings.EqualFold(ref.Host, r.Host)) &&
		(ref.Scheme == "" || ref.Scheme == "http" || ref.Scheme == "https") &&
		strings.HasPrefix(ref.Path, "/") && !strings.HasPrefix(ref.Path, "//") &&
		!strings.Contains(ref.Path, "\\") && !strings.HasPrefix(ref.Path, "/set-lang/") {
		back = ref.RequestURI()
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}
