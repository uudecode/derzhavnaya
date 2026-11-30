package translator

import (
	"context"
	"errors"
	"testing"
	"time"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/types"
	"github.com/jackc/pgx/v5"
)

type memoryTranslations struct {
	values map[string]string
	calls  int
	err    error
}

func (s *memoryTranslations) GetTranslation(_ context.Context, p db.GetTranslationParams) (db.WebTranslation, error) {
	s.calls++
	if s.err != nil {
		return db.WebTranslation{}, s.err
	}
	value, ok := s.values[p.Lang+":"+p.Key]
	if !ok {
		return db.WebTranslation{}, pgx.ErrNoRows
	}
	return db.WebTranslation{Value: value}, nil
}

func TestTranslationFallbackAndNewTranslation(t *testing.T) {
	store := &memoryTranslations{values: map[string]string{"ru:menu": "Меню", "en:menu": " "}}
	trans := NewTranslator(nil)
	trans.DB = store
	ctx := context.Background()
	for _, lang := range []types.Locale{types.EN, types.FR, types.Locale("unknown")} {
		if got := trans.T(ctx, "menu", lang); got != "Меню" {
			t.Fatalf("%s: %q", lang, got)
		}
	}
	store.values["en:menu"] = "Menu"
	if got := trans.T(ctx, "menu", types.EN); got != "Menu" {
		t.Fatalf("fallback hid newly added translation: %q", got)
	}
	if got := trans.T(ctx, "absent", types.FR); got != "absent" {
		t.Fatalf("missing key: %q", got)
	}
}

func TestTranslationCacheRefresh(t *testing.T) {
	store := &memoryTranslations{values: map[string]string{"en:title": "Before"}}
	trans := NewTranslator(nil)
	trans.DB = store
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	trans.now = func() time.Time { return now }
	ctx := context.Background()
	if got := trans.T(ctx, "title", types.EN); got != "Before" {
		t.Fatal(got)
	}
	store.values["en:title"] = "After"
	now = now.Add(cacheTTL - time.Nanosecond)
	if got := trans.T(ctx, "title", types.EN); got != "Before" || store.calls != 1 {
		t.Fatalf("cache miss: %q, %d calls", got, store.calls)
	}
	now = now.Add(time.Nanosecond)
	if got := trans.T(ctx, "title", types.EN); got != "After" {
		t.Fatalf("stale translation: %q", got)
	}
	delete(store.values, "en:title")
	store.values["ru:title"] = "Заголовок"
	now = now.Add(cacheTTL)
	if got := trans.T(ctx, "title", types.EN); got != "Заголовок" {
		t.Fatalf("deleted translation still visible: %q", got)
	}
}

func TestTranslationDoesNotCacheDatabaseFailure(t *testing.T) {
	store := &memoryTranslations{values: map[string]string{"en:title": "Title"}, err: errors.New("database unavailable")}
	trans := NewTranslator(nil)
	trans.DB = store
	if got := trans.T(context.Background(), "title", types.EN); got != "title" {
		t.Fatal(got)
	}
	store.err = nil
	if got := trans.T(context.Background(), "title", types.EN); got != "Title" {
		t.Fatalf("error cached: %q", got)
	}
}
