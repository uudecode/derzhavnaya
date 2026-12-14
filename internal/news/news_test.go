package news

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCleanAndValidation(t *testing.T) {
	raw := `<p>Hello<script>bad()</script><img src="https://media.example/news/a.png" alt="Собор" onerror="bad()"><a href="javascript:bad()">x</a><ul><li>item</li></ul></p>`
	clean := Clean(raw)
	for _, bad := range []string{"script", "onerror", "javascript:"} {
		if strings.Contains(clean, bad) {
			t.Fatal(clean)
		}
	}
	if !strings.Contains(clean, `src="https://media.example/news/a.png"`) || !strings.Contains(clean, "<li>") {
		t.Fatal("photo/formatting lost", clean)
	}
	for _, body := range []string{"<script>only unsafe</script>", "<p> </p>", strings.Repeat("a", 60001)} {
		d := Document{Date: "2026-12-14", Chapter: Church, Body: body}
		if d.Validate() == nil {
			t.Fatal("invalid accepted")
		}
	}
	for _, target := range []string{"javascript:alert(1)", "//bad.test", "/\\bad.test", "https://user:pass@host/"} {
		d := Document{Date: "2026-12-14", Chapter: Church, Body: "text", URL: target}
		if d.Validate() == nil {
			t.Fatal(target)
		}
	}
}
func TestPhoto(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	png.Encode(&b, img)
	b.WriteString("hidden metadata")
	out, format, e := Photo(b.Bytes())
	if e != nil || format != "png" || bytes.Contains(out, []byte("hidden metadata")) {
		t.Fatal(format, e)
	}
	for _, raw := range [][]byte{[]byte("<svg onload='alert(1)'/>"), b.Bytes()[:15], make([]byte, MaxPhotoBytes+1)} {
		if _, _, e = Photo(raw); e == nil {
			t.Fatal("invalid image accepted")
		}
	}
}
func TestTranslationPreservesStructureAndReviews(t *testing.T) {
	for _, tc := range []struct {
		name      string
		fragments []string
		approved  bool
		ok        bool
	}{
		{"faithful", []string{"On 14 December ", "Divine Liturgy", " was celebrated.", "Church"}, true, true},
		{"number", []string{"On 15 December ", "Divine Liturgy", " was celebrated.", "Church"}, true, false},
		{"omission", []string{"On 14 December ", "Divine Liturgy"}, true, false},
		{"empty", []string{"On 14 December ", "", " was celebrated.", "Church"}, true, false},
		{"review rejects", []string{"On 14 December ", "Divine Liturgy", " was celebrated.", "Church"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var payload map[string]any
				if json.NewDecoder(r.Body).Decode(&payload) != nil {
					t.Error("payload")
				}
				if payload["model"] != "derzhavnaya-translator" || payload["temperature"] != nil || payload["top_p"] != nil || payload["max_completion_tokens"] != float64(8192) {
					t.Error(payload)
				}
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test" {
					t.Error("route/auth")
				}
				value := any(map[string]any{"fragments": tc.fragments})
				if calls == 2 {
					value = map[string]any{"approved": tc.approved}
				}
				raw, _ := json.Marshal(value)
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": string(raw)}}}, "usage": map[string]int{"total_tokens": 30}})
			}))
			defer server.Close()
			c := Client{URL: server.URL, Key: "test", HTTP: server.Client()}
			result, e := c.Translate(context.Background(), `<p>14 декабря <strong>Божественная литургия</strong>.</p><img src="https://media.example/a.jpg" alt="Храм">`, "en")
			if (e == nil) != tc.ok {
				t.Fatalf("%v %s", e, result.Body)
			}
			if tc.ok {
				if calls != 2 || !strings.Contains(result.Body, `<strong>Divine Liturgy</strong> was celebrated.`) || !strings.Contains(result.Body, `src="https://media.example/a.jpg" alt="Church"`) || !strings.Contains(string(result.Usage), "review") {
					t.Fatal(result, calls)
				}
			}
		})
	}
}
