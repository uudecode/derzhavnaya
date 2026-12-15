package talks

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"Derzhavnaya/internal/news"
)

func TestDialogueTranslation(t *testing.T) {
	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "email") || strings.Contains(string(b), "temperature") || !strings.Contains(string(b), "derzhavnaya-translator") {
			t.Error("wrong translation request")
		}
		calls++
		content := `{"fragments":["Maria","May I attend on 15 December?","Yes, you may."]}`
		if calls == 2 {
			content = `{"approved":true}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": content}}}, "usage": map[string]int{"total_tokens": 20}})
	}))
	defer ts.Close()
	c := &news.Client{URL: ts.URL, Key: "test", HTTP: ts.Client()}
	result, e := translate(context.Background(), c, Job{Name: "Мария", Question: "Можно прийти 15 декабря?", Answer: "Да, можно.", Locale: "en"})
	if e != nil {
		t.Fatal(e)
	}
	if calls != 2 || result.Name != "Maria" || result.Question != "May I attend on 15 December?" || result.Answer != "Yes, you may." {
		t.Fatal("dialogue fields mixed", result, calls)
	}
}
