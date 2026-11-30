package render

import (
	"encoding/json"
	"html/template"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
)

type archiveText struct{ Title, Description, Caption, Alt string }
type archivePhoto struct {
	ObjectKey          string `json:"object_key"`
	ThumbnailObjectKey string `json:"thumbnail_object_key"`
	Width, Height      int32
	Translations       map[string]archiveText
}
type archiveCategory struct {
	Code         string
	ParentCode   *string `json:"parent_code"`
	Translations map[string]archiveText
	Photos       []archivePhoto
}

// Render the real imported archive with the actual migration dictionary. Set
// GALLERY_PREVIEW_DIR to export these rendered pages for local visual review.
func TestGalleryArchive(t *testing.T) {
	raw, err := os.ReadFile("../../../data/gallery/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var archive struct{ Categories []archiveCategory }
	if err = json.Unmarshal(raw, &archive); err != nil {
		t.Fatal(err)
	}
	if len(archive.Categories) == 0 {
		t.Fatal("gallery catalogue is empty")
	}
	for _, category := range archive.Categories {
		for _, lang := range []string{"ru", "en", "fr"} {
			text, ok := category.Translations[lang]
			if !ok || text.Title == "" || (category.Translations["ru"].Description != "" && text.Description == "") {
				t.Fatalf("incomplete category translation: %s/%s", category.Code, lang)
			}
			for i, photo := range category.Photos {
				text, ok := photo.Translations[lang]
				if !ok || (photo.Translations["ru"].Caption != "" && text.Caption == "") || (photo.Translations["ru"].Alt != "" && text.Alt == "") {
					t.Fatalf("incomplete photo translation: %s/%d/%s", category.Code, i, lang)
				}
			}
		}
	}
	dictionary := dictionaryFromMigrations(t)
	trans := translator.NewTranslator(nil)
	trans.DB = dictionary
	engine := NewEngine(trans)
	preview := os.Getenv("GALLERY_PREVIEW_DIR")
	byCode := map[string]archiveCategory{}
	for _, c := range archive.Categories {
		byCode[c.Code] = c
	}
	choose := func(tr map[string]archiveText, lang string) (archiveText, string) {
		if value, ok := tr[lang]; ok {
			return value, lang
		}
		return tr["ru"], "ru"
	}
	media := func(key string) string {
		if key == "" {
			return ""
		}
		return "https://media.derzhavnaya.spb.ru/" + key
	}
	for _, lang := range []string{"ru", "en", "fr"} {
		for _, category := range append([]archiveCategory{{}}, archive.Categories...) {
			view := viewmodel.GalleryView{Title: dictionary.values[lang+":menu.item.gallery"], TitleLang: lang}
			if category.Code != "" {
				text, textLang := choose(category.Translations, lang)
				view.Title, view.TitleLang = text.Title, textLang
				view.Description, view.DescriptionLang = template.HTML(UgcPolicy.Sanitize(text.Description)), textLang
				current := category
				for {
					ct, cl := choose(current.Translations, lang)
					view.Trail = append([]viewmodel.GalleryLink{{Title: ct.Title, Lang: cl, URL: "/gallery/" + current.Code}}, view.Trail...)
					if current.ParentCode == nil {
						break
					}
					current = byCode[*current.ParentCode]
				}
				for i, p := range category.Photos {
					if i == 36 {
						view.NextURL = "/gallery/" + category.Code + "?page=2"
						break
					}
					text, textLang := choose(p.Translations, lang)
					alt := text.Alt
					if alt == "" {
						alt = text.Caption
					}
					view.Photos = append(view.Photos, viewmodel.GalleryPhoto{URL: media(p.ObjectKey), ThumbnailURL: media(p.ThumbnailObjectKey), Width: p.Width, Height: p.Height, Caption: text.Caption, CaptionLang: textLang, Alt: alt, AltLang: textLang})
				}
			}
			for _, child := range archive.Categories {
				if (child.ParentCode == nil && category.Code == "") || (child.ParentCode != nil && *child.ParentCode == category.Code) {
					text, textLang := choose(child.Translations, lang)
					cover := ""
					if len(child.Photos) > 0 {
						cover = media(child.Photos[0].ThumbnailObjectKey)
					}
					view.Albums = append(view.Albums, viewmodel.GalleryLink{Title: text.Title, Lang: textLang, URL: "/gallery/" + child.Code, CoverURL: cover})
				}
			}
			out := httptest.NewRecorder()
			engine.Render(out, "gallery.html", viewmodel.PageContainer{Base: viewmodel.BaseData{CurrentLang: lang, CurrentPath: "/gallery", MenuItems: []viewmodel.MenuItemView{{Label: "menu.item.home", Url: "/", Icon: "🏠"}, {Label: "menu.item.gallery", Url: "/gallery", Icon: "📸"}}}, Page: view})
			if out.Code != 200 || strings.Contains(out.Body.String(), "ZgotmplZ") {
				t.Fatalf("render failed for %s/%s", lang, category.Code)
			}
			if preview != "" {
				dir := filepath.Join(preview, lang)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				name := category.Code
				if name == "" {
					name = "index"
				}
				if err := os.WriteFile(filepath.Join(dir, name+".html"), out.Body.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if len(dictionary.missing) > 0 {
		t.Fatalf("missing UI translations: %v", dictionary.missing)
	}
}
