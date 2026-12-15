package music

import (
	"Derzhavnaya/internal/news"
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMusicFiles(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2400, 1)))
	out, mime, a, err := PrepareFile(b.Bytes())
	if err != nil || mime != "image/png" || a.Width != 2400 || a.Category != "image" {
		t.Fatal(a, err)
	}
	if _, _, err = image.Decode(bytes.NewReader(out)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{[]byte(`<svg onload="alert(1)">`), []byte(`<html>bad</html>`), []byte("%PDF-truncated"), make([]byte, MaxFileBytes+1)} {
		if _, _, _, err = PrepareFile(bad); err == nil {
			t.Fatal("unsafe file accepted")
		}
	}
	for _, url := range []string{"javascript:alert(1)", "//evil.test", "data:text/html,bad", "https://user:pass@site.test/", "/\\evil.test"} {
		if ValidURL(url) {
			t.Fatal("unsafe URL accepted", url)
		}
	}
}
func TestMusicTranslation(t *testing.T) {
	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var request map[string]any
		json.NewDecoder(r.Body).Decode(&request)
		if request["model"] != "derzhavnaya-translator" || request["temperature"] != nil {
			t.Error("profile")
		}
		body := `{"fragments":["Chant","Introduction"]}`
		if calls%2 == 0 {
			body = `{"approved":true}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": body}}}})
	}))
	defer ts.Close()
	c := &news.Client{URL: ts.URL, Key: "test", HTTP: ts.Client()}
	d := Document{Kind: "subsection", Title: "Песнопение", Body: "<p>Вступление</p>"}
	result, err := translateMusic(context.Background(), c, Job{Kind: d.Kind, Source: d.Source(), Locale: "en"})
	if err != nil || result.Title != "Chant" || result.Body != "<p>Introduction</p>" || calls != 2 {
		t.Fatal(result, err, calls)
	}
}
