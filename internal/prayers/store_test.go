package prayers

import (
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"testing"
)

func TestPrayerStore(t *testing.T) {
	dsn := os.Getenv("PRAYER_EDITOR_TEST_DSN")
	if dsn == "" {
		t.Skip("PRAYER_EDITOR_TEST_DSN not set")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Database != "prayer_editor_test" {
		t.Fatal("requires isolated prayer_editor_test")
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
	must(goose.UpTo(conn, "migrations", 36))
	_, err = conn.Exec(`INSERT INTO web.prayer_list VALUES('living','living.txt',repeat('a',64)),('departed','departed.txt',repeat('b',64));INSERT INTO web.prayer_entry VALUES('old','living',3,'name','Татианы');INSERT INTO web.prayer_entry_translation VALUES('old','en','Tatiana'),('old','fr','Tatiana')`)
	must(err)
	must(goose.UpTo(conn, "migrations", 37))
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	s := NewStore(pool)
	old, err := s.Get(ctx, "old")
	must(err)
	if old.Position != 30 || !old.Published || old.EN != "Tatiana" || old.FR != "Tatiana" {
		t.Fatal("migration changed archive", old)
	}
	old.Position = 25
	must(s.Save(ctx, &old))
	if old.EN != "Tatiana" {
		t.Fatal("metadata lost translations")
	}
	stale := old
	old.Text = "Марии"
	old.FR = "Marie"
	must(s.Save(ctx, &old))
	if old.EN != "" || old.FR != "Marie" {
		t.Fatal("stale translation retained", old)
	}
	if err = s.Save(ctx, &stale); !errors.Is(err, ErrConflict) {
		t.Fatal("stale save allowed", err)
	}
	old.Kind = "departed"
	old.Published = false
	must(s.Save(ctx, &old))
	got, err := s.Get(ctx, old.Code)
	must(err)
	if got.Kind != "departed" || got.Published {
		t.Fatal("move/hide failed")
	}
	heading := Entry{Kind: "living", Type: "heading", Text: "Прихожане", Position: 10, Published: true}
	must(s.Save(ctx, &heading))
	name := Entry{Kind: "living", Type: "name", Text: "Анны", Position: 20, Published: true}
	must(s.Save(ctx, &name))
	if err = s.Delete(ctx, heading.Code, heading.Revision); !errors.Is(err, ErrHeading) {
		t.Fatal("heading deletion changed grouping", err)
	}
	heading.Position = 50
	if err = s.Save(ctx, &heading); !errors.Is(err, ErrHeading) {
		t.Fatal("heading moved without members", err)
	}
	heading.Position = 10
	heading.Published = false
	must(s.Save(ctx, &heading))
	if err = s.Delete(ctx, name.Code, name.Revision+1); !errors.Is(err, ErrConflict) {
		t.Fatal("stale delete allowed", err)
	}
	must(s.Delete(ctx, name.Code, name.Revision))
	must(s.Delete(ctx, heading.Code, heading.Revision))
	must(s.Delete(ctx, old.Code, old.Revision))
	rows, err := s.List(ctx, "departed")
	must(err)
	if len(rows) != 0 {
		t.Fatal("delete failed")
	}
	must(goose.DownTo(conn, "migrations", 36))
	must(goose.UpTo(conn, "migrations", 37))
}
