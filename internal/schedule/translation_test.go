package schedule

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranslationContractAndReview(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var p map[string]json.RawMessage
		json.NewDecoder(r.Body).Decode(&p)
		if string(p["model"]) != `"derzhavnaya-translator"` || p["temperature"] != nil || p["top_p"] != nil || p["max_tokens"] != nil || string(p["max_completion_tokens"]) != "8192" {
			t.Errorf("wrong request %s", p)
		}
		if r.Header.Get("Authorization") != "Bearer test" || r.URL.Path != "/v1/chat/completions" {
			t.Error("wrong route/auth")
		}
		content := `{"title":"","notes":"Confession after the evening service","services":[]}`
		if calls == 2 {
			content = `{"approved":true}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": content}}}, "usage": map[string]int{"total_tokens": 123}})
	}))
	defer s.Close()
	c := Client{URL: s.URL, Key: "test", HTTP: s.Client()}
	out, e := c.Translate(context.Background(), Text{Notes: "Исповедь после вечернего богослужения", Services: []string{}}, "en")
	if e != nil || calls != 2 || out.Text.Notes != "Confession after the evening service" {
		t.Fatal(out, e, calls)
	}
}
func TestRefusalTruncationAndFailedReview(t *testing.T) {
	for _, mode := range []string{"refusal", "length", "review", "missing"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				finish := "stop"
				var refusal any
				content := `{"title":"","notes":"Translation","services":[]}`
				if mode == "length" {
					finish = "length"
				}
				if mode == "refusal" {
					refusal = "No"
				}
				if mode == "missing" {
					content = `{"notes":"Translation"}`
				}
				if calls == 2 {
					content = `{"approved":false}`
				}
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": map[string]any{"content": content, "refusal": refusal}}}})
			}))
			defer s.Close()
			c := Client{URL: s.URL, HTTP: s.Client()}
			if _, e := c.Translate(context.Background(), Text{Notes: "Текст", Services: []string{}}, "fr"); e == nil {
				t.Fatal("accepted", mode)
			}
		})
	}
}
