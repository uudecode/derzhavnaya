package library

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/news"
	"Derzhavnaya/schema"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

func TestInformationEditorStore(t *testing.T) {
	dsn := os.Getenv("INFORMATION_EDITOR_TEST_DSN")
	if dsn == "" {
		t.Skip("INFORMATION_EDITOR_TEST_DSN not set")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "information_editor_test" {
		t.Fatal("requires isolated information_editor_test")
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
	must(goose.UpTo(conn, "migrations", 39))
	checksum := func() string {
		var v string
		must(conn.QueryRow(`SELECT md5((SELECT string_agg((to_jsonb(p)-'revision')::text,'' ORDER BY path) FROM web.information_page p)||(SELECT string_agg(to_jsonb(t)::text,'' ORDER BY page_path,locale) FROM web.information_page_translation t))`).Scan(&v))
		return v
	}
	before := checksum()
	must(goose.UpTo(conn, "migrations", 40))
	if checksum() != before {
		t.Fatal("migration changed information archive")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	s := NewStore(pool)
	q := db.New(pool)
	for _, kind := range []string{"section", "subsection", "entry", "document"} {
		_, err = s.List(ctx, kind, "", 0, 10)
		must(err) // In particular, documents have no sort_order column.
	}
	pages, err := s.List(ctx, "information", "", 0, 1000)
	must(err)
	if len(pages) < 20 {
		t.Fatal("archive fixture incomplete", len(pages))
	}
	for _, entry := range pages {
		original, err := s.Get(ctx, "information", entry.Key)
		must(err)
		edited := original
		edited.Body += "<p>Дополнение редактора.</p>"
		must(edited.Validate())
		if Plain(edited.Body) != Plain(original.Body)+" Дополнение редактора." {
			t.Fatal("cleaning edited page lost original text", entry.Key)
		}
		saved := original
		must(s.Save(ctx, &saved))
		current, err := s.Get(ctx, "information", entry.Key)
		must(err)
		if current.Body != original.Body || current.Title != original.Title {
			t.Fatal("saving untouched page lost content", entry.Key)
		}
		for _, lang := range []string{"en", "fr"} {
			public, err := q.GetInformationPage(ctx, db.GetInformationPageParams{Path: entry.Key, Locale: lang})
			must(err)
			if public.ContentLang != lang {
				t.Fatal("unchanged translation lost", entry.Key, lang)
			}
		}
	}
	if checksum() != before {
		t.Fatal("saving original forms changed content, provenance or translations")
	}
	var jobs int
	must(pool.QueryRow(ctx, "SELECT count(*) FROM web.library_translation_job").Scan(&jobs))
	if jobs != 0 {
		t.Fatal("save automatically queued paid translation")
	}
	d, err := s.Get(ctx, "information", "/contacts")
	must(err)
	must(s.Queue(ctx, "information", d.Key, "en", d.Revision))
	oldJob, err := s.claim(ctx)
	must(err)
	oldPlan, err := NewPlan(oldJob.Source)
	must(err)
	stale := d
	d.Title = "Контакты прихода"
	d.Body = `<h2 id="details">Реквизиты 2026</h2><table><tr><td>R123456789012</td></tr></table><p><a href="mailto:mail@derzhavnaya.spb.ru">mail@derzhavnaya.spb.ru</a></p><script>alert(1)</script>`
	must(s.Save(ctx, &d))
	if strings.Contains(d.Body, "script") || !strings.Contains(d.Body, "R123456789012") {
		t.Fatal("unsafe content or lost wallet")
	}
	if !errors.Is(s.Save(ctx, &stale), ErrConflict) {
		t.Fatal("stale form overwrote page")
	}
	public, err := q.GetInformationPage(ctx, db.GetInformationPageParams{Path: d.Key, Locale: "en"})
	must(err)
	if public.ContentLang != "ru" || public.Title != d.Title {
		t.Fatal("stale translation still visible")
	}
	must(s.finish(ctx, oldJob, oldPlan, oldPlan.Chunk(0), news.Result{}, nil))
	public, err = q.GetInformationPage(ctx, db.GetInformationPageParams{Path: d.Key, Locale: "en"})
	must(err)
	if public.ContentLang != "ru" {
		t.Fatal("stale worker published superseded translation")
	}
	if !errors.Is(s.Queue(ctx, "information", d.Key, "en", stale.Revision), ErrConflict) {
		t.Fatal("stale paid request accepted")
	}
	must(s.Queue(ctx, "information", d.Key, "en", d.Revision))
	j, err := s.claim(ctx)
	must(err)
	p, err := NewPlan(j.Source)
	must(err)
	must(s.finish(ctx, j, p, p.Fragments, news.Result{}, nil))
	public, err = q.GetInformationPage(ctx, db.GetInformationPageParams{Path: d.Key, Locale: "en"})
	must(err)
	if public.ContentLang != "en" || !strings.Contains(public.Body, "R123456789012") || !strings.Contains(public.Body, `id="details"`) {
		t.Fatal("translation/hash/structure not stored", public)
	}
	if err = s.Delete(ctx, "information", d.Key, d.Revision); err == nil {
		t.Fatal("fixed page deleted")
	}
	invalid := d
	invalid.Key = "/invented-route"
	if !errors.Is(s.Save(ctx, &invalid), ErrConflict) {
		t.Fatal("unsupported route created")
	}
	invalid = d
	invalid.Body = "<script>bad()</script>"
	if err = s.Save(ctx, &invalid); err == nil {
		t.Fatal("empty cleaned page accepted")
	}
	before = checksum()
	must(goose.DownTo(conn, "migrations", 39))
	if checksum() != before {
		t.Fatal("rollback lost content")
	}
	must(goose.UpTo(conn, "migrations", 40))
	if checksum() != before {
		t.Fatal("upgrade lost content")
	}
}
