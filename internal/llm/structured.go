package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const Model = "derzhavnaya-translator"

func Complete(ctx context.Context, client *http.Client, endpoint, key, prompt string, input any, outputSchema map[string]any) (string, json.RawMessage, error) {
	return CompleteLimited(ctx, client, endpoint, key, prompt, input, outputSchema, 8192)
}

// CompleteLimited bounds output costs for short classification responses.
func CompleteLimited(ctx context.Context, client *http.Client, endpoint, key, prompt string, input any, outputSchema map[string]any, maxTokens int) (string, json.RawMessage, error) {
	data, err := json.Marshal(input)
	if err != nil {
		return "", nil, err
	}
	payload := map[string]any{"model": Model, "messages": []map[string]string{{"role": "system", "content": prompt}, {"role": "user", "content": string(data)}}, "max_completion_tokens": maxTokens, "reasoning_effort": "low", "service_tier": "default", "response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "content_translation", "strict": true, "schema": outputSchema}}}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, errors.New("translation service unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", nil, fmt.Errorf("translation service HTTP %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string  `json:"content"`
				Refusal *string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
		Usage json.RawMessage `json:"usage"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", nil, errors.New("invalid translation response")
	}
	if len(out.Choices) != 1 || out.Choices[0].FinishReason != "stop" || out.Choices[0].Message.Refusal != nil || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", out.Usage, errors.New("incomplete or refused translation")
	}
	return out.Choices[0].Message.Content, out.Usage, nil
}
