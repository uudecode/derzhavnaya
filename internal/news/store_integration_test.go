package news

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/schema"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
)

func TestPostgresNews(t *testing.T) {
	dsn := os.Getenv("NEWS_TEST_DSN")
	if dsn == "" {
		t.Skip("NEWS_TEST_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ConnConfig.Database != "news_editor_test" {
		t.Fatal("requires isolated news_editor_test database")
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
	_, e = p.Exec(ctx, `DROP SCHEMA IF EXISTS web CASCADE; DROP TABLE IF EXISTS public.hram_news CASCADE;
 CREATE SCHEMA web; CREATE TABLE web.users(id uuid primary key);INSERT INTO web.users VALUES('00000000-0000-0000-0000-000000000001');
 CREATE TABLE web.menu_item(position integer,icon text,label text,url text,role text);CREATE TABLE web.translation(key text,lang text,value text,UNIQUE(key,lang));
 CREATE TABLE public.hram_news(id integer primary key,data date,news text NOT NULL,url varchar(255) NOT NULL DEFAULT '',chapter varchar(30));
 CREATE TABLE web.news_translation(news_id integer REFERENCES public.hram_news(id) ON DELETE CASCADE,locale text,source_news text,body text,PRIMARY KEY(news_id,locale));
 INSERT INTO public.hram_news VALUES(1107,'2020-01-01','<p>Архив</p>','','ОБЩЕЦЕРКОВНЫЕ');
 INSERT INTO web.news_translation VALUES(1107,'en','<p>Архив</p>','<p>Archive</p>');`)
	must(e)
	migration, e := schema.MigrationsFS.ReadFile("migrations/00028_news_editor.sql")
	must(e)
	_, e = p.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0])
	must(e)
	s := NewStore(p)
	q := db.New(p)
	actor := "00000000-0000-0000-0000-000000000001"
	archive, e := s.Get(ctx, 1107)
	must(e)
	if !archive.Published || archive.Translations[0].Status != "ready" {
		t.Fatal("archive changed", archive)
	}
	archive.Date = "2020-01-02"
	must(s.Save(ctx, &archive, actor))
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("archive retranslated", e)
	}
	d := Document{Date: "2026-12-14", Body: "<p>Новость 14 декабря</p>", Chapter: Site}
	must(s.Save(ctx, &d, actor))
	if d.ID <= 1107 {
		t.Fatal("sequence conflicts")
	}
	public := func(id int64) []db.ListNewsRow {
		t.Helper()
		rows, e := q.ListNews(ctx, db.ListNewsParams{Locale: "en", NewsID: int32(id), PageLimit: 20})
		must(e)
		return rows
	}
	if len(public(d.ID)) != 0 {
		t.Fatal("draft leaked")
	}
	years, e := q.ListNewsYears(ctx)
	must(e)
	if len(years) != 1 || years[0] != 2020 {
		t.Fatal("draft year leaked", years)
	}
	j, e := s.Claim(ctx)
	must(e)
	other, e := s.Claim(ctx)
	must(e)
	if j.Locale == other.Locale {
		t.Fatal("duplicate lease")
	}
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal(e)
	}
	stale := d
	d.Body = "<p>Исправлено 14 декабря</p>"
	d.Published = true
	must(s.Save(ctx, &d, actor))
	if !errors.Is(s.Save(ctx, &stale, actor), ErrConflict) {
		t.Fatal("stale save")
	}
	must(s.Finish(ctx, j, Result{Body: "STALE"}, nil))
	rows := public(d.ID)
	if len(rows) != 1 || rows[0].BodyLang != "ru" {
		t.Fatal("stale result published")
	}
	j, e = s.Claim(ctx)
	must(e)
	must(s.Finish(ctx, j, Result{Body: "<p>Corrected 14 December</p>", Model: "test"}, nil))
	if public(d.ID)[0].BodyLang != "en" {
		t.Fatal("translation missing")
	}
	rev := d.Revision
	d.Date = "2026-12-15"
	must(s.Save(ctx, &d, actor))
	if public(d.ID)[0].BodyLang != "en" {
		t.Fatal("date edit lost translation")
	}
	if !errors.Is(s.Delete(ctx, d.ID, rev), ErrConflict) {
		t.Fatal("stale delete")
	}
	other, e = s.Claim(ctx)
	must(e)
	_, e = p.Exec(ctx, `UPDATE web.news_translation_job SET attempts=3,lease_until=now()-interval '1 minute' WHERE news_id=$1 AND locale=$2`, other.ID, other.Locale)
	must(e)
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("exhausted job reclaimed", e)
	}
	must(s.Retry(ctx, d.ID, d.Revision))
	other, e = s.Claim(ctx)
	must(e)
	must(s.Finish(ctx, other, Result{}, errors.New("test failure")))
	d.Published = false
	must(s.Save(ctx, &d, actor))
	if len(public(d.ID)) != 0 {
		t.Fatal("unpublished visible")
	}
	must(s.Delete(ctx, d.ID, d.Revision))
	var count int
	must(p.QueryRow(ctx, `SELECT count(*) FROM web.news_translation_job WHERE news_id=$1`, d.ID).Scan(&count))
	if count != 0 {
		t.Fatal("queue orphan")
	}
	must(p.QueryRow(ctx, `SELECT count(*) FROM web.news_translation WHERE news_id=$1`, d.ID).Scan(&count))
	if count != 0 {
		t.Fatal("translation orphan")
	}
}
