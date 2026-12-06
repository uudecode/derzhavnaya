package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"context"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type QuestionsHandler struct {
	BaseHandler
	Published interface {
		GetPublishedQuestion(context.Context, db.GetPublishedQuestionParams) (db.GetPublishedQuestionRow, error)
	}
	Store interface {
		ListAnsweredQuestions(context.Context, db.ListAnsweredQuestionsParams) ([]db.ListAnsweredQuestionsRow, error)
	}
}

func NewQuestionsHandler(queries *db.Queries, cfg *config.Config, renderer *render.Engine, trans *translator.Translator) *QuestionsHandler {
	return &QuestionsHandler{
		Published: queries,
		Store:     queries,
		BaseHandler: BaseHandler{
			DB:         queries,
			Renderer:   renderer,
			Cfg:        cfg,
			Translator: trans,
		},
	}
}

func (h *QuestionsHandler) Register(r chi.Router) {
	r.Get("/talks", h.Talks)
	r.Get("/talks/{id}", h.Question)
}

func (h *QuestionsHandler) Question(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	item, err := h.Published.GetPublishedQuestion(r.Context(), db.GetPublishedQuestionParams{ID: int32(id), Locale: GetLangFromCtx(r).String()})
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	v := viewmodel.NewTalkView([]viewmodel.QuestionView{{ID: item.ID, DataQ: item.DataQ.Time, Name: item.Name, ContentLang: item.ContentLang, Question: template.HTML(render.UgcPolicy.Sanitize(item.Question)), Answer: template.HTML(render.UgcPolicy.Sanitize(item.Answer))}}, false, "", 0, r.URL.Path)
	v.Detail = true
	h.RenderPage(w, r, "talks.html", v)
}

func (h *QuestionsHandler) Talks(w http.ResponseWriter, r *http.Request) {
	pageSize := 20
	cursorTimeStr := r.URL.Query().Get("cursor_time")
	cursorIDStr := r.URL.Query().Get("cursor_id")
	p := db.ListAnsweredQuestionsParams{Locale: GetLangFromCtx(r).String(), PageLimit: int32(pageSize + 1)}
	if cursorTimeStr != "" || cursorIDStr != "" {
		lastTime, dateErr := time.Parse(time.RFC3339, cursorTimeStr)
		lastID, idErr := strconv.ParseInt(cursorIDStr, 10, 32)
		if dateErr != nil || idErr != nil || lastID < 1 {
			http.Error(w, "Invalid cursor", http.StatusBadRequest)
			return
		}
		p.LastDate = pgtype.Date{Time: lastTime, Valid: true}
		p.LastID = int32(lastID)
	}
	items, err := h.Store.ListAnsweredQuestions(r.Context(), p)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	hasNext := len(items) > pageSize

	var rawItems []db.ListAnsweredQuestionsRow
	if hasNext {
		rawItems = items[:pageSize]
	} else {
		rawItems = items
	}

	viewItems := make([]viewmodel.QuestionView, len(rawItems))
	for i, item := range rawItems {
		cleanQ := render.UgcPolicy.Sanitize(item.Question)
		cleanA := render.UgcPolicy.Sanitize(item.Answer)

		viewItems[i] = viewmodel.QuestionView{
			ID:          item.ID,
			DataQ:       item.DataQ.Time,
			Name:        item.Name,
			ContentLang: item.ContentLang,
			Question:    template.HTML(cleanQ),
			Answer:      template.HTML(cleanA),
		}
	}

	var nextCursorTime string
	var nextCursorID int32
	if hasNext {
		lastRaw := rawItems[len(rawItems)-1]
		nextCursorTime = lastRaw.SortDate.Time.Format(time.RFC3339)
		nextCursorID = lastRaw.ID
	}

	data := viewmodel.NewTalkView(viewItems, hasNext, nextCursorTime, nextCursorID, "/talks")

	h.RenderPage(w, r, "talks.html", data)
}
