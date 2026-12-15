package library

import (
	"Derzhavnaya/internal/news"
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTranslationPreservesStructure(t *testing.T) {
	r := Record{Title: "Заголовок", Body: `<h2 id="chapter-1">Глава 2026</h2><table><tr><td>Текст <strong>важный</strong>.</td></tr></table><a href="/lib/read/other#anchor">Сноска</a><img src="https://media.derzhavnaya.spb.ru/library/` + strings.Repeat("a", 64) + `.png" alt="Иллюстрация">` + "<p>" + strings.Repeat("Продолжение книги. ", 1000) + "</p>"}
	p, err := NewPlan(r.Source())
	if err != nil {
		t.Fatal(err)
	}
	fields, err := p.Result(p.Fragments)
	if err != nil {
		t.Fatal(err)
	}
	if Plain(fields[1]) != Plain(r.Body) {
		t.Fatal("text lost")
	}
	for _, marker := range []string{`id="chapter-1"`, `<table>`, `href="/lib/read/other#anchor"`, `alt="Иллюстрация"`} {
		if !strings.Contains(fields[1], marker) {
			t.Fatal("structure lost", marker)
		}
	}
	if p.Requests < 4 {
		t.Fatal("large text not chunked")
	}
	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Content string `json:"content"`
			}
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "derzhavnaya-translator" {
			t.Error("wrong model")
		}
		body := `{"approved":true}`
		if calls%2 == 1 {
			var input struct {
				Fragments []string `json:"fragments"`
			}
			json.Unmarshal([]byte(req.Messages[1].Content), &input)
			b, _ := json.Marshal(map[string]any{"fragments": input.Fragments})
			body = string(b)
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": body}}}})
	}))
	defer ts.Close()
	c := &news.Client{URL: ts.URL, Key: "fixture", HTTP: ts.Client()}
	out, _, err := translateChunk(context.Background(), c, []string{"Text 2026 ", "<b>literal</b>"}, "en")
	if err != nil || len(out) != 2 || out[0] != "Text 2026 " || out[1] != "<b>literal</b>" || calls != 2 {
		t.Fatal(out, err, calls)
	}
}
func TestFilesAndSanitizing(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8)))
	_, mime, a, err := Prepare(b.Bytes(), "test.png")
	if err != nil || mime != "image/png" || a.Category != "image" {
		t.Fatal(a, err)
	}
	for name, raw := range map[string]string{"bad.png": "<html>bad</html>", "bad.fb2": "<!DOCTYPE x [<!ENTITY foo SYSTEM 'file:///secret'>]><FictionBook>&foo;</FictionBook>", "bad.epub": "not a zip"} {
		if _, _, _, err = Prepare([]byte(raw), name); err == nil {
			t.Fatal("unsafe file accepted", name)
		}
	}
	d := Record{Kind: "document", Title: "Test", Body: `<p>Keep 2026</p><script>alert(1)</script>`, Published: true}
	if err = d.Validate(); err != nil || strings.Contains(d.Body, "script") || !strings.Contains(d.Body, "Keep 2026") {
		t.Fatal(d, err)
	}
}
