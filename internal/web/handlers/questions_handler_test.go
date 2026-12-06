package handlers

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type talkFixture struct {
	listParams   db.ListAnsweredQuestionsParams
	detailParams db.GetPublishedQuestionParams
	rows         []db.ListAnsweredQuestionsRow
	err          error
}

func (f *talkFixture) ListAnsweredQuestions(_ context.Context, p db.ListAnsweredQuestionsParams) ([]db.ListAnsweredQuestionsRow, error) {
	f.listParams = p
	return f.rows, f.err
}
func (f *talkFixture) GetPublishedQuestion(_ context.Context, p db.GetPublishedQuestionParams) (db.GetPublishedQuestionRow, error) {
	f.detailParams = p
	return db.GetPublishedQuestionRow{ID: p.ID, ContentLang: p.Locale, Name: "Name " + p.Locale,
		Question: "<p>Question " + p.Locale + "</p>", Answer: "<p>Answer " + p.Locale + "</p><script>evil()</script>"}, f.err
}

func talkRouter(f *talkFixture) *chi.Mux {
	trans := translator.NewTranslator(nil)
	trans.DB = galleryStrings{}
	h := &QuestionsHandler{BaseHandler: BaseHandler{Renderer: render.NewEngine(trans), Translator: trans}, Store: f, Published: f}
	r := chi.NewRouter()
	r.Use(LanguageMiddleware)
	h.Register(r)
	return r
}

func TestTalkLanguageAndCursor(t *testing.T) {
	f := &talkFixture{}
	r := talkRouter(f)
	dateQ := pgtype.Date{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	dateA := pgtype.Date{Time: time.Date(2017, 3, 22, 0, 0, 0, 0, time.UTC), Valid: true}
	for _, lang := range []string{"ru", "en", "fr"} {
		f.rows = nil
		for i := 0; i < 21; i++ {
			f.rows = append(f.rows, db.ListAnsweredQuestionsRow{ID: int32(100 - i), DataQ: dateQ, SortDate: dateA,
				Name: "Name " + lang, Question: fmt.Sprintf("<p>Question %s %d</p>", lang, i), Answer: "Answer " + lang + "<script>evil()</script>", ContentLang: lang})
		}
		for _, path := range []string{"/talks", "/talks/100"} {
			req := httptest.NewRequest("GET", path, nil)
			req.Header.Set("Cookie", "lang="+lang)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, `lang="`+lang+`"`) || !strings.Contains(body, "Question "+lang) || !strings.Contains(body, "Answer "+lang) || strings.Contains(body, "evil()") {
				t.Fatalf("%s %s: invalid localized/sanitized page (%d)", path, lang, w.Code)
			}
			if path == "/talks" {
				if f.listParams.Locale != lang || f.listParams.PageLimit != 21 || strings.Contains(body, fmt.Sprintf("Question %s 20", lang)) {
					t.Fatal("wrong locale, page size or lookahead displayed")
				}
				link := regexp.MustCompile(`href="(/talks\?[^"]+)"`).FindStringSubmatch(body)
				if len(link) != 2 {
					t.Fatal("next page link missing")
				}
				u, parseErr := url.Parse(html.UnescapeString(link[1]))
				if parseErr != nil || u.Query().Get("cursor_time") != "2017-03-22T00:00:00Z" || u.Query().Get("cursor_id") != "81" {
					t.Fatal("cursor must use answer sorting date, not question date")
				}
			} else if f.detailParams.Locale != lang || f.detailParams.ID != 100 {
				t.Fatal("detail query lost locale or ID")
			}
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/talks?cursor_time=2017-03-22T00:00:00Z&cursor_id=81", nil))
	if w.Code != 200 || f.listParams.LastID != 81 || !f.listParams.LastDate.Time.Equal(dateA.Time) {
		t.Fatal("cursor not passed to query")
	}
}

func TestTalkRejectsInvalidCursorsAndHandlesErrors(t *testing.T) {
	f := &talkFixture{}
	r := talkRouter(f)
	for _, query := range []string{"cursor_id=3", "cursor_time=bad&cursor_id=3", "cursor_time=2017-03-22T00:00:00Z&cursor_id=-1", "cursor_time=2017-03-22T00:00:00Z&cursor_id=2147483648"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/talks?"+query, nil))
		if w.Code != 400 {
			t.Fatalf("%s: %d", query, w.Code)
		}
	}
	if f.listParams.PageLimit != 0 {
		t.Fatal("invalid cursor reached database")
	}
	for _, path := range []string{"/talks", "/talks/100"} {
		f.err = errors.New("database unavailable")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 500 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
