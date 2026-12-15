package library

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/news"
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"strings"
	"testing"
)

func TestLibraryEditorStore(t *testing.T) {
	dsn := os.Getenv("LIBRARY_EDITOR_TEST_DSN")
	if dsn == "" {
		t.Skip("LIBRARY_EDITOR_TEST_DSN not set")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "library_editor_test" {
		t.Fatal("requires isolated library_editor_test")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	conn, err := sql.Open("pgx", dsn)
	must(err)
	defer conn.Close()
	_, err = conn.Exec("DROP SCHEMA IF EXISTS web CASCADE;DROP SCHEMA public CASCADE;CREATE SCHEMA public")
	must(err)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 38))
	var catalogue struct {
		Documents []struct {
			Code, Title, Body string
			SourcePath        string `json:"source_path"`
			SourceSHA         string `json:"source_sha256"`
			Search            string `json:"search_text"`
		}
	}
	b, err := os.ReadFile("../../data/library/catalogue.json")
	must(err)
	must(json.Unmarshal(b, &catalogue))
	// Every historical document, including the formerly empty SSI pages, must survive.
	for _, d := range catalogue.Documents {
		_, err = conn.Exec(`INSERT INTO web.library_document(code,title,body,search_text,source_path,source_sha256) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(code) DO NOTHING`, d.Code, d.Title, d.Body, d.Search, d.SourcePath, d.SourceSHA)
		must(err)
	}
	checksum := func() string {
		var v string
		must(conn.QueryRow(`SELECT md5(string_agg((to_jsonb(d)-ARRAY['published','revision'])::text,'' ORDER BY code)) FROM web.library_document d`).Scan(&v))
		return v
	}
	before := checksum()
	must(goose.UpTo(conn, "migrations", 39))
	if checksum() != before {
		t.Fatal("migration changed archive")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	s := NewStore(pool)
	q := db.New(pool)
	var jobs int
	must(pool.QueryRow(ctx, "SELECT count(*) FROM web.library_translation_job").Scan(&jobs))
	if jobs != 0 {
		t.Fatal("archive automatically queued")
	}
	for _, d := range catalogue.Documents {
		got, err := s.Get(ctx, "document", d.Code)
		must(err)
		if got.Body != d.Body {
			t.Fatal("archive text changed", d.Code)
		}
		got.Published = false
		must(s.Save(ctx, &got))
		got.Published = true
		must(s.Save(ctx, &got))
		stored, err := s.Get(ctx, "document", d.Code)
		must(err)
		if stored.Body != d.Body || Plain(stored.Body) != Plain(d.Body) {
			t.Fatal("metadata edit lost text", d.Code)
		}
	}
	sec := Record{Kind: "section", Title: "Test section", Published: true}
	must(s.Save(ctx, &sec))
	sub := Record{Kind: "subsection", ParentID: ID(sec.Key), Title: "Test subsection", Published: true}
	must(s.Save(ctx, &sub))
	doc := Record{Kind: "document", Title: "Test article", Body: "<p>Original 2026 text.</p>", Published: true}
	must(s.Save(ctx, &doc))
	entry := Record{Kind: "entry", Title: "Test reference", ParentID: ID(sub.Key), DocumentCode: doc.Key, EntryKind: "article", Published: true}
	must(s.Save(ctx, &entry))
	for _, record := range []Record{sec, sub, entry} {
		must(s.Queue(ctx, record.Kind, record.Key, "en", record.Revision))
		job, e := s.claim(ctx)
		must(e)
		plan, e := NewPlan(job.Source)
		must(e)
		must(s.finish(ctx, job, plan, plan.Chunk(0), news.Result{}, nil))
		states, e := s.Translations(ctx, record.Kind, record.Key)
		must(e)
		if states[0].Status != "ready" {
			t.Fatal("metadata translation missing", record.Kind)
		}
	}
	cover := Record{Kind: "document", Title: "Cover", Body: `<img src="https://media.derzhavnaya.spb.ru/library/` + strings.Repeat("a", 64) + `.png">`, Published: true}
	must(s.Save(ctx, &cover))
	if !errors.Is(s.Queue(ctx, "document", cover.Key, "en", cover.Revision), ErrNoText) {
		t.Fatal("image-only book queued")
	}
	stale := doc
	doc.Title = "Updated article"
	must(s.Save(ctx, &doc))
	if !errors.Is(s.Save(ctx, &stale), ErrConflict) {
		t.Fatal("stale update accepted")
	}
	must(s.Queue(ctx, "document", doc.Key, "en", doc.Revision))
	j, err := s.claim(ctx)
	must(err)
	p, err := NewPlan(j.Source)
	must(err)
	must(s.finish(ctx, j, p, p.Chunk(0), news.Result{Model: "fixture"}, nil))
	translated, err := q.GetLibraryDocument(ctx, db.GetLibraryDocumentParams{Code: doc.Key, Locale: "en"})
	must(err)
	if translated.ContentLang != "en" || !strings.Contains(translated.Body, "2026") {
		t.Fatal("translation missing")
	}
	doc.Published = false
	must(s.Save(ctx, &doc))
	_, err = q.GetLibraryDocument(ctx, db.GetLibraryDocumentParams{Code: doc.Key, Locale: "en"})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("hidden document visible", err)
	}
	doc.Published = true
	must(s.Save(ctx, &doc))
	sub.Published = false
	must(s.Save(ctx, &sub))
	_, err = q.GetLibraryDocument(ctx, db.GetLibraryDocumentParams{Code: doc.Key, Locale: "ru"})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("hidden parent exposes document")
	}
	sub.Published = true
	must(s.Save(ctx, &sub))
	rows, err := q.ListLibraryEntries(ctx, db.ListLibraryEntriesParams{Locale: "ru", SectionID: int32(ID(sec.Key)), PageLimit: 50})
	must(err)
	if len(rows) != 1 {
		t.Fatal("catalogue missing reference")
	}
	must(s.Queue(ctx, "document", doc.Key, "fr", doc.Revision))
	j, err = s.claim(ctx)
	must(err)
	doc.Body = "<p>Changed body 2027.</p>"
	must(s.Save(ctx, &doc))
	p, err = NewPlan(j.Source)
	must(err)
	must(s.finish(ctx, j, p, p.Chunk(0), news.Result{}, nil))
	translated, err = q.GetLibraryDocument(ctx, db.GetLibraryDocumentParams{Code: doc.Key, Locale: "en"})
	must(err)
	if translated.ContentLang != "ru" || !strings.Contains(translated.Body, "2027") {
		t.Fatal("stale translation visible")
	}
	if !errors.Is(s.Delete(ctx, "section", sec.Key, sec.Revision), ErrNotEmpty) {
		t.Fatal("nonempty parent deleted")
	}
	must(s.Delete(ctx, "entry", entry.Key, entry.Revision))
	if _, err = s.Get(ctx, "document", doc.Key); err != nil {
		t.Fatal("entry deletion removed article")
	}
	must(s.Delete(ctx, "subsection", sub.Key, sub.Revision))
	must(s.Delete(ctx, "section", sec.Key, sec.Revision))
	// A failed chunk keeps previous progress; cancellation invalidates the lease.
	doc.Body = "<p>" + strings.Repeat("Длинный текст. ", 1200) + "</p>"
	must(s.Save(ctx, &doc))
	must(s.Queue(ctx, "document", doc.Key, "en", doc.Revision))
	j, err = s.claim(ctx)
	must(err)
	p, err = NewPlan(j.Source)
	must(err)
	chunk := p.Chunk(0)
	must(s.finish(ctx, j, p, chunk, news.Result{}, nil))
	j, err = s.claim(ctx)
	must(err)
	if len(j.Translated) != len(chunk) {
		t.Fatal("progress not persisted")
	}
	must(s.finish(ctx, j, p, nil, news.Result{}, errors.New("fixture failure")))
	must(s.Queue(ctx, "document", doc.Key, "en", doc.Revision))
	j, err = s.claim(ctx)
	must(err)
	if len(j.Translated) != len(chunk) {
		t.Fatal("retry restarted completed chunks")
	}
	must(s.Cancel(ctx, "document", doc.Key, "en"))
	must(s.finish(ctx, j, p, p.Chunk(len(j.Translated)), news.Result{}, nil))
	states, err := s.Translations(ctx, "document", doc.Key)
	must(err)
	if states[0].Status != "cancelled" {
		t.Fatal("cancel lost")
	}
	must(goose.DownTo(conn, "migrations", 38))
	must(goose.UpTo(conn, "migrations", 39))
}
