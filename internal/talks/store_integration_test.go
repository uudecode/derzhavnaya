package talks

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/schema"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestQuestionLifecycle(t *testing.T) {
	dsn := os.Getenv("TALKS_TEST_DSN")
	if dsn == "" {
		t.Skip("TALKS_TEST_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "talks_editor_test" {
		t.Fatal("requires isolated talks_editor_test")
	}
	ctx := context.Background()
	p, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	_, e = p.Exec(ctx, `DROP SCHEMA IF EXISTS web CASCADE;DROP TABLE IF EXISTS public.hram_talk CASCADE;
 CREATE SCHEMA web;CREATE TABLE web.users(id uuid PRIMARY KEY);INSERT INTO web.users VALUES('00000000-0000-0000-0000-000000000001');
 CREATE TABLE web.translation(key text,lang text,value text,UNIQUE(key,lang));
 CREATE TABLE public.hram_talk(id integer PRIMARY KEY,data_q date,name varchar(255) NOT NULL DEFAULT '',email varchar(255) NOT NULL DEFAULT '',question text NOT NULL,answer text NOT NULL,data_a date,flag integer);
 INSERT INTO public.hram_talk VALUES(8461,'2020-01-01','Иван','private@example.test','<p>Вопрос</p>','<p>Ответ</p>',NULL,1);
 INSERT INTO public.hram_talk VALUES(8460,'2020-01-01','Имя','','Вопрос','',NULL,1);`)
	must(e)
	for _, name := range []string{"00021_talk_translations.sql", "00033_question_editor.sql", "00034_question_screening.sql"} {
		b, e := schema.MigrationsFS.ReadFile("migrations/" + name)
		must(e)
		_, e = p.Exec(ctx, strings.Split(string(b), "-- +goose Down")[0])
		must(e)
	}
	_, e = p.Exec(ctx, `INSERT INTO web.talk_translation VALUES(8461,'en','Иван','<p>Вопрос</p>','<p>Ответ</p>','Ivan','<p>Question</p>','<p>Answer</p>'),(8461,'fr','Иван','<p>Вопрос</p>','<p>Ответ</p>','Ivan','<p>Question</p>','<p>Réponse</p>');`)
	must(e)
	s := NewStore(p)
	_, e = s.ClaimScreening(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("archive queued for screening", e)
	}
	queries := db.New(p)
	actor := "00000000-0000-0000-0000-000000000001"
	old, e := s.Get(ctx, 8461)
	must(e)
	if old.Translations[0].Status != "ready" {
		t.Fatal("lost existing translation")
	}
	old.Email = "changed@example.test"
	must(s.Save(ctx, &old, actor))
	if old.DateA != "" {
		t.Fatal("invented date for an old answer")
	}
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("unchanged archive queued for translation", e)
	}
	_, e = queries.GetPublishedQuestion(ctx, db.GetPublishedQuestionParams{ID: 8460, Locale: "en"})
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("unanswered record exposed", e)
	}
	request := uuid.NewString()
	results := make(chan error, 2)
	for range 2 {
		go func() {
			results <- s.Submit(ctx, request, "browser-one", "Мария", "private@example.test", "Можно ли <b>задать</b> вопрос?")
		}()
	}
	for range 2 {
		must(<-results)
	}
	must(s.Submit(ctx, request, "browser-one", "Мария", "private@example.test", "Можно ли <b>задать</b> вопрос?"))
	var id int64
	var count int
	must(p.QueryRow(ctx, `SELECT count(*),max(talk_id) FROM web.talk_submission`).Scan(&count, &id))
	if count != 1 || id <= 8461 {
		t.Fatal("duplicate submission or bad sequence", count, id)
	}
	d, e := s.Get(ctx, id)
	must(e)
	if d.State != "pending" || strings.Contains(d.Question, "<b>") || !strings.Contains(d.Question, "&lt;b&gt;") {
		t.Fatal("new question is not private plain text", d)
	}
	check, e := s.ClaimScreening(ctx)
	must(e)
	if check.ID != id || check.Question != d.Question {
		t.Fatal("wrong screening source")
	}
	_, e = s.ClaimScreening(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("screening claimed twice")
	}
	must(s.FinishScreening(ctx, check, ScreeningResult{}, errors.New("service unavailable")))
	_, e = s.ClaimScreening(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("failure retried without delay")
	}
	_, e = p.Exec(ctx, `UPDATE web.talk_screening SET retry_at=now()-interval '1 second' WHERE talk_id=$1`, id)
	must(e)
	check2, e := s.ClaimScreening(ctx)
	must(e)
	must(s.FinishScreening(ctx, check, ScreeningResult{Verdict: "clear", Reason: "Old lease"}, nil))
	must(s.FinishScreening(ctx, check2, ScreeningResult{Verdict: "suspicious", Reason: "Посторонняя реклама"}, nil))
	d, e = s.Get(ctx, id)
	must(e)
	if d.State != "pending" || d.ScreeningVerdict != "suspicious" || d.ScreeningStatus != "ready" {
		t.Fatal("screening changed moderation or lost verdict")
	}
	_, e = queries.GetPublishedQuestion(ctx, db.GetPublishedQuestionParams{ID: int32(id), Locale: "en"})
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("pending record exposed")
	}
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("pending record sent to translation")
	}
	d.State = "published"
	if s.Save(ctx, &d, actor) == nil {
		t.Fatal("published without answer")
	}
	d.Answer = "<p>Ответ 15 декабря.</p><script>bad()</script>"
	must(s.Save(ctx, &d, actor))
	if strings.Contains(d.Answer, "script") || d.DateA == "" {
		t.Fatal("answer unsafe or undated")
	}
	stale := d
	j, e := s.Claim(ctx)
	must(e)
	if j.ID != id {
		t.Fatal("wrong job")
	}
	must(s.Finish(ctx, j, Result{Name: "Maria", Question: "Question?", Answer: "Answer on 15 December."}, nil))
	public, e := queries.GetPublishedQuestion(ctx, db.GetPublishedQuestionParams{ID: int32(id), Locale: j.Locale})
	must(e)
	if public.ContentLang != j.Locale {
		t.Fatal("translation not displayed")
	}
	d.Question += " Дополнение."
	must(s.Save(ctx, &d, actor))
	if !errors.Is(s.Save(ctx, &stale, actor), ErrConflict) {
		t.Fatal("stale edit overwritten")
	}
	public, e = queries.GetPublishedQuestion(ctx, db.GetPublishedQuestionParams{ID: int32(id), Locale: j.Locale})
	must(e)
	if public.ContentLang != "ru" {
		t.Fatal("stale translation displayed")
	}
	// A result from an old source/lease must never overwrite a newer edit.
	must(s.Finish(ctx, j, Result{Name: "Wrong", Question: "Wrong", Answer: "Wrong"}, nil))
	fresh, e := s.Claim(ctx)
	must(e)
	d.State = "hidden"
	must(s.Save(ctx, &d, actor))
	must(s.Finish(ctx, fresh, Result{Name: "Hidden", Question: "Hidden", Answer: "Hidden"}, nil))
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("hidden question still queued")
	}
	_, e = queries.GetPublishedQuestion(ctx, db.GetPublishedQuestionParams{ID: int32(id), Locale: "ru"})
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("hidden question exposed")
	}
	must(s.Submit(ctx, uuid.NewString(), "browser-one", "Мария", "", "Второй вопрос"))
	must(s.Submit(ctx, uuid.NewString(), "browser-one", "Мария", "", "Третий вопрос"))
	_, e = p.Exec(ctx, `UPDATE web.talk_screening_budget SET attempts=30 WHERE hour=date_trunc('hour',now())`)
	must(e)
	_, e = s.ClaimScreening(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("screening budget bypass")
	}
	_, e = p.Exec(ctx, `UPDATE web.talk_screening_budget SET attempts=0 WHERE hour=date_trunc('hour',now())`)
	must(e)
	check, e = s.ClaimScreening(ctx)
	must(e)
	changed, e := s.Get(ctx, check.ID)
	must(e)
	changed.Question = "Исправленный вопрос"
	must(s.Save(ctx, &changed, actor))
	must(s.FinishScreening(ctx, check, ScreeningResult{Verdict: "suspicious", Reason: "Old text"}, nil))
	changed, e = s.Get(ctx, check.ID)
	must(e)
	if changed.ScreeningStatus != "stale" || changed.ScreeningReason != "" {
		t.Fatal("stale assessment shown")
	}
	check, e = s.ClaimScreening(ctx)
	must(e)
	must(s.FinishScreening(ctx, check, ScreeningResult{}, errors.New("offline")))
	_, e = p.Exec(ctx, `UPDATE web.talk_screening SET retry_at=now()-interval '1 second' WHERE talk_id=$1`, check.ID)
	must(e)
	check, e = s.ClaimScreening(ctx)
	must(e)
	must(s.FinishScreening(ctx, check, ScreeningResult{}, errors.New("still offline")))
	failed, e := s.Get(ctx, check.ID)
	must(e)
	if failed.ScreeningStatus != "error" || failed.ScreeningVerdict != "" || failed.State != "pending" {
		t.Fatal("failed check did not remain unassessed")
	}
	_, e = s.ClaimScreening(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("third paid attempt allowed")
	}
	if !errors.Is(s.Submit(ctx, uuid.NewString(), "browser-one", "Мария", "", "Четвёртый вопрос"), ErrRate) {
		t.Fatal("rate limit missing")
	}
	// Migration down/up preserves original questions, answers, flags and old translations.
	hash := func() string {
		var h string
		must(p.QueryRow(ctx, `SELECT md5(string_agg(ROW(id,name,email,question,answer,flag,data_q,data_a)::text,'' ORDER BY id)) FROM public.hram_talk`).Scan(&h))
		return h
	}
	before := hash()
	b34, e := schema.MigrationsFS.ReadFile("migrations/00034_question_screening.sql")
	must(e)
	_, e = p.Exec(ctx, strings.Split(string(b34), "-- +goose Down")[1])
	must(e)
	b, e := schema.MigrationsFS.ReadFile("migrations/00033_question_editor.sql")
	must(e)
	parts := strings.Split(string(b), "-- +goose Down")
	_, e = p.Exec(ctx, parts[1])
	must(e)
	_, e = p.Exec(ctx, parts[0])
	must(e)
	if hash() != before {
		t.Fatal("migration changed original data")
	}
}
