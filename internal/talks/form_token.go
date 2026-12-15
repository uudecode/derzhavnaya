package talks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

// The database key survives restarts and is shared by all replicas. It is
// separate from API credentials and is never sent to a browser.
type FormTokens struct{ key []byte }

func NewFormTokenSigner(key []byte) *FormTokens { return &FormTokens{key: append([]byte(nil), key...)} }

func NewFormTokens(lc fx.Lifecycle, pool *pgxpool.Pool) *FormTokens {
	f := &FormTokens{}
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		var key string
		if err := pool.QueryRow(ctx, `SELECT secret FROM web.question_form_key WHERE singleton`).Scan(&key); err != nil {
			return err
		}
		f.key = []byte(key)
		return nil
	}})
	return f
}

func (f *FormTokens) signature(stamp, sender, request string) string {
	m := hmac.New(sha256.New, f.key)
	m.Write([]byte("question-form-v1\n" + stamp + "\n" + sender + "\n" + request))
	return hex.EncodeToString(m.Sum(nil))
}

func (f *FormTokens) Issue(sender, request string, now time.Time) string {
	if f == nil || len(f.key) < 32 {
		return ""
	}
	stamp := strconv.FormatInt(now.Unix(), 10)
	return stamp + "." + f.signature(stamp, sender, request)
}

func (f *FormTokens) Valid(token, sender, request string, now time.Time) bool {
	if f == nil || len(f.key) < 32 || len(token) > 100 {
		return false
	}
	stamp, mac, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(f.signature(stamp, sender, request))) {
		return false
	}
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return false
	}
	age := now.Sub(time.Unix(seconds, 0))
	return age >= 3*time.Second && age <= 24*time.Hour
}
