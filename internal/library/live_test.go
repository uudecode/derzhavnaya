package library

import (
	"Derzhavnaya/internal/news"
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Opt-in paid test on synthetic text only, never on the archive.
func TestLiveLibraryTranslation(t *testing.T) {
	key := os.Getenv("LIBRARY_LIVE_KEY")
	if key == "" {
		t.Skip("LIBRARY_LIVE_KEY not set")
	}
	client := &news.Client{URL: os.Getenv("LIBRARY_LIVE_URL"), Key: key, HTTP: &http.Client{Timeout: 150 * time.Second}}
	source := Record{Title: "О молитве", Body: `<h2 id="chapter-1">Молитва в приходе</h2><p>После Божественной литургии в 10:00 можно обратиться к священнику.</p><table><tr><td><a href="/talks">Вопросы священнику</a></td></tr></table>`}
	for _, locale := range []string{"en", "fr"} {
		p, err := NewPlan(source.Source())
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		translated, _, err := translateChunk(ctx, client, p.Fragments, locale)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		fields, err := p.Result(translated)
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{`id="chapter-1"`, `<table>`, `href="/talks"`, `10:00`} {
			if !strings.Contains(fields[1], marker) {
				t.Fatal("structure/fact lost", marker)
			}
		}
		t.Log(locale, fields[0], fields[1])
	}
}
