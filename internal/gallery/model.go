package gallery

import (
	"Derzhavnaya/internal/news"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrConflict = errors.New("Запись уже изменена в другом окне. Обновите страницу и сравните изменения.")
var ErrTree = errors.New("Нельзя поместить альбом в себя или в свой вложенный альбом.")
var ErrNotEmpty = errors.New("Удалить можно только пустой альбом без вложенных альбомов. Чтобы скрыть всё содержимое, снимите отметку публикации.")

type Translation struct {
	Locale, Status, Title, Description, Caption, Alt string
	Attempts                                         int
}
type Album struct {
	ID, ParentID, Revision, CoverID int64
	Sort, PhotoCount, Children      int
	Code, Title, Description        string
	Published                       bool
	Translations                    []Translation
}
type Photo struct {
	ID, AlbumID, Revision int64
	Sort, Width, Height   int
	Key, Caption, Alt     string
	Published             bool
	Translations          []Translation
}
type Text struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Caption     string `json:"caption"`
	Alt         string `json:"alt"`
}

func (a Album) Text() Text    { return Text{Title: a.Title, Description: a.Description} }
func (p Photo) Text() Text    { return Text{Caption: p.Caption, Alt: p.Alt} }
func (t Text) Source() string { b, _ := json.Marshal(t); return string(b) }
func valid(s string, max int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && len(s) <= max
}
func (a *Album) Validate() error {
	a.Title = strings.TrimSpace(a.Title)
	if a.Title == "" || !valid(a.Title, 1000) || !valid(a.Description, 40000) || a.ParentID < 0 || a.CoverID < 0 || a.Sort < -1000000 || a.Sort > 1000000 {
		return errors.New("Проверьте название, описание и порядок альбома.")
	}
	a.Description = strings.TrimSpace(news.Clean(strings.ReplaceAll(a.Description, "\r\n", "\n")))
	return nil
}
func (p *Photo) Validate() error {
	p.Caption = strings.TrimSpace(p.Caption)
	p.Alt = strings.TrimSpace(p.Alt)
	if !valid(p.Caption, 6000) || !valid(p.Alt, 2000) || p.Sort < -1000000 || p.Sort > 1000000 {
		return errors.New("Подпись или описание слишком длинные; проверьте порядок фотографии.")
	}
	return nil
}
