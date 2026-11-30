package translator

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/types"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

type TranslationStore interface {
	GetTranslation(context.Context, db.GetTranslationParams) (db.WebTranslation, error)
}

const cacheTTL = time.Minute

type cachedTranslation struct {
	value   string
	expires time.Time
}

type Translator struct {
	DB    TranslationStore
	cache sync.Map
	now   func() time.Time
}

func NewTranslator(queries *db.Queries) *Translator {
	return &Translator{
		DB:    queries,
		cache: sync.Map{},
		now:   time.Now,
	}
}
func (t *Translator) T(ctx context.Context, key string, lang types.Locale) string {
	if !lang.Valid() {
		lang = types.RU
	}
	if value, ok := t.lookup(ctx, key, lang); ok {
		return value
	}
	if lang != types.RU {
		if value, ok := t.lookup(ctx, key, types.RU); ok {
			return value
		}
	}
	log.Warn().Str("key", key).Str("lang", lang.String()).Msg("Interface translation unavailable")
	return key
}

func (t *Translator) lookup(ctx context.Context, key string, lang types.Locale) (string, bool) {
	cacheKey := lang.String() + ":" + key
	if val, ok := t.cache.Load(cacheKey); ok {
		entry := val.(cachedTranslation)
		if t.now().Before(entry.expires) {
			return entry.value, true
		}
	}

	val, err := t.DB.GetTranslation(ctx, db.GetTranslationParams{
		Key:  key,
		Lang: lang.String(),
	})
	if err != nil || strings.TrimSpace(val.Value) == "" {
		// Do not cache failures or fallback values under the requested language:
		// a newly added translation should be visible on the next request.
		return "", false
	}

	t.cache.Store(cacheKey, cachedTranslation{value: val.Value, expires: t.now().Add(cacheTTL)})
	return val.Value, true
}
