package render

import (
	"encoding/json"
	stdhtml "html"
	"html/template"
	"io"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"golang.org/x/net/html"
)

// Tokenize the original source directly. Unlike the importer this never builds
// a DOM: an unclosed head cannot swallow and discard the article text.
func archiveWords(source string) map[string]int {
	z := html.NewTokenizer(strings.NewReader(source))
	skip := ""
	out := map[string]int{}
	words := regexp.MustCompile(`[\pL\pN]+`)
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			if z.Err() != io.EOF {
				panic(z.Err())
			}
			break
		}
		token := z.Token()
		if kind == html.StartTagToken && (token.Data == "script" || token.Data == "style" || token.Data == "title") {
			skip = token.Data
		}
		if kind == html.EndTagToken && token.Data == skip {
			skip = ""
		}
		if kind == html.TextToken && skip == "" {
			for _, word := range words.FindAllString(strings.ToLower(stdhtml.UnescapeString(token.Data)), -1) {
				out[word]++
			}
		}
	}
	return out
}

func TestRemainingArchivePreservesOriginalText(t *testing.T) {
	var original struct {
		Pages []struct {
			Source string `json:"source_path"`
			Text   string
		}
	}
	var catalogue struct {
		Pages []struct {
			Path, Title, Body, Locale string
			Source                    string `json:"source_path"`
		}
	}
	read := func(file string, v any) {
		t.Helper()
		b, e := os.ReadFile("../../../data/cutover/" + file)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	read("source.json", &original)
	read("catalogue.json", &catalogue)
	if len(original.Pages) != 51 || len(catalogue.Pages) != 51 {
		t.Fatal("archive count changed")
	}
	sources := map[string]string{}
	for _, p := range original.Pages {
		sources[p.Source] = p.Text
	}
	trans := translator.NewTranslator(nil)
	dict := dictionaryFromMigrations(t)
	trans.DB = dict
	engine := NewEngine(trans)
	for _, p := range catalogue.Pages {
		t.Run(p.Source, func(t *testing.T) {
			source, ok := sources[p.Source]
			if !ok {
				t.Fatal("source missing")
			}
			clean := ArchivePolicy.Sanitize(p.Body)
			want, got := archiveWords(source), archiveWords(clean)
			for word, count := range want {
				if got[word] < count {
					t.Fatalf("source text lost during import/sanitization: %q (%d < %d)", word, got[word], count)
				}
			}
			for _, lang := range []string{"ru", "en", "fr"} {
				page := struct {
					Title, Locale   string
					Body            template.HTML
					Detail, Foreign bool
				}{p.Title, p.Locale, template.HTML(clean), true, p.Locale != lang}
				w := httptest.NewRecorder()
				engine.Render(w, "archive.html", viewmodel.PageContainer{Base: viewmodel.BaseData{CurrentLang: lang}, Page: page})
				if w.Code != 200 || !strings.Contains(w.Body.String(), `<article class="library-body" lang="`+p.Locale+`">`) {
					t.Fatal("archive rendering failed", lang, w.Code)
				}
				if dir := os.Getenv("CUTOVER_PREVIEW_DIR"); dir != "" && lang == "ru" {
					if e := os.WriteFile(dir+"/"+strings.TrimPrefix(p.Path, "/archive/")+".html", w.Body.Bytes(), 0600); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
	if len(dict.missing) > 0 {
		t.Fatal("missing translations", dict.missing)
	}
}

func TestArchiveMediaPolicy(t *testing.T) {
	good := "https://media.derzhavnaya.spb.ru/library/" + strings.Repeat("a", 64) + ".mp4"
	raw := `<video src="` + good + `" controls preload="none" onerror="alert(1)"></video><audio src="https://evil.test/track.mp3" controls></audio><script>alert(1)</script>`
	clean := ArchivePolicy.Sanitize(raw)
	if !strings.Contains(clean, good) || !strings.Contains(clean, "controls") || strings.Contains(clean, "onerror") || strings.Contains(clean, "evil.test") || strings.Contains(clean, "script") {
		t.Fatal(clean)
	}
}
