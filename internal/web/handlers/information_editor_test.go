package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/library"
	"github.com/jackc/pgx/v5"
)

type informationEditorFixture struct{ libraryEditorFixture }

func (f *informationEditorFixture) Get(_ context.Context, kind, key string) (library.Record, error) {
	if kind != "information" || key != f.d.Key {
		return library.Record{}, pgx.ErrNoRows
	}
	return f.d, nil
}
func (f *informationEditorFixture) List(context.Context, string, string, int, int) ([]library.Record, error) {
	return []library.Record{f.d}, nil
}
func (f *informationEditorFixture) Save(_ context.Context, d *library.Record) error {
	if d.Kind != "information" || d.Key != f.d.Key || d.Revision != f.d.Revision {
		return library.ErrConflict
	}
	if err := d.Validate(); err != nil {
		return err
	}
	d.Revision++
	f.d = *d
	f.saves++
	return nil
}
func TestInformationEditor(t *testing.T) {
	f := &informationEditorFixture{libraryEditorFixture: libraryEditorFixture{d: library.Record{Kind: "information", Key: "/contacts", Title: "Как нас найти", Body: `<h2 id="address">Адрес храма</h2><p>Санкт-Петербург, проспект Маршала Жукова, 60-1-Б, 2-й этаж.</p><h2>Реквизиты</h2><table><tr><th>Получатель</th><td>Приход храма</td></tr><tr><th>Кошелёк</th><td>R123456789012</td></tr></table>`, Revision: 1, Published: true}}}
	router := func(role string) http.Handler {
		return libraryEditorRouter(&f.libraryEditorFixture, role, &InformationEditor{LibraryEditor: LibraryEditor{Store: f, Media: f}})
	}
	for _, role := range []string{"", "guest"} {
		for _, path := range []string{"/admin/pages", "/admin/pages/edit?path=/contacts"} {
			w := httptest.NewRecorder()
			router(role).ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			want := 303
			if role != "" {
				want = 403
			}
			if w.Code != want {
				t.Fatal("access", role, w.Code)
			}
		}
	}
	ts := httptest.NewTLSServer(router("admin"))
	defer ts.Close()
	client := ts.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	csrf := ""
	for _, path := range []string{"/admin/pages", "/admin/pages/edit?path=/contacts"} {
		resp, err := client.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("render", resp.StatusCode, string(b))
		}
		m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(string(b))
		if len(m) == 2 {
			csrf = html.UnescapeString(m[1])
		}
		if dir := os.Getenv("INFORMATION_EDITOR_PREVIEW_DIR"); dir != "" {
			os.MkdirAll(dir, 0755)
			name := "list.html"
			if strings.Contains(path, "edit") {
				name = "edit.html"
			}
			os.WriteFile(filepath.Join(dir, name), b, 0600)
		}
	}
	post := func(path string, v url.Values) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(v.Encode()))
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	v := url.Values{"key": {"/contacts"}, "kind": {"document"}, "revision": {"1"}, "title": {"Контакты <script>evil()</script>"}, "body": {`<p>Сохраняем R123456789012</p><script>evil()</script><a href="javascript:alert(1)">Ссылка</a>`}}
	if code, _ := post("/admin/pages/save", v); code != 400 || f.saves != 0 {
		t.Fatal("CSRF bypass")
	}
	v.Set("csrf_token", csrf)
	if code, body := post("/admin/pages/preview", v); code != 200 {
		t.Fatal("preview", code, body)
	} else {
		var result struct{ Title, Body string }
		if json.Unmarshal([]byte(body), &result) != nil || strings.Contains(result.Body, "script") || strings.Contains(result.Body, "javascript:") || !strings.Contains(result.Body, "R123456789012") || f.saves != 0 || f.queues != 0 {
			t.Fatal("unsafe/mutating preview", body)
		}
	}
	v.Set("key", "/not-a-page")
	if code, _ := post("/admin/pages/save", v); code != 404 {
		t.Fatal("invented page", code)
	}
	v.Set("key", "/contacts")
	if code, body := post("/admin/pages/save", v); code != 303 || f.saves != 1 || f.queues != 0 || f.d.Kind != "information" {
		t.Fatal("save/autoqueue", code, body)
	}
	if code, body := post("/admin/pages/save", v); code != 409 || strings.Contains(body, "<script>evil()</script>") || !strings.Contains(body, `data-unsaved="yes"`) {
		t.Fatal("conflict/XSS", code)
	}
	tr := url.Values{"csrf_token": {csrf}, "key": {"/contacts"}, "locale": {"en"}, "revision": {"2"}}
	if code, _ := post("/admin/pages/translate", tr); code != 400 || f.queues != 0 {
		t.Fatal("paid opt-in bypass")
	}
	tr.Set("confirm", "yes")
	tr.Set("revision", "1")
	if code, _ := post("/admin/pages/translate", tr); code != 409 || f.queues != 0 {
		t.Fatal("stale paid request")
	}
	tr.Set("revision", "2")
	if code, _ := post("/admin/pages/translate", tr); code != 303 || f.queues != 1 {
		t.Fatal("queue", code)
	}
	if code, _ := post("/admin/pages/cancel", tr); code != 303 {
		t.Fatal("cancel", code)
	}
	var upload bytes.Buffer
	writer := multipart.NewWriter(&upload)
	file, _ := writer.CreateFormFile("file", "document.txt")
	file.Write([]byte("Test document"))
	writer.Close()
	req, _ := http.NewRequest("POST", ts.URL+"/admin/pages/upload", &upload)
	req.Header.Set("Origin", ts.URL)
	req.Header.Set("X-CSRF-Token", csrf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal("upload", resp.StatusCode)
	}
	if libraryKind("information") {
		t.Fatal("information pages exposed as library entries")
	}
}
