package accounts

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrForbidden       = errors.New("account access denied")
	ErrConflict        = errors.New("account changed")
	ErrLastAdmin       = errors.New("last active administrator")
	ErrDuplicate       = errors.New("email already exists")
	ErrPassword        = errors.New("invalid new password")
	ErrCurrentPassword = errors.New("incorrect current password")
	ErrInvalid         = errors.New("invalid account details")
)

type User struct {
	ID, Email, Name, Role string
	Active, MustChange    bool
	Revision              int64
}
type Store struct{ Pool *pgxpool.Pool }

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }

const columns = `id::text,email,COALESCE(full_name,''),role,is_active,must_change_password,revision`

func scan(row pgx.Row) (User, error) {
	var u User
	e := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Active, &u.MustChange, &u.Revision)
	return u, e
}
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func (u *User) Validate() error {
	u.Email = NormalizeEmail(u.Email)
	u.Name = strings.TrimSpace(u.Name)
	a, e := mail.ParseAddress(u.Email)
	if e != nil || a.Address != u.Email || len(u.Email) > 254 || !utf8.ValidString(u.Name) || strings.ContainsRune(u.Name, 0) || utf8.RuneCountInString(u.Name) > 120 || (u.Role != "admin" && u.Role != "guest") {
		return ErrInvalid
	}
	return nil
}
func ValidPassword(p string) bool {
	return utf8.ValidString(p) && !strings.ContainsRune(p, 0) && utf8.RuneCountInString(p) >= 12 && len(p) <= 72
}
func (s *Store) List(ctx context.Context, search string, offset int) ([]User, error) {
	rows, e := s.Pool.Query(ctx, `SELECT `+columns+` FROM web.users WHERE $1='' OR email ILIKE '%'||$1||'%' OR full_name ILIKE '%'||$1||'%' ORDER BY lower(email),id LIMIT 31 OFFSET $2`, search, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		u, e := scan(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
func (s *Store) Get(ctx context.Context, id string) (User, error) {
	return scan(s.Pool.QueryRow(ctx, `SELECT `+columns+` FROM web.users WHERE id=$1::uuid`, id))
}

// All account mutations share a short transaction lock. This serializes the
// last-admin invariant, session revocation and rechecking the acting user.
func (s *Store) begin(ctx context.Context, actor, session string, admin bool) (pgx.Tx, error) {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	_, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431905)`)
	if e != nil {
		tx.Rollback(ctx)
		return nil, e
	}
	var allowed bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM web.users u JOIN web.sessions s ON s.user_id=u.id WHERE u.id=$1::uuid AND s.id=$2 AND s.expires_at>now() AND u.is_active AND (NOT $3 OR (u.role='admin' AND NOT u.must_change_password)))`, actor, session, admin).Scan(&allowed)
	if e != nil || !allowed {
		tx.Rollback(ctx)
		if e != nil {
			return nil, e
		}
		return nil, ErrForbidden
	}
	return tx, nil
}
func duplicate(e error) error {
	var pg *pgconn.PgError
	if errors.As(e, &pg) && pg.Code == "23505" {
		return ErrDuplicate
	}
	return e
}
func (s *Store) Create(ctx context.Context, actor, session string, u User, password string) (string, error) {
	if e := u.Validate(); e != nil {
		return "", e
	}
	if !ValidPassword(password) {
		return "", ErrPassword
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return "", e
	}
	tx, e := s.begin(ctx, actor, session, true)
	if e != nil {
		return "", e
	}
	defer tx.Rollback(ctx)
	var id string
	e = tx.QueryRow(ctx, `INSERT INTO web.users(email,password,full_name,role,must_change_password) VALUES($1,$2,$3,$4,true) RETURNING id::text`, u.Email, string(hash), u.Name, u.Role).Scan(&id)
	if e != nil {
		return "", duplicate(e)
	}
	return id, tx.Commit(ctx)
}
func (s *Store) Update(ctx context.Context, actor, session string, u User) error {
	if e := u.Validate(); e != nil {
		return e
	}
	tx, e := s.begin(ctx, actor, session, true)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	old, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM web.users WHERE id=$1::uuid FOR UPDATE`, u.ID))
	if e != nil {
		return e
	}
	if old.Revision != u.Revision {
		return ErrConflict
	}
	if old.Active && old.Role == "admin" && (!u.Active || u.Role != "admin") {
		var count int
		e = tx.QueryRow(ctx, `SELECT count(*) FROM web.users WHERE is_active AND role='admin'`).Scan(&count)
		if e != nil {
			return e
		}
		if count <= 1 {
			return ErrLastAdmin
		}
	}
	_, e = tx.Exec(ctx, `UPDATE web.users SET email=$2,full_name=$3,role=$4,is_active=$5,revision=revision+1 WHERE id=$1::uuid`, u.ID, u.Email, u.Name, u.Role, u.Active)
	if e != nil {
		return duplicate(e)
	}
	if u.Role != old.Role || u.Active != old.Active || u.Email != old.Email {
		_, e = tx.Exec(ctx, `DELETE FROM web.sessions WHERE user_id=$1::uuid`, u.ID)
		if e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
func (s *Store) ChangePassword(ctx context.Context, actor, session, current, next string) error {
	if !ValidPassword(next) || next == current {
		return ErrPassword
	}
	// Avoid holding the account lock during bcrypt work, then compare the original
	// hash again under lock so concurrent password changes cannot overwrite it.
	var previous string
	e := s.Pool.QueryRow(ctx, `SELECT password FROM web.users WHERE id=$1::uuid AND is_active`, actor).Scan(&previous)
	if e != nil {
		return ErrForbidden
	}
	if bcrypt.CompareHashAndPassword([]byte(previous), []byte(current)) != nil {
		return ErrCurrentPassword
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	tx, e := s.begin(ctx, actor, session, false)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	tag, e := tx.Exec(ctx, `UPDATE web.users SET password=$2,must_change_password=false,revision=revision+1 WHERE id=$1::uuid AND password=$3 AND is_active`, actor, string(hash), previous)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrConflict
	}
	_, e = tx.Exec(ctx, `DELETE FROM web.sessions WHERE user_id=$1::uuid`, actor)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
