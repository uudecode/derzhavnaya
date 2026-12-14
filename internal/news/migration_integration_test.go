package news

import (
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"testing"
)

// Exercise the actual historical schema, menu uniqueness and Goose execution,
// not only the smaller isolated CRUD fixture.
func TestFullNewsMigration(t *testing.T) {
	dsn := os.Getenv("NEWS_MIGRATION_DSN")
	if dsn == "" {
		t.Skip("NEWS_MIGRATION_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ConnConfig.Database != "news_migration_test" {
		t.Fatal("requires isolated news_migration_test database")
	}
	conn, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	_, e = conn.Exec(`DROP SCHEMA IF EXISTS web CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public`)
	must(e)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 27))
	_, e = conn.Exec(`INSERT INTO public.hram_news(id,data,news,chapter) VALUES(1107,'2026-01-01','Original archive','ОБЩЕЦЕРКОВНЫЕ'); INSERT INTO web.news_translation VALUES(1107,'en','Original archive','English archive')`)
	must(e)
	must(goose.UpTo(conn, "migrations", 28))
	var count, position int
	must(conn.QueryRow(`SELECT count(*),min(position) FROM web.menu_item WHERE label='menu.item.admin_news'`).Scan(&count, &position))
	if count != 1 || position != 100 {
		t.Fatal("old menu replaced", count, position)
	}
	must(conn.QueryRow(`SELECT count(*) FROM web.translation WHERE key='menu.item.admin_news'`).Scan(&count))
	if count != 3 {
		t.Fatal("menu translations changed")
	}
	var published bool
	var body string
	must(conn.QueryRow(`SELECT published,news FROM public.hram_news WHERE id=1107`).Scan(&published, &body))
	if !published || body != "Original archive" {
		t.Fatal("archive changed")
	}
	var id int
	must(conn.QueryRow(`INSERT INTO public.hram_news(news) VALUES('draft') RETURNING id,published`).Scan(&id, &published))
	if id <= 1107 || published {
		t.Fatal("default/identity", id, published)
	}
	// Running migrations again on startup must do nothing.
	must(goose.Up(conn, "migrations"))
	must(conn.PingContext(context.Background()))
}
