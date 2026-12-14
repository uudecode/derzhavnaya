package schedule

import (
	"Derzhavnaya/internal/config"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestLiveScheduleTranslation(t *testing.T) {
	key := os.Getenv("SCHEDULE_LIVE_KEY")
	if key == "" {
		t.Skip("explicit SCHEDULE_LIVE_KEY required; makes paid API calls")
	}
	cfg := &config.Config{}
	cfg.Translation.LiteLLMKey = key
	cfg.Translation.LiteLLMUrl = os.Getenv("SCHEDULE_LIVE_URL")
	c := NewClient(cfg)
	source := Text{Title: "Расписание богослужений", Notes: "В пятницу вечернего богослужения не будет. Божественная литургия перенесена с 09:00 на 10:00.", Services: []string{"Всенощное бдение", "Исповедь после вечернего богослужения", "Часы и Божественная литургия"}}
	results := map[string]Result{}
	for _, locale := range []string{"en", "fr"} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		r, e := c.Translate(ctx, source, locale)
		cancel()
		if e != nil {
			t.Fatal(locale, e)
		}
		results[locale] = r
		t.Logf("%s: %s; %s; %v; usage=%s", locale, r.Text.Title, r.Text.Notes, r.Text.Services, r.Usage)
	}
	if path := os.Getenv("SCHEDULE_LIVE_REPORT"); path != "" {
		b, _ := json.MarshalIndent(results, "", "  ")
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
