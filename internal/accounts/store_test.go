package accounts

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/schema"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"
)

func TestAccountValidation(t *testing.T) {
	for _, p := range []string{"short", "12345678901", strings.Repeat("a", 73), strings.Repeat("я", 37), "long-password\x00", "long-password\xff"} {
		if ValidPassword(p) {
			t.Error("accepted invalid password")
		}
	}
	for _, p := range []string{"a long passphrase", strings.Repeat("я", 36), strings.Repeat("a", 72)} {
		if !ValidPassword(p) {
			t.Error("rejected valid passphrase")
		}
	}
	u := User{Email: " Test@Example.org ", Name: " Name ", Role: "admin"}
	if e := u.Validate(); e != nil || u.Email != "test@example.org" || u.Name != "Name" {
		t.Fatal(u, e)
	}
	for _, u := range []User{{Email: "Display <a@b.ru>", Role: "guest"}, {Email: "a@b.ru", Role: "owner"}, {Email: "a@b.ru", Role: "admin", Name: strings.Repeat("я", 121)}} {
		if u.Validate() == nil {
			t.Fatal("invalid account accepted")
		}
	}
}

// The full migration chain and mutations run only against this explicitly named
// disposable database. No application credentials or production accounts used.
func TestAccountsIntegration(t *testing.T) {
	dsn := os.Getenv("ACCOUNTS_TEST_DSN")
	if dsn == "" {
		t.Skip("ACCOUNTS_TEST_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "accounts_test" {
		t.Fatal("requires isolated accounts_test")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, e := sql.Open("pgx", dsn)
	must(e)
	defer conn.Close()
	_, e = conn.ExecContext(ctx, `DROP SCHEMA IF EXISTS web CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public`)
	must(e)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 34))
	oldPassword := "old test password"
	hash, e := bcrypt.GenerateFromPassword([]byte(oldPassword), bcrypt.DefaultCost)
	must(e)
	var actor string
	must(conn.QueryRowContext(ctx, `INSERT INTO web.users(email,password,role,full_name) VALUES('Admin@Example.org',$1,'admin','Original admin') RETURNING id::text`, string(hash)).Scan(&actor))
	_, e = conn.ExecContext(ctx, `INSERT INTO web.sessions(id,user_id,expires_at) VALUES('admin-session',$1,now()+interval '1 hour')`, actor)
	must(e)
	must(goose.UpTo(conn, "migrations", 35))
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	must(e)
	defer pool.Close()
	s := NewStore(pool)
	q := db.New(pool)
	original, e := q.GetUserBySessionID(ctx, "admin-session")
	must(e)
	if original.Password != string(hash) || original.MustChangePassword || !original.IsActive || original.Revision != 1 {
		t.Fatal("migration changed existing account")
	}
	found, e := q.GetUserByEmail(ctx, " admin@EXAMPLE.org ")
	must(e)
	if found.ID != original.ID {
		t.Fatal("normalized login failed")
	}
	u, e := s.Get(ctx, actor)
	must(e)
	u.Active = false
	if e = s.Update(ctx, actor, "admin-session", u); !errors.Is(e, ErrLastAdmin) {
		t.Fatal("last admin disabled", e)
	}
	u.Active = true
	u.Role = "guest"
	if e = s.Update(ctx, actor, "admin-session", u); !errors.Is(e, ErrLastAdmin) {
		t.Fatal("last admin demoted", e)
	}
	create := func(email, role string) string {
		t.Helper()
		id, e := s.Create(ctx, actor, "admin-session", User{Email: email, Role: role}, "initial password")
		must(e)
		return id
	}
	second := create("second@example.org", "admin")
	guest := create("guest@example.org", "guest")
	if _, e = s.Create(ctx, actor, "admin-session", User{Email: "ADMIN@example.ORG", Role: "admin"}, "initial password"); !errors.Is(e, ErrDuplicate) {
		t.Fatal("duplicate accepted", e)
	}
	secondUser, e := s.Get(ctx, second)
	must(e)
	if !secondUser.MustChange {
		t.Fatal("initial password not flagged")
	}
	session := func(email, id string) db.WebUser {
		t.Helper()
		u, e := q.GetUserByEmail(ctx, email)
		must(e)
		_, e = q.CreateSession(ctx, db.CreateSessionParams{ID: id, UserID: u.ID, ExpiresAt: time.Now().Add(time.Hour), ExpectedPassword: u.Password, ExpectedRevision: u.Revision})
		must(e)
		return u
	}
	secondDB := session("second@example.org", "second-session")
	if _, e = s.Create(ctx, second, "second-session", User{Email: "forbidden@example.org", Role: "admin"}, "initial password"); !errors.Is(e, ErrForbidden) {
		t.Fatal("initial password bypass", e)
	}
	guestDB := session("guest@example.org", "guest-session")
	if e = s.Update(ctx, guest, "guest-session", secondUser); !errors.Is(e, ErrForbidden) {
		t.Fatal("guest changed another account", e)
	}
	if e = s.ChangePassword(ctx, guest, "guest-session", "wrong password", "personal new password"); !errors.Is(e, ErrCurrentPassword) {
		t.Fatal("wrong password accepted", e)
	}
	must(s.ChangePassword(ctx, guest, "guest-session", "initial password", "personal new password"))
	if _, e = q.GetUserBySessionID(ctx, "guest-session"); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("old session survived", e)
	}
	changed, e := q.GetUserByEmail(ctx, "guest@example.org")
	must(e)
	if changed.MustChangePassword || bcrypt.CompareHashAndPassword([]byte(changed.Password), []byte("personal new password")) != nil {
		t.Fatal("password not saved")
	}
	_, e = q.CreateSession(ctx, db.CreateSessionParams{ID: "stale-login", UserID: guestDB.ID, ExpectedPassword: guestDB.Password, ExpectedRevision: guestDB.Revision, ExpiresAt: time.Now().Add(time.Hour)})
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("stale login after password change", e)
	}
	session("guest@example.org", "guest-second-session")
	gu, e := s.Get(ctx, guest)
	must(e)
	stale := gu
	gu.Role = "admin"
	must(s.Update(ctx, actor, "admin-session", gu))
	if _, e = q.GetUserBySessionID(ctx, "guest-second-session"); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("role change kept session", e)
	}
	if e = s.Update(ctx, actor, "admin-session", stale); !errors.Is(e, ErrConflict) {
		t.Fatal("stale form overwrote user", e)
	}
	gu, e = s.Get(ctx, guest)
	must(e)
	gu.Email = "SECOND@EXAMPLE.ORG"
	if e = s.Update(ctx, actor, "admin-session", gu); !errors.Is(e, ErrDuplicate) {
		t.Fatal("duplicate edit accepted", e)
	}
	gu.Email = "renamed@example.org"
	gu.Active = false
	must(s.Update(ctx, actor, "admin-session", gu))
	if _, e = q.GetUserByEmail(ctx, gu.Email); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("disabled user can log in", e)
	}
	_, e = q.CreateSession(ctx, db.CreateSessionParams{ID: "disabled-login", UserID: changed.ID, ExpectedPassword: changed.Password, ExpectedRevision: changed.Revision, ExpiresAt: time.Now().Add(time.Hour)})
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("disabled session created", e)
	}
	// Rechecking actor sessions in the transaction prevents a request authenticated
	// before revocation from performing a later account mutation.
	if _, e = s.Create(ctx, guest, "guest-second-session", User{Email: "attack@example.org", Role: "admin"}, "initial password"); !errors.Is(e, ErrForbidden) {
		t.Fatal("revoked actor allowed", e)
	}
	must(s.ChangePassword(ctx, second, "second-session", "initial password", "second personal password"))
	secondDB = session("second@example.org", "second-personal-session")
	// A login that already checked a hash must not create a usable session while
	// a concurrent account update is revoking sessions.
	tx, e := pool.Begin(ctx)
	must(e)
	_, e = tx.Exec(ctx, `UPDATE web.users SET revision=revision+1 WHERE id=$1`, secondDB.ID)
	must(e)
	done := make(chan error, 1)
	go func() {
		_, e := q.CreateSession(ctx, db.CreateSessionParams{ID: "racing-login", UserID: secondDB.ID, ExpectedPassword: secondDB.Password, ExpectedRevision: secondDB.Revision, ExpiresAt: time.Now().Add(time.Hour)})
		done <- e
	}()
	must(tx.Commit(ctx))
	if e = <-done; !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("racing login accepted stale revision", e)
	}
	// Two remaining admins concurrently demoting themselves cannot remove both.
	a, e := s.Get(ctx, actor)
	must(e)
	b, e := s.Get(ctx, second)
	must(e)
	a.Role = "guest"
	b.Role = "guest"
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; results <- s.Update(ctx, actor, "admin-session", a) }()
	go func() { <-start; results <- s.Update(ctx, second, "second-personal-session", b) }()
	close(start)
	success, rejected := 0, 0
	for i := 0; i < 2; i++ {
		e := <-results
		if e == nil {
			success++
		} else if errors.Is(e, ErrLastAdmin) {
			rejected++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || rejected != 1 {
		t.Fatalf("concurrent demotions: success=%d rejected=%d", success, rejected)
	}
	var count int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.users WHERE role='admin' AND is_active`).Scan(&count))
	if count != 1 {
		t.Fatal("lost last admin")
	}
	must(goose.DownTo(conn, "migrations", 34))
	var accountsCount int
	must(conn.QueryRowContext(ctx, `SELECT count(*) FROM web.users`).Scan(&accountsCount))
	if accountsCount != 3 {
		t.Fatal("rollback removed accounts")
	}
	must(goose.UpTo(conn, "migrations", 35))
	// Restarting with stale bootstrap credentials must never recreate an account
	// after the administrator renamed its email in the management interface.
	must(q.CreateAdminIfNotExist(ctx, db.CreateAdminIfNotExistParams{Email: "stale-bootstrap@example.org", Password: string(hash)}))
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.users`).Scan(&accountsCount))
	if accountsCount != 3 {
		t.Fatal("bootstrap recreated an account")
	}
	tx, e = pool.Begin(ctx)
	must(e)
	defer tx.Rollback(ctx)
	_, e = tx.Exec(ctx, `DELETE FROM web.users`)
	must(e)
	seed := q.WithTx(tx)
	must(seed.CreateAdminIfNotExist(ctx, db.CreateAdminIfNotExistParams{Email: "initial@example.org", Password: string(hash)}))
	must(seed.CreateAdminIfNotExist(ctx, db.CreateAdminIfNotExistParams{Email: "changed-config@example.org", Password: string(hash)}))
	must(tx.QueryRow(ctx, `SELECT count(*) FROM web.users WHERE role='admin'`).Scan(&count))
	if count != 1 {
		t.Fatal("bootstrap must initialize exactly one account")
	}
}
