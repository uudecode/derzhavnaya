package schedule

import (
	schemaFiles "Derzhavnaya/schema"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
)

// Explicit opt-in and dedicated DB name: never run against the website database.
func TestPostgresSchedule(t *testing.T) {
	dsn := os.Getenv("SCHEDULE_TEST_DSN")
	if dsn == "" {
		t.Skip("SCHEDULE_TEST_DSN is not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ConnConfig.Database != "schedule_test" {
		t.Fatal("requires isolated schedule_test database")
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
	_, e = p.Exec(ctx, `DROP SCHEMA IF EXISTS web CASCADE; CREATE SCHEMA web; CREATE TABLE web.users(id uuid primary key); CREATE TABLE web.menu_item(position smallint,icon text,label text,url text,role text); CREATE TABLE web.translation(key text,lang text,value text,UNIQUE(key,lang)); INSERT INTO web.users VALUES('00000000-0000-0000-0000-000000000001')`)
	must(e)
	migration, e := schemaFiles.MigrationsFS.ReadFile("migrations/00027_schedule.sql")
	must(e)
	_, e = p.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0])
	must(e)
	s := NewStore(p)
	actor := "00000000-0000-0000-0000-000000000001"
	docs, e := s.List(ctx, "2026-12-01", "2027-01-01", false)
	must(e)
	if len(docs) != 1 || docs[0].Hash != docs[0].Source().Hash() || docs[0].Localized("en").Lang != "en" {
		t.Fatal("seed/hash/translations", docs)
	}
	d := Document{Kind: "day", Date: "2026-12-20", Title: "Воскресенье", Services: []Service{{"09:00", "Литургия"}}}
	must(s.Save(ctx, &d, actor))
	old := d
	j, e := s.Claim(ctx)
	must(e)
	if j.ID != d.ID {
		t.Fatal(j)
	}
	// Another replica must claim the other locale, never the same leased job.
	other, e := s.Claim(ctx)
	must(e)
	if other.Locale == j.Locale {
		t.Fatal("job claimed twice")
	}
	_, e = s.Claim(ctx)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("claimed working job", e)
	}
	d.Title = "Литургии не будет"
	must(s.Save(ctx, &d, actor))
	if e = s.Save(ctx, &old, actor); !errors.Is(e, ErrConflict) {
		t.Fatal("stale editor accepted", e)
	}
	must(s.Finish(ctx, j, Result{Text: Text{Title: "Stale", Services: []string{"Liturgy"}}, Model: Model}, nil))
	current, e := s.Get(ctx, d.ID)
	must(e)
	if current.Localized(j.Locale).Lang != "ru" {
		t.Fatal("stale translation published")
	}
	// Current source completes successfully and cannot change the service time.
	j, e = s.Claim(ctx)
	must(e)
	must(s.Finish(ctx, j, Result{Text: Text{Title: "No Liturgy", Services: []string{"Liturgy"}}, Model: Model}, nil))
	current, e = s.Get(ctx, d.ID)
	must(e)
	if current.Localized(j.Locale).Lang != j.Locale || current.Localized(j.Locale).Services[0].Time != "09:00" {
		t.Fatal("current translation missing")
	}
	d.Services[0].Time = "10:00"
	must(s.Save(ctx, &d, actor))
	current, e = s.Get(ctx, d.ID)
	must(e)
	if current.Localized(j.Locale).Lang != j.Locale {
		t.Fatal("time edit unnecessarily retranslates")
	}
	docs, e = s.List(ctx, "2026-12-01", "2027-01-01", false)
	must(e)
	if len(docs) != 1 {
		t.Fatal("draft leaked")
	}
	d.Published = true
	must(s.Save(ctx, &d, actor))
	docs, e = s.List(ctx, "2026-12-01", "2027-01-01", false)
	must(e)
	if len(docs) != 2 {
		t.Fatal("published day missing")
	}
	must(s.CopyWeek(ctx, "2026-12-20", "2026-12-27", actor))
	docs, e = s.List(ctx, "2026-12-27", "2027-01-03", true)
	must(e)
	if len(docs) != 2 || docs[1].Published {
		t.Fatal("copy must be draft", docs)
	}
	if e = s.CopyWeek(ctx, "2026-12-20", "2026-12-27", actor); !IsDuplicate(e) {
		t.Fatal("copy overwrote dates", e)
	}
	// Retry exhausted tasks and recover leases after a process restart.
	_, e = p.Exec(ctx, `UPDATE web.schedule_translation SET status='error',attempts=3 WHERE document_id=$1 AND locale<>$2`, d.ID, j.Locale)
	must(e)
	must(s.Retry(ctx, d.ID))
	_, e = p.Exec(ctx, `UPDATE web.schedule_translation SET status='working',lease_until=now()-interval '1 minute' WHERE document_id=$1 AND locale<>$2`, d.ID, j.Locale)
	must(e)
	_, e = s.Claim(ctx)
	must(e)
	must(s.Delete(ctx, d.ID, d.Revision))
	var count int
	must(p.QueryRow(ctx, `SELECT count(*) FROM web.schedule_translation WHERE document_id=$1`, d.ID).Scan(&count))
	if count != 0 {
		t.Fatal("orphan jobs")
	}
	// Leave a disposable fixture for visual/local smoke tests.
}
