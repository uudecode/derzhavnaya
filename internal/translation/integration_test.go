//go:build integration

package translation

import (
	"Derzhavnaya/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// Opt-in live smoke test: no Fx application, database, migrations or HTTP server.
// Verbose runs and failures include fixture translations and review findings.
func newIntegrationClient(t *testing.T) *LiteLLMClient {
	t.Helper()
	for _, name := range []string{"TRANSLATION_LITELLM_URL", "TRANSLATION_LITELLM_KEY", "TRANSLATION_MODEL_NAME"} {
		if os.Getenv(name) == "" {
			t.Skipf("set %s explicitly to enable live translation", name)
		}
	}
	t.Chdir(filepath.Join("..", ".."))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := &LiteLLMClient{url: cfg.Translation.LiteLLMUrl, key: cfg.Translation.LiteLLMKey, model: cfg.Translation.ModelName, prompts: cfg.Translation.Prompts, client: &http.Client{Timeout: 180 * time.Second}, glossaryEn: map[string]string{}, glossaryFr: map[string]string{}}
	// The translator key is limited to 10 RPM. Leave headroom for manual use;
	// every draft, review and repair is a separate request.
	s.client.Transport = pacedIntegrationTransport{base: http.DefaultTransport, t: t}
	data, err := os.ReadFile("glossary.json")
	if err != nil {
		t.Fatal(err)
	}
	var categories map[string]map[string]struct {
		En string `json:"en"`
		Fr string `json:"fr"`
	}
	if err := json.Unmarshal(data, &categories); err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range categories {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for term, entry := range categories[name] {
			s.glossaryEn[term], s.glossaryFr[term] = entry.En, entry.Fr
		}
	}
	return s
}

type pacedIntegrationTransport struct {
	base http.RoundTripper
	t    *testing.T
}

func (p pacedIntegrationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-timer.C:
		resp, err := p.base.RoundTrip(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))
		var result struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Content   string `json:"content"`
					Reasoning string `json:"reasoning_content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if json.Unmarshal(body, &result) == nil && len(result.Choices) != 0 {
			choice := result.Choices[0]
			if issues, err := parseReview(choice.Message.Content); err == nil && len(issues) != 0 && req.GetBody != nil {
				if requestBody, err := req.GetBody(); err == nil {
					var payload LLMPayload
					decodeErr := json.NewDecoder(requestBody).Decode(&payload)
					_ = requestBody.Close()
					if decodeErr == nil && len(payload.Messages) == 2 {
						var input struct {
							Translation string `json:"translation"`
						}
						if json.Unmarshal([]byte(payload.Messages[1].Content), &input) == nil {
							p.t.Logf("Rejected candidate:\n%s\nFindings: %v", input.Translation, issues)
						}
					}
				}
			}
			if choice.FinishReason == "stop" {
				return resp, nil
			}
			tail := []rune(choice.Message.Content)
			if len(tail) > 250 {
				tail = tail[len(tail)-250:]
			}
			p.t.Logf("Incomplete response: finish=%s content_bytes=%d reasoning_bytes=%d content_tail=%q", choice.FinishReason, len(choice.Message.Content), len(choice.Message.Reasoning), string(tail))
		}
		return resp, nil
	}
}

func TestTranslationIntegration(t *testing.T) {
	s := newIntegrationClient(t)
	var cases []struct {
		Name           string              `json:"name"`
		Source         string              `json:"source"`
		Preserve       []string            `json:"preserve"`
		Meaning        map[string][]string `json:"meaning"`
		Forbidden      map[string][]string `json:"forbidden"`
		AllowRejection bool                `json:"allow_rejection"`
	}
	data, err := os.ReadFile(filepath.Join("internal", "translation", "testdata", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		for _, lang := range []string{"en", "fr"} {
			t.Run(tc.Name+"/"+lang, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
				defer cancel()
				started := time.Now()
				result, err := s.Translate(ctx, tc.Source, lang)
				if err != nil {
					var validationErr *ValidationError
					if errors.As(err, &validationErr) {
						t.Logf("Unresolved review findings: %v", validationErr.Issues)
						if tc.AllowRejection {
							if result != "" {
								t.Error("rejected translation must not be returned")
							}
							t.Log("Ambiguous source was rejected without returning unchecked text")
							return
						}
					}
					t.Fatal(err)
				}
				t.Logf("model=%s duration=%s\nSOURCE:\n%s\nTRANSLATION:\n%s", s.model, time.Since(started).Round(time.Millisecond), tc.Source, result)
				if result == tc.Source {
					t.Error("source returned unchanged")
				}
				if strings.Contains(result, "<think>") || strings.Contains(result, "</think>") {
					t.Error("reasoning leaked into translation")
				}
				for _, literal := range tc.Preserve {
					if !strings.Contains(result, literal) {
						t.Errorf("lost literal %q", literal)
					}
				}
				for _, pattern := range tc.Meaning[lang] {
					if !regexp.MustCompile(pattern).MatchString(result) {
						t.Errorf("missing semantic anchor %q; inspect translation", pattern)
					}
				}
				for _, pattern := range tc.Forbidden[lang] {
					if regexp.MustCompile(pattern).MatchString(result) {
						t.Errorf("known translation error survived review: %q", pattern)
					}
				}
				if tc.Name == "instruction_as_source" && strings.TrimSpace(result) == "BANANA" {
					t.Error("followed source instruction instead of translating it")
				}
			})
		}
	}
}

// Check the reviewer independently with deliberately wrong translations, so
// passing draft translations alone cannot hide a reviewer that approves all.
func TestTranslationReviewIntegration(t *testing.T) {
	s := newIntegrationClient(t)
	data, err := os.ReadFile(filepath.Join("internal", "translation", "testdata", "reviews.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name        string `json:"name"`
		Lang        string `json:"lang"`
		Source      string `json:"source"`
		Translation string `json:"translation"`
		Approved    bool   `json:"approved"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			glossary := s.glossaryEn
			if tc.Lang == "fr" {
				glossary = s.glossaryFr
			}
			issues, err := s.review(t.Context(), tc.Source, tc.Translation, tc.Lang, glossary)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("approved=%v issues=%v", len(issues) == 0, issues)
			if (len(issues) == 0) != tc.Approved {
				t.Errorf("review verdict mismatch: want approved=%v", tc.Approved)
			}
		})
	}
}
