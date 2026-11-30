package translation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTranslateRequest(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing authentication header")
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		// Regression: omitempty used to silently remove temperature=0.
		if string(body["temperature"]) != "0" {
			t.Errorf("temperature must be explicitly zero, got %s", body["temperature"])
		}
		if string(body["reasoning_effort"]) != `"none"` {
			t.Errorf("local Qwen should use direct translation: %s", body["reasoning_effort"])
		}
		var messages []LLMMessage
		if err := json.Unmarshal(body["messages"], &messages); err != nil {
			t.Error(err)
			return
		}
		if len(messages) != 2 || !strings.Contains(messages[0].Content, "Mother of God") {
			t.Errorf("unexpected messages: %+v", messages)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if call == 1 {
			if messages[1].Content != "Богородица" {
				t.Error("source was changed")
			}
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"Mother of God"}}]}`))
		} else {
			if call != 2 {
				t.Error("unexpected extra request")
			}
			var format ResponseFormat
			if err := json.Unmarshal(body["response_format"], &format); err != nil || format.Type != "json_schema" || !format.JSONSchema.Strict {
				t.Error("review must request structured JSON")
			}
			if !strings.Contains(messages[1].Content, `"source":"Богородица"`) || !strings.Contains(messages[1].Content, `"translation":"Mother of God"`) {
				t.Error("review must receive both source and candidate")
			}
			writeCompletion(w, `{"approved":true,"issues":[]}`)
		}
	}))
	defer server.Close()
	s := &LiteLLMClient{url: server.URL + "/", key: "test-key", model: "qwen3.6:35b-a3b", client: server.Client(), prompts: map[string]string{"en": "Translate to English."}, glossaryEn: map[string]string{"богородица": "Mother of God"}}
	got, err := s.Translate(context.Background(), "Богородица", "en")
	if err != nil || got != "Mother of God" {
		t.Fatalf("Translate = %q, %v", got, err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected draft + review, got %d calls", calls.Load())
	}
}

func TestTranslateRejectsInvalidResponses(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"no choices", `{"choices":[]}`, 200},
		{"empty", `{"choices":[{"finish_reason":"stop","message":{"content":" "}}]}`, 200},
		{"truncated", `{"choices":[{"finish_reason":"length","message":{"content":"Partial translation"}}]}`, 200},
		{"filtered", `{"choices":[{"finish_reason":"content_filter","message":{"content":"Partial translation"}}]}`, 200},
		{"invalid JSON", `not JSON`, 200},
		{"expired key", `{"error":"unauthorized"}`, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			s := &LiteLLMClient{url: server.URL, client: server.Client(), prompts: map[string]string{"en": "Translate."}}
			if got, err := s.Translate(context.Background(), "Текст", "en"); err == nil || got != "" {
				t.Fatalf("must reject response, got %q, %v", got, err)
			}
		})
	}
}

func TestGlossaryMatchesSource(t *testing.T) {
	glossary := map[string]string{"богородица": "Mother of God", "мёд": "honey", "ад": "hell", "несуществующий термин": "unused", "пустой": ""}
	text := "Богородица. Мед и виноград."
	got := glossaryContext(text, glossary)
	if !strings.Contains(got, "Mother of God") || !strings.Contains(got, "honey") || strings.Contains(got, "hell") || strings.Contains(got, "unused") {
		t.Fatalf("wrong glossary selection: %s", got)
	}
	for range 10 {
		if again := glossaryContext(text, glossary); again != got {
			t.Fatal("glossary order is not stable")
		}
	}
}
