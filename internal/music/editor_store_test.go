package music

import (
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"strings"
	"testing"
)

func TestMusicEditorStore(t *testing.T) {
	dsn := os.Getenv("MUSIC_EDITOR_TEST_DSN")
	if dsn == "" {
		t.Skip("MUSIC_EDITOR_TEST_DSN not set")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "music_editor_test" {
		t.Fatal("requires isolated music_editor_test")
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
	_, err = conn.Exec(`DROP SCHEMA IF EXISTS web CASCADE;DROP SCHEMA public CASCADE;CREATE SCHEMA public`)
	must(err)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 37))
	checksum := func() string {
		var v string
		must(conn.QueryRow(`SELECT md5((SELECT string_agg((to_jsonb(s)-ARRAY['published','revision'])::text,'' ORDER BY id) FROM web.music_section s)||(SELECT string_agg((to_jsonb(s)-ARRAY['published','revision','body_translations'])::text,'' ORDER BY id) FROM web.music_subsection s)||(SELECT string_agg((to_jsonb(i)-ARRAY['published','revision','audio'])::text,'' ORDER BY id) FROM web.music_item i))`).Scan(&v))
		return v
	}
	before := checksum()
	must(goose.UpTo(conn, "migrations", 38))
	if checksum() != before {
		t.Fatal("migration changed archive")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	s := NewEditorStore(pool)
	docs, err := s.List(ctx)
	must(err)
	if len(docs) < 50 {
		t.Fatal("archive missing")
	}
	var archive Document
	for _, d := range docs {
		if d.Kind == "item" {
			archive = d
			break
		}
	}
	oldSource := archive.Source()
	oldEN := archive.Titles["en"]
	archive.Position++
	must(s.Save(ctx, &archive))
	loaded, err := s.Get(ctx, "item", archive.ID)
	must(err)
	if loaded.Source() != oldSource || loaded.Titles["en"] != oldEN {
		t.Fatal("metadata changed translations")
	}
	var n int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.music_translation_job`).Scan(&n))
	if n != 0 {
		t.Fatal("archive requeued")
	}
	sec := Document{Kind: "section", Title: "Новые ноты", Published: false}
	must(s.Save(ctx, &sec))
	if sec.ID <= 16 {
		t.Fatal("section identity")
	}
	sub := Document{Kind: "subsection", ParentID: sec.ID, Title: "Молитвы", Body: "<p>Описание</p>", Published: true}
	must(s.Save(ctx, &sub))
	item := Document{Kind: "item", ParentID: sub.ID, Title: "Песнопение", ItemKind: "score", FileURL: "https://media.derzhavnaya.spb.ru/music/test.pdf", Format: "PDF", Pages: json.RawMessage(`[]`), MIDI: json.RawMessage(`[]`), Audio: json.RawMessage(`[]`), Published: true}
	must(s.Save(ctx, &item))
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.music_visible_item WHERE id=$1`, item.ID).Scan(&n))
	if n != 0 {
		t.Fatal("hidden parent exposes item")
	}
	sec.Published = true
	must(s.Save(ctx, &sec))
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.music_visible_item WHERE id=$1`, item.ID).Scan(&n))
	if n != 1 {
		t.Fatal("published item absent")
	}
	if err = s.Delete(ctx, "section", sec.ID, sec.Revision); !errors.Is(err, ErrNotEmpty) {
		t.Fatal("nonempty deletion", err)
	}
	stale := item
	item.Body = "Новое описание"
	must(s.Save(ctx, &item))
	if err = s.Save(ctx, &stale); !errors.Is(err, ErrConflict) {
		t.Fatal("stale save", err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM web.music_translation_job WHERE kind<>'item' OR entity_id<>$1 OR locale<>'en'`, item.ID)
	must(err)
	job, err := s.Claim(ctx)
	must(err)
	must(s.Finish(ctx, job, TranslationResult{Source: Source{Title: "Chant", Body: "New description"}}, nil))
	loaded, err = s.Get(ctx, "item", item.ID)
	must(err)
	if loaded.Titles["en"] != "Chant" || loaded.Bodies["en"] != "New description" {
		t.Fatal("translation not saved")
	}
	item.Title = "Другое песнопение"
	must(s.Save(ctx, &item))
	job, err = s.Claim(ctx)
	must(err)
	item.Title = "Новейшее песнопение"
	must(s.Save(ctx, &item))
	must(s.Finish(ctx, job, TranslationResult{Source: Source{Title: "STALE"}}, nil))
	loaded, err = s.Get(ctx, "item", item.ID)
	must(err)
	if strings.Contains(loaded.Titles["en"], "STALE") {
		t.Fatal("stale translation saved")
	}
	must(s.Delete(ctx, "item", item.ID, item.Revision))
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.music_translation_job WHERE kind='item' AND entity_id=$1`, item.ID).Scan(&n))
	if n != 0 {
		t.Fatal("deleted item job remains")
	}
	must(s.Delete(ctx, "subsection", sub.ID, sub.Revision))
	must(s.Delete(ctx, "section", sec.ID, sec.Revision))
	must(goose.DownTo(conn, "migrations", 37))
	must(goose.UpTo(conn, "migrations", 38))
}
