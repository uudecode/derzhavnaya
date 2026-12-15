package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"Derzhavnaya/internal/accounts"
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/auth"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

type accountStore interface {
	List(context.Context, string, int) ([]accounts.User, error)
	Get(context.Context, string) (accounts.User, error)
	Create(context.Context, string, string, accounts.User, string) (string, error)
	Update(context.Context, string, string, accounts.User) error
	ChangePassword(context.Context, string, string, string, string) error
}
type AccountsHandler struct {
	BaseHandler
	Store   accountStore
	Limiter *auth.RateLimiter
}

func NewAccountsHandler(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *accounts.Store, l *auth.RateLimiter) *AccountsHandler {
	return &AccountsHandler{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Limiter: l}
}

type accountsView struct {
	Title, Error, Search, Previous, Next string
	Items                                []accounts.User
	User                                 accounts.User
	New, Saved                           bool
}

func (accountsView) ActiveMenuURL() string { return "/admin/users" }

type passwordView struct {
	Title, Error string
	Required     bool
}

func (h *AccountsHandler) Register(r chi.Router) {
	r.Route("/admin/users", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/new", h.Edit)
		r.Get("/{id}", h.Edit)
		r.Post("/create", h.Create)
		r.Post("/save", h.Save)
	})
	r.With(requireAccount).Get("/account/password", h.Password)
	r.With(requireAccount).Post("/account/password", h.ChangePassword)
}
func requireAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		u, _ := GetUserFromContext(r)
		if u.ID == "" {
			if r.Method == http.MethodGet {
				http.Redirect(w, r, "/login", 303)
			} else {
				http.Error(w, "Unauthorized", 401)
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}
func accountSession(r *http.Request) string {
	c, e := r.Cookie("session_id")
	if e != nil {
		return ""
	}
	return c.Value
}
func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "session_id", Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
func (h *AccountsHandler) List(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 254 {
		http.Error(w, "Search too long", 400)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 || page > 100000 {
		page = 1
	}
	users, e := h.Store.List(r.Context(), search, (page-1)*30)
	if e != nil {
		http.Error(w, "Не удалось загрузить пользователей", 500)
		return
	}
	v := accountsView{Title: "Пользователи", Items: users, Search: search, Saved: r.URL.Query().Get("saved") == "1"}
	link := func(p int) string { return "/admin/users?q=" + url.QueryEscape(search) + "&page=" + strconv.Itoa(p) }
	if len(users) > 30 {
		v.Items = users[:30]
		v.Next = link(page + 1)
	}
	if page > 1 {
		v.Previous = link(page - 1)
	}
	h.RenderPage(w, r, "users_admin.html", v)
}
func (h *AccountsHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	v := accountsView{Title: "Новый пользователь", New: id == "", User: accounts.User{Role: "guest", Active: true}}
	if id != "" {
		if _, e := uuid.Parse(id); e != nil {
			http.NotFound(w, r)
			return
		}
		u, e := h.Store.Get(r.Context(), id)
		if errors.Is(e, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if e != nil {
			http.Error(w, "Не удалось загрузить пользователя", 500)
			return
		}
		v.Title = "Учётная запись"
		v.User = u
	}
	h.RenderPage(w, r, "users_edit.html", v)
}
func submittedAccount(r *http.Request) accounts.User {
	revision, _ := strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	return accounts.User{ID: r.PostFormValue("id"), Email: r.PostFormValue("email"), Name: r.PostFormValue("name"), Role: r.PostFormValue("role"), Active: r.PostFormValue("active") == "1", Revision: revision}
}
func (h *AccountsHandler) editError(w http.ResponseWriter, r *http.Request, u accounts.User, isNew bool, e error) {
	status := 400
	message := "Проверьте email, имя и роль пользователя."
	switch {
	case errors.Is(e, accounts.ErrLastAdmin):
		status = 409
		message = "Нельзя отключить последнего активного администратора или изменить его роль. Сначала создайте другого администратора."
	case errors.Is(e, accounts.ErrConflict):
		status = 409
		message = "Учётная запись уже изменена. Откройте её заново перед сохранением."
	case errors.Is(e, accounts.ErrDuplicate):
		status = 409
		message = "Учётная запись с таким email уже существует."
	case errors.Is(e, accounts.ErrPassword):
		message = "Пароли должны совпадать и содержать не менее 12 символов (не более 72 байт)."
	case errors.Is(e, accounts.ErrForbidden):
		http.Error(w, "Forbidden", 403)
		return
	case errors.Is(e, pgx.ErrNoRows):
		http.NotFound(w, r)
		return
	case !errors.Is(e, accounts.ErrInvalid):
		status = 500
		message = "Не удалось сохранить учётную запись."
		log.Error().Err(e).Msg("Account update failed")
	}
	title := "Учётная запись"
	if isNew {
		title = "Новый пользователь"
	}
	h.RenderPageStatus(w, r, "users_edit.html", accountsView{Title: title, User: u, New: isNew, Error: message}, status)
}
func (h *AccountsHandler) Create(w http.ResponseWriter, r *http.Request) {
	u := submittedAccount(r)
	u.ID = ""
	u.Active = true
	pass := r.PostFormValue("password")
	if pass != r.PostFormValue("confirm") {
		h.editError(w, r, u, true, accounts.ErrPassword)
		return
	}
	actor, _ := GetUserFromContext(r)
	_, e := h.Store.Create(r.Context(), actor.ID, accountSession(r), u, pass)
	if e != nil {
		h.editError(w, r, u, true, e)
		return
	}
	http.Redirect(w, r, "/admin/users?saved=1", 303)
}
func (h *AccountsHandler) Save(w http.ResponseWriter, r *http.Request) {
	u := submittedAccount(r)
	if _, e := uuid.Parse(u.ID); e != nil {
		http.Error(w, "Invalid account", 400)
		return
	}
	actor, _ := GetUserFromContext(r)
	if e := h.Store.Update(r.Context(), actor.ID, accountSession(r), u); e != nil {
		h.editError(w, r, u, false, e)
		return
	}
	if u.ID == actor.ID && (u.Email != actor.Email || u.Role != actor.Role || !u.Active) {
		clearSession(w)
		http.Redirect(w, r, "/login", 303)
		return
	}
	http.Redirect(w, r, "/admin/users?saved=1", 303)
}
func (h *AccountsHandler) passwordPage(w http.ResponseWriter, r *http.Request, key string, status int) {
	u, _ := GetUserFromContext(r)
	v := passwordView{Title: h.T(r, "account.password"), Required: u.MustChangePassword}
	if key != "" {
		v.Error = h.T(r, key)
	}
	h.RenderPageStatus(w, r, "account_password.html", v, status)
}
func (h *AccountsHandler) Password(w http.ResponseWriter, r *http.Request) {
	h.passwordPage(w, r, "", 200)
}
func (h *AccountsHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, _ := GetUserFromContext(r)
	if !h.Limiter.Allow("password:" + u.ID) {
		h.passwordPage(w, r, "account.error.limit", 429)
		return
	}
	next := r.PostFormValue("password")
	if next != r.PostFormValue("confirm") {
		h.passwordPage(w, r, "account.error.confirm", 400)
		return
	}
	e := h.Store.ChangePassword(r.Context(), u.ID, accountSession(r), r.PostFormValue("current"), next)
	if e != nil {
		key := "account.error.save"
		status := 500
		switch {
		case errors.Is(e, accounts.ErrCurrentPassword):
			key = "account.error.current"
			status = 400
		case errors.Is(e, accounts.ErrPassword):
			key = "account.error.password"
			status = 400
		case errors.Is(e, accounts.ErrForbidden):
			clearSession(w)
			http.Redirect(w, r, "/login", 303)
			return
		case errors.Is(e, accounts.ErrConflict):
			status = 409
		default:
			log.Error().Err(e).Msg("Password change failed")
		}
		h.passwordPage(w, r, key, status)
		return
	}
	clearSession(w)
	http.Redirect(w, r, "/login?password=changed", 303)
}
