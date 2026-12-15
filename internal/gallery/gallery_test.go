package gallery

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

func TestPrepareGalleryPhoto(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 40, 20)))
	out, format, asset, e := Prepare(b.Bytes())
	if e != nil || format != "png" || asset.Width != 40 || asset.Height != 20 {
		t.Fatal(asset, format, e)
	}
	if _, _, e = image.Decode(bytes.NewReader(out)); e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{[]byte(`<svg onload="evil()"></svg>`), []byte(`<html>bad</html>`), b.Bytes()[:30], make([]byte, MaxPhotoBytes+1)} {
		if _, _, _, e = Prepare(bad); e == nil {
			t.Fatal("invalid upload accepted")
		}
	}
	b.Reset()
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2600, 1)))
	if _, _, _, e = Prepare(b.Bytes()); e == nil {
		t.Fatal("oversized dimensions accepted")
	}
}
func TestGalleryTranslation(t *testing.T) {
	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body map[string]any
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Fatal(e)
		}
		if body["model"] != "derzhavnaya-translator" || body["temperature"] != nil || body["top_p"] != nil {
			t.Error("unexpected model profile")
		}
		answer := `{"fragments":["Album 2026","Description","Caption","Accessibility description"]}`
		if calls%2 == 0 {
			answer = `{"approved":true}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": answer}}}, "usage": map[string]int{"prompt_tokens": 1, "completion_tokens": 1}})
	}))
	defer ts.Close()
	c := &news.Client{URL: ts.URL, Key: "test", HTTP: ts.Client()}
	source := Text{Title: "Альбом 2026", Description: `<p><a href="/history">Описание</a></p>`, Caption: "Подпись", Alt: "Описание для незрячих"}
	result, e := translate(context.Background(), c, Job{Locale: "en", Source: source.Source()})
	if e != nil {
		t.Fatal(e)
	}
	if calls != 2 || result.Title != "Album 2026" || result.Caption != "Caption" || result.Alt != "Accessibility description" || !strings.Contains(result.Description, `href="/history"`) {
		t.Fatal("translation fields or markup lost", result)
	}
	calls = 0
	_, e = translate(context.Background(), c, Job{Locale: "en", Source: (Text{}).Source()})
	if e != nil || calls != 0 {
		t.Fatal("empty photograph caused API request")
	}
}
