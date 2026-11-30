package translation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func writeCompletion(w http.ResponseWriter, content string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
		"finish_reason": "stop", "message": map[string]string{"content": content},
	}}})
}

func TestTranslationReviewPipeline(t *testing.T) {
	const approved = `{"approved":true,"issues":[]}`
	const rejected = `{"approved":false,"issues":["The translation changes the subject."]}`
	for _, tc := range []struct {
		name, source  string
		responses     []string
		want          string
		wantRejection bool
	}{
		{"accepted", "Мы причащаемся.", []string{"We receive Communion.", approved}, "We receive Communion.", false},
		{"repaired and rechecked", "Мы причащаемся.", []string{"I receive Communion.", rejected, "We receive Communion.", approved}, "We receive Communion.", false},
		{"still rejected", "Мы причащаемся.", []string{"I receive Communion.", rejected, "I receive Communion.", rejected}, "", true},
		{"broken review JSON", "Мы причащаемся.", []string{"We receive Communion.", "Looks good!"}, "", false},
		{"inconsistent approval", "Мы причащаемся.", []string{"I receive Communion.", `{"approved":true,"issues":["Wrong subject"]}`}, "", false},
		{"failed final review", "Мы причащаемся.", []string{"I receive Communion.", rejected, "We receive Communion.", "{}"}, "", false},
		{"structural repair", "Ей 13 лет.", []string{"She is 14.", "She is 13.", approved}, "She is 13.", false},
		{"structural failure cannot be waived", "Ей 13 лет.", []string{"She is 14.", "She is 15."}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				index := int(calls.Add(1)) - 1
				if index >= len(tc.responses) {
					t.Error("pipeline exceeded expected calls; repair must be bounded")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				writeCompletion(w, tc.responses[index])
			}))
			defer server.Close()
			s := &LiteLLMClient{url: server.URL, client: server.Client(), prompts: map[string]string{"en": "Translate."}}
			got, err := s.Translate(context.Background(), tc.source, "en")
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
			var validationErr *ValidationError
			if errors.As(err, &validationErr) != tc.wantRejection {
				t.Fatalf("unexpected error type: %T", err)
			}
			if calls.Load() != int32(len(tc.responses)) {
				t.Errorf("got %d calls, want %d", calls.Load(), len(tc.responses))
			}
		})
	}
}

func TestParseReviewRejectsInvalidVerdicts(t *testing.T) {
	for _, content := range []string{
		`{}`, `{"approved":true}`, `{"approved":true,"issues":null}`,
		`{"approved":false,"issues":[]}`, `{"approved":true,"issues":["bad"]}`,
		`{"approved":false,"issues":[" "]}`, `{"approved":"true","issues":[]}`,
		`{"approved":true,"issues":[],"extra":"ignored"}`, `{"approved":true,"issues":[]} {}`,
		`{"approved":false,"issues":["a","b","c","d","e","f","g"]}`,
		`{"approved":false,"issues":["` + strings.Repeat("я", 241) + `"]}`,
	} {
		if _, err := parseReview(content); err == nil {
			t.Errorf("accepted malformed verdict: %s", content)
		}
	}
	if issues, err := parseReview(`{"approved":false,"issues":["Wrong subject"]}`); err != nil || len(issues) != 1 {
		t.Fatalf("lost valid rejection: %v, %v", issues, err)
	}
}

func TestStructuralValidation(t *testing.T) {
	for _, tc := range []struct {
		name, source, candidate string
		valid                   bool
	}{
		{"plain translation", "Мы причащаемся.", "We receive Communion.", true},
		{"numbers can reorder", "15 марта 2027", "2027, March 15", true},
		{"number changed", "13 лет", "14 years", false},
		{"number duplicated", "13 лет", "13 years, 13 months", false},
		{"time changed", "09:30", "09 h 30", false},
		{"markup preserved", `<a href="/x">Расписание</a>`, `<a href="/x">Schedule</a>`, true},
		{"link changed", `<a href="/x">Расписание</a>`, `<a href="/y">Schedule</a>`, false},
		{"new tag", "Привет", "<script>Hello</script>", false},
		{"placeholder lost", "Привет, {{name}}", "Hello, John", false},
		{"URL changed", "https://example.com/ru", "https://example.com/en", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			issues := structuralIssues(tc.source, tc.candidate)
			if (len(issues) == 0) != tc.valid {
				t.Fatalf("unexpected verdict: %v", issues)
			}
		})
	}
}

func TestCancelledTranslationDoesNotReturnUncheckedDraft(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeCompletion(w, "Translation")
		cancel()
	}))
	defer server.Close()
	s := &LiteLLMClient{url: server.URL, client: server.Client(), prompts: map[string]string{"en": "Translate."}}
	if result, err := s.Translate(ctx, "Текст", "en"); result != "" || err == nil {
		t.Fatalf("returned unchecked translation after cancellation: %q, %v", result, err)
	}
}
