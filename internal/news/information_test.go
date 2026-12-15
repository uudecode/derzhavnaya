package news

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInformationTranslationIdentifiers(t *testing.T) {
	for _, change := range []bool{false, true} {
		calls := 0
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			var req struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			body := `{"approved":true}`
			if calls == 1 {
				if !strings.Contains(req.Messages[0].Content, "bank details") {
					t.Error("wrong information prompt")
				}
				var input struct {
					Fragments []string `json:"fragments"`
				}
				json.Unmarshal([]byte(req.Messages[1].Content), &input)
				if change {
					for i := range input.Fragments {
						input.Fragments[i] = strings.ReplaceAll(input.Fragments[i], "R123456789012", "Z123456789012")
					}
				}
				raw, _ := json.Marshal(map[string]any{"fragments": input.Fragments})
				body = string(raw)
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": body}}}})
		}))
		c := &Client{URL: ts.URL, Key: "test", HTTP: ts.Client()}
		_, err := c.TranslateInformation(context.Background(), "<p>R123456789012 mail@derzhavnaya.spb.ru 2026</p>", "en")
		ts.Close()
		if (err != nil) != change || calls != 2 {
			t.Fatal("identifier guard", change, err, calls)
		}
	}
}
