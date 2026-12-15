package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"Derzhavnaya/schema"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

func TestArchiveMigration(t *testing.T) {
	dsn := os.Getenv("CUTOVER_MIGRATION_DSN")
	if dsn == "" {
		t.Skip("CUTOVER_MIGRATION_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "cutover_migration_test" {
		t.Fatal("requires isolated cutover_migration_test")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	conn, e := sql.Open("pgx", dsn)
	must(e)
	defer conn.Close()
	_, e = conn.Exec(`DROP SCHEMA IF EXISTS web CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public`)
	must(e)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 31))
	_, e = conn.Exec(`INSERT INTO public.hram_news(id,news,published) VALUES (1,'visible',true),(2,'private',false);
 INSERT INTO public.hram_talk(id,question,answer,flag) VALUES (1,'visible','answer',1),(2,'private','answer',0),(3,'pending','',NULL),(4,'unanswered','',1);`)
	must(e)
	checksum := func() string {
		var s string
		must(conn.QueryRow(`SELECT md5(string_agg((to_jsonb(p)-'revision')::text,'' ORDER BY path)) FROM web.information_page p`).Scan(&s))
		return s
	}
	before := checksum()
	pool, e := pgxpool.New(context.Background(), dsn)
	must(e)
	defer pool.Close()
	store := archiveDB{pool}
	var expected struct {
		Pages []struct{ Path, Title, Body, Locale string }
	}
	b, e := os.ReadFile("../../../data/cutover/catalogue.json")
	must(e)
	must(json.Unmarshal(b, &expected))
	verify := func() {
		pages, e := store.List(context.Background())
		must(e)
		if len(pages) != len(expected.Pages) {
			t.Fatal("page count", len(pages))
		}
		for _, want := range expected.Pages {
			got, e := store.Get(context.Background(), want.Path)
			must(e)
			if got.Title != want.Title || got.Body != want.Body || got.Locale != want.Locale {
				t.Fatal("page changed in database", want.Path)
			}
		}
		recordings, e := store.Recordings(context.Background())
		must(e)
		if len(recordings) != 9 {
			t.Fatal("recording count", len(recordings))
		}
		version, err := goose.GetDBVersion(conn)
		must(err)
		if version >= 39 {
			paths, e := store.Sitemap(context.Background())
			must(e)
			if len(paths) < 100 {
				t.Fatal("sitemap unexpectedly small", len(paths))
			}
			all := "\n" + strings.Join(paths, "\n") + "\n"
			for _, path := range []string{"/news/1", "/talks/1"} {
				if !strings.Contains(all, "\n"+path+"\n") {
					t.Fatal("published record absent", path)
				}
			}
			for _, path := range []string{"/news/2", "/talks/2", "/talks/3", "/talks/4"} {
				if strings.Contains(all, "\n"+path+"\n") {
					t.Fatal("private record exposed", path)
				}
			}
			h := &ArchiveHandler{Store: store}
			w := httptest.NewRecorder()
			h.Sitemap(w, httptest.NewRequest("GET", "https://v2.derzhavnaya.spb.ru/sitemap.xml", nil))
			if w.Code != 200 || !strings.Contains(w.Body.String(), "https://v2.derzhavnaya.spb.ru/archive/") {
				t.Fatal("sitemap failed")
			}
		}
		if checksum() != before {
			t.Fatal("existing content changed")
		}
	}
	must(goose.UpTo(conn, "migrations", 32))
	verify()
	must(goose.UpTo(conn, "migrations", 32))
	verify()
	must(goose.DownTo(conn, "migrations", 31))
	if checksum() != before {
		t.Fatal("rollback altered existing content")
	}
	must(goose.UpTo(conn, "migrations", 32))
	verify()
	// The next migration must compose with the complete schema without queuing
	// the imported archive for paid translation.
	must(goose.UpTo(conn, "migrations", 33))
	verify()
	var jobs int
	must(conn.QueryRow(`SELECT count(*) FROM web.talk_translation_job`).Scan(&jobs))
	if jobs != 0 {
		t.Fatal("archive translation queued by migration")
	}
	must(goose.UpTo(conn, "migrations", 34))
	verify()
	must(conn.QueryRow(`SELECT count(*) FROM web.talk_screening`).Scan(&jobs))
	if jobs != 0 {
		t.Fatal("archive queued for screening")
	}
	var signingKey string
	must(conn.QueryRow(`SELECT secret FROM web.question_form_key WHERE singleton`).Scan(&signingKey))
	must(goose.UpTo(conn, "migrations", 34))
	var afterKey string
	must(conn.QueryRow(`SELECT secret FROM web.question_form_key WHERE singleton`).Scan(&afterKey))
	if len(signingKey) < 32 || signingKey != afterKey {
		t.Fatal("form signing key missing or changed on startup")
	}
	must(goose.DownTo(conn, "migrations", 33))
	verify()
	must(goose.UpTo(conn, "migrations", 34))
	verify()
	must(goose.DownTo(conn, "migrations", 32))
	verify()
	must(goose.UpTo(conn, "migrations", 40))
	verify()
}
