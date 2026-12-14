package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"Derzhavnaya/schema"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestRelicsMigration(t *testing.T) {
	dsn := os.Getenv("RELICS_MIGRATION_DSN")
	if dsn == "" {
		t.Skip("RELICS_MIGRATION_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "relics_migration_test" {
		t.Fatal("requires isolated relics_migration_test")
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
	must(goose.UpTo(conn, "migrations", 29))
	checksum := func() string {
		var s string
		must(conn.QueryRow(`SELECT md5(string_agg(to_jsonb(p)::text,'' ORDER BY path)) FROM web.information_page p WHERE section<>'relics'`).Scan(&s))
		return s
	}
	before := checksum()
	verify := func() {
		var raw []byte
		must(conn.QueryRowContext(context.Background(), `SELECT json_build_object('pages',(SELECT json_agg(p ORDER BY path) FROM web.information_page p WHERE section='relics'),'translations',(SELECT json_agg(t ORDER BY page_path,locale) FROM web.information_page_translation t WHERE page_path LIKE '/relics%'))`).Scan(&raw))
		var actual map[string][]map[string]any
		must(json.Unmarshal(raw, &actual))
		for key, file := range map[string]string{"pages": "catalogue.json", "translations": "localized.json"} {
			expected := map[string]json.RawMessage{}
			b, e := os.ReadFile("../../../data/information/relics/" + file)
			must(e)
			must(json.Unmarshal(b, &expected))
			var rows []map[string]any
			must(json.Unmarshal(expected[key], &rows))
			if len(rows) != len(actual[key]) {
				t.Fatal("wrong row count", key)
			}
			for _, row := range rows {
				found := false
				for _, candidate := range actual[key] {
					if reflect.DeepEqual(row, candidate) {
						found = true
						break
					}
				}
				if !found {
					t.Fatal("database differs from reviewed relics catalogue", row["path"], row["page_path"])
				}
			}
		}
		if checksum() != before {
			t.Fatal("unrelated information pages changed")
		}
		var count int
		must(conn.QueryRow(`SELECT count(*) FROM web.menu_item WHERE url='/relics'`).Scan(&count))
		if count != 1 {
			t.Fatal("menu changed")
		}
	}
	must(goose.Up(conn, "migrations"))
	must(goose.Up(conn, "migrations"))
	verify()
	must(goose.Down(conn, "migrations"))
	if checksum() != before {
		t.Fatal("down changed unrelated pages")
	}
	must(goose.Up(conn, "migrations"))
	verify()
}
