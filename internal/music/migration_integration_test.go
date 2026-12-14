package music

import (
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"reflect"
	"testing"
)

func TestMusicMigration(t *testing.T) {
	dsn := os.Getenv("MUSIC_MIGRATION_DSN")
	if dsn == "" {
		t.Skip("MUSIC_MIGRATION_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "music_migration_test" {
		t.Fatal("requires isolated music_migration_test")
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
	must(goose.UpTo(conn, "migrations", 28))
	_, e = conn.Exec(`INSERT INTO public.hram_news(id,data,news) VALUES(1107,'2026-12-14','Archive sentinel')`)
	must(e)
	must(goose.Up(conn, "migrations"))
	must(goose.Up(conn, "migrations"))
	pool, e := pgxpool.New(context.Background(), dsn)
	must(e)
	defer pool.Close()
	actual, e := (Store{Pool: pool}).Load(context.Background())
	must(e)
	raw, e := os.ReadFile("../../data/music/catalogue.json")
	must(e)
	var expected Catalogue
	must(json.Unmarshal(raw, &expected))
	if !reflect.DeepEqual(actual, expected) {
		t.Fatal("database differs from reviewed catalogue")
	}
	var count int
	must(conn.QueryRow(`SELECT count(*) FROM web.menu_item WHERE url='/music'`).Scan(&count))
	if count != 1 {
		t.Fatal("music menu changed")
	}
	var body string
	must(conn.QueryRow(`SELECT news FROM public.hram_news WHERE id=1107`).Scan(&body))
	if body != "Archive sentinel" {
		t.Fatal("unrelated data changed")
	}
	must(goose.Down(conn, "migrations"))
	must(goose.Up(conn, "migrations"))
	restored, e := (Store{Pool: pool}).Load(context.Background())
	must(e)
	if !reflect.DeepEqual(actual, restored) {
		t.Fatal("migration down/up differs")
	}
}
