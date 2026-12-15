package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/talks"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

type talksEditorStore interface {
	List(context.Context, string, string, int) ([]talks.Document, error)
	Get(context.Context, int64) (talks.Document, error)
	Save(context.Context, *talks.Document, string) error
	Retry(context.Context, int64, int64) error
	Submit(context.Context, string, string, string, string, string) error
}
type TalksEditor struct {
	BaseHandler
	Store  talksEditorStore
	Tokens *talks.FormTokens
	Now    func() time.Time
}

func NewTalksEditor(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *talks.Store, tokens *talks.FormTokens) *TalksEditor {
	return &TalksEditor{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s, Tokens: tokens, Now: time.Now}
}

type questionForm struct {
	Title, Name, Email, Question, Request, Error string
	Token                                        string
	Sent, Consent                                bool
}

func (questionForm) ActiveMenuURL() string { return "/talks" }

type talkTranslationView struct {
	talks.Translation
	QuestionHTML, AnswerHTML template.HTML
}
type talksAdminView struct {
	Title, Error, Search, State, Previous, Next string
	Items                                       []talks.Document
	Doc                                         talks.Document
	Saved, Preview                              bool
	QuestionHTML, AnswerHTML                    template.HTML
	Translations                                []talkTranslationView
}

func (talksAdminView) ActiveMenuURL() string { return "/admin/talks" }
func (h *TalksEditor) Register(r chi.Router) {
	r.Get("/talks/ask", h.Ask)
	r.Post("/talks/ask", h.Submit)
	r.Route("/admin/talks", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.List)
		r.Get("/{id}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/{id}/retry", h.Retry)
	})
}
func (h *TalksEditor) Ask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookie, e := r.Cookie("question_sender")
	if e != nil || !validUUID(cookie.Value) {
		cookie = &http.Cookie{Name: "question_sender", Value: uuid.NewString(), Path: "/talks/ask", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400}
		http.SetCookie(w, cookie)
	}
	id := uuid.NewString()
	h.RenderPage(w, r, "question_form.html", questionForm{Title: h.T(r, "talks.ask"), Request: id, Token: h.Tokens.Issue(cookie.Value, id, h.Now()), Sent: r.URL.Query().Get("sent") == "1"})
}
func validUUID(s string) bool { _, e := uuid.Parse(s); return e == nil && len(s) == 36 }
func (h *TalksEditor) Submit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if e := r.ParseForm(); e != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	v := questionForm{Title: h.T(r, "talks.ask"), Name: strings.TrimSpace(r.PostForm.Get("name")), Email: strings.TrimSpace(r.PostForm.Get("email")), Question: strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get("question"), "\r\n", "\n")), Request: r.PostForm.Get("request_id"), Consent: r.PostForm.Get("consent") == "yes"}
	v.Token = r.PostForm.Get("form_token")
	fail := func(key string) { v.Error = h.T(r, key); h.RenderPage(w, r, "question_form.html", v) }
	cookie, e := r.Cookie("question_sender")
	if e != nil || !validUUID(cookie.Value) || !validUUID(v.Request) {
		fail("talks.ask_session")
		return
	}
	if r.PostForm.Get("website") != "" {
		http.Redirect(w, r, "/talks/ask?sent=1", 303)
		return
	}
	if !h.Tokens.Valid(v.Token, cookie.Value, v.Request, h.Now()) {
		v.Token = h.Tokens.Issue(cookie.Value, v.Request, h.Now())
		fail("talks.ask_token")
		return
	}
	if !v.Consent || !talks.ValidSubmission(v.Name, v.Email, v.Question) {
		fail("talks.ask_invalid")
		return
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	e = h.Store.Submit(r.Context(), v.Request, hex.EncodeToString(hash[:]), v.Name, v.Email, v.Question)
	if errors.Is(e, talks.ErrRate) {
		w.Header().Set("Retry-After", "900")
		fail("talks.ask_limit")
		return
	}
	if e != nil {
		log.Error().Err(e).Msg("Question submission storage failed")
		fail("talks.ask_error")
		return
	}
	http.Redirect(w, r, "/talks/ask?sent=1", 303)
}
func (h *TalksEditor) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search, state := q.Get("q"), q.Get("state")
	if !q.Has("state") {
		state = "pending"
	}
	page := 1
	var e error
	if q.Get("page") != "" {
		page, e = strconv.Atoi(q.Get("page"))
	}
	if e != nil || page < 1 || page > 100000 || len(search) > 200 || (state != "" && state != "pending" && state != "published" && state != "hidden") {
		http.Error(w, "Invalid filter", 400)
		return
	}
	docs, e := h.Store.List(r.Context(), search, state, (page-1)*30)
	if e != nil {
		h.failure(w, e)
		return
	}
	v := talksAdminView{Title: "Обработка вопросов", Items: docs, Search: search, State: state}
	link := func(p int) string {
		return "/admin/talks?" + url.Values{"page": {strconv.Itoa(p)}, "q": {search}, "state": {state}}.Encode()
	}
	if len(docs) > 30 {
		v.Items = docs[:30]
		v.Next = link(page + 1)
	}
	if page > 1 {
		v.Previous = link(page - 1)
	}
	h.RenderPage(w, r, "talks_admin.html", v)
}
func (h *TalksEditor) failure(w http.ResponseWriter, e error) {
	log.Error().Err(e).Msg("Question editor storage failed")
	http.Error(w, "Internal Server Error", 500)
}
func (h *TalksEditor) edit(w http.ResponseWriter, r *http.Request, v talksAdminView) {
	v.Title = "Обработка вопроса"
	v.QuestionHTML = template.HTML(talks.Clean(v.Doc.Question))
	v.AnswerHTML = template.HTML(talks.Clean(v.Doc.Answer))
	for _, tr := range v.Doc.Translations {
		v.Translations = append(v.Translations, talkTranslationView{tr, template.HTML(talks.Clean(tr.Question)), template.HTML(talks.Clean(tr.Answer))})
	}
	h.RenderPage(w, r, "talks_edit.html", v)
}
func (h *TalksEditor) Edit(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if e != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	d, e := h.Store.Get(r.Context(), id)
	if errors.Is(e, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if e != nil {
		h.failure(w, e)
		return
	}
	h.edit(w, r, talksAdminView{Doc: d, Saved: r.URL.Query().Get("saved") == "1"})
}
func (h *TalksEditor) Save(w http.ResponseWriter, r *http.Request) {
	if e := r.ParseForm(); e != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	id, e := strconv.ParseInt(r.PostForm.Get("id"), 10, 32)
	rev, e2 := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	if e != nil || e2 != nil || id < 1 || rev < 1 {
		http.Error(w, "Invalid revision", 400)
		return
	}
	d := talks.Document{ID: id, Revision: rev, Name: r.PostForm.Get("name"), Email: r.PostForm.Get("email"), Question: r.PostForm.Get("question"), Answer: r.PostForm.Get("answer"), DateA: r.PostForm.Get("date_a"), State: r.PostForm.Get("state")}
	if e = d.Validate(); e != nil {
		h.edit(w, r, talksAdminView{Doc: d, Error: e.Error()})
		return
	}
	if r.PostForm.Get("action") == "preview" {
		h.edit(w, r, talksAdminView{Doc: d, Preview: true})
		return
	}
	if r.PostForm.Get("action") != "save" {
		http.Error(w, "Invalid action", 400)
		return
	}
	user, _ := GetUserFromContext(r)
	e = h.Store.Save(r.Context(), &d, user.ID)
	if errors.Is(e, talks.ErrConflict) {
		h.edit(w, r, talksAdminView{Doc: d, Error: "Вопрос изменён в другой вкладке. Ваш текст сохранён в этой форме: скопируйте его и откройте свежую запись перед повторным сохранением."})
		return
	}
	if e != nil {
		log.Error().Err(e).Msg("Question editor save failed")
		h.edit(w, r, talksAdminView{Doc: d, Error: "Не удалось сохранить изменения. Текст остался в форме; попробуйте ещё раз."})
		return
	}
	http.Redirect(w, r, "/admin/talks/"+strconv.FormatInt(d.ID, 10)+"?saved=1", 303)
}
func (h *TalksEditor) Retry(w http.ResponseWriter, r *http.Request) {
	if e := r.ParseForm(); e != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	rev, e2 := strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
	if e != nil || e2 != nil || id < 1 || rev < 1 {
		http.Error(w, "Invalid revision", 400)
		return
	}
	e = h.Store.Retry(r.Context(), id, rev)
	if errors.Is(e, talks.ErrConflict) {
		http.Error(w, "Запись изменена. Обновите страницу.", 409)
		return
	}
	if e != nil {
		h.failure(w, e)
		return
	}
	http.Redirect(w, r, "/admin/talks/"+strconv.FormatInt(id, 10), 303)
}
