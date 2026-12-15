package render

import (
	"context"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"Derzhavnaya/schema"
	"github.com/jackc/pgx/v5"
)

type interfaceDictionary struct {
	values  map[string]string
	missing []string
}

func (d *interfaceDictionary) GetTranslation(_ context.Context, p db.GetTranslationParams) (db.WebTranslation, error) {
	key := p.Lang + ":" + p.Key
	value, ok := d.values[key]
	if !ok {
		d.missing = append(d.missing, key)
		return db.WebTranslation{}, pgx.ErrNoRows
	}
	return db.WebTranslation{Value: value}, nil
}

// Read the actual migration seeds, so a template key without translations
// fails this rendering test instead of being silently covered by a fake string.
func dictionaryFromMigrations(t *testing.T) *interfaceDictionary {
	t.Helper()
	d := &interfaceDictionary{values: map[string]string{}}
	tuple := regexp.MustCompile(`\('([^']+)',\s*'(ru|en|fr)',\s*'((?:[^']|'')*)'\)`)
	for _, name := range []string{"00010_common_translations.sql", "00011_menu_translations.sql", "00012_more_translations.sql", "00014_interface_localization.sql", "00015_gallery.sql", "00016_gallery_lightbox.sql", "00017_news.sql", "00018_library.sql", "00031_footer_credit.sql", "00032_remaining_archive.sql", "00033_question_editor.sql", "00034_question_screening.sql", "00035_user_management.sql", "00036_gallery_editor.sql", "00037_prayer_editor.sql", "00038_music_editor.sql", "00039_library_editor.sql", "00040_information_editor.sql"} {
		content, err := schema.MigrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.Split(string(content), "-- +goose Down")[0]
		for _, m := range tuple.FindAllStringSubmatch(up, -1) {
			d.values[m[2]+":"+m[1]] = strings.ReplaceAll(m[3], "''", "'")
		}
	}
	return d
}

func TestLocalizedPages(t *testing.T) {
	for _, lang := range []string{"ru", "en", "fr"} {
		for _, page := range []string{"index.html", "gallery.html", "talks.html", "question_form.html", "login.html", "news.html", "library.html"} {
			t.Run(lang+"/"+page, func(t *testing.T) {
				dictionary := dictionaryFromMigrations(t)
				trans := translator.NewTranslator(nil)
				trans.DB = dictionary
				engine := NewEngine(trans)
				var pageData any = map[string]any{"MainIconURL": "/icon.jpg"}
				if page == "talks.html" {
					pageData = viewmodel.TalkView{}
				}
				if page == "gallery.html" {
					pageData = viewmodel.GalleryView{Title: dictionary.values[lang+":menu.item.gallery"], TitleLang: lang}
				}
				if page == "login.html" {
					pageData = viewmodel.AuthView{BackURL: "/"}
				}
				if page == "news.html" {
					pageData = viewmodel.NewsView{Title: dictionary.values[lang+":menu.item.news"], Section: "all"}
				}
				if page == "library.html" {
					pageData = viewmodel.LibraryView{Title: dictionary.values[lang+":menu.item.lib"], Root: true, SearchAction: "/lib"}
				}
				data := viewmodel.PageContainer{
					Base: viewmodel.BaseData{CurrentLang: lang, CurrentPath: "/", MenuItems: []viewmodel.MenuItemView{{Label: "menu.item.home", Url: "/"}}},
					Page: pageData,
				}
				out := httptest.NewRecorder()
				engine.Render(out, page, data)
				body := out.Body.String()
				if out.Code != 200 {
					t.Fatalf("render status %d: %s", out.Code, body)
				}
				if !strings.Contains(body, fmt.Sprintf(`<html lang="%s">`, lang)) {
					t.Fatal("incorrect document language")
				}
				if !strings.Contains(body, dictionary.values[lang+":header.title"]) {
					t.Fatal("missing translated header")
				}
				if len(dictionary.missing) != 0 {
					t.Fatalf("missing translations: %v", dictionary.missing)
				}
				if lang != "ru" && regexp.MustCompile(`[А-Яа-яЁё]`).MatchString(body) {
					t.Fatal("Russian interface text remains on translated page")
				}
				if strings.Contains(body, "15 апреля 2026") || strings.Contains(body, `href="#"`) {
					t.Fatal("demo news remains")
				}
			})
		}
	}
}

func TestEmptyMenuAndOriginalQuestion(t *testing.T) {
	dictionary := dictionaryFromMigrations(t)
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	engine := NewEngine(trans)
	out := httptest.NewRecorder()
	engine.Render(out, "talks.html", viewmodel.PageContainer{
		Base: viewmodel.BaseData{CurrentLang: "en"},
		Page: viewmodel.TalkView{Talks: []viewmodel.QuestionView{{Question: "Вопрос", Answer: "Ответ", ContentLang: "ru"}}},
	})
	body := out.Body.String()
	if out.Code != 200 || !strings.Contains(body, "The menu is temporarily empty") || !strings.Contains(body, `<div lang="ru" class="text-gray-800 leading-relaxed italic`) || !strings.Contains(body, ">Ответ</div>") {
		t.Fatalf("fallback content did not render: %s", body)
	}
	if len(dictionary.missing) != 0 {
		t.Fatalf("missing translations: %v", dictionary.missing)
	}
}
