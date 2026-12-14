package schedule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

var Moscow = func() *time.Location { l, _ := time.LoadLocation("Europe/Moscow"); return l }()
var ErrConflict = errors.New("schedule was changed by another editor")

type Service struct {
	Time string `json:"time"`
	Name string `json:"name"`
}
type Text struct {
	Title    string   `json:"title"`
	Notes    string   `json:"notes"`
	Services []string `json:"services"`
}
type Document struct {
	ID, Revision                         int64
	Kind, Date, Title, Notes, Hash, Lang string
	Published                            bool
	Services                             []Service
	Translations                         []Translation
}
type Translation struct {
	Locale, Status, Error, Model string
	Attempts                     int
	Text                         Text
	Usage                        json.RawMessage
}

func (d Document) Source() Text {
	t := Text{Title: d.Title, Notes: strings.ReplaceAll(d.Notes, "\r\n", "\n"), Services: []string{}}
	for _, s := range d.Services {
		t.Services = append(t.Services, s.Name)
	}
	return t
}
func (t Text) Hash() string {
	b, _ := json.Marshal(t)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func (d *Document) Validate() error {
	d.Title = strings.TrimSpace(d.Title)
	d.Notes = strings.ReplaceAll(strings.TrimSpace(d.Notes), "\r\n", "\n")
	if d.Kind != "day" && d.Kind != "intro" {
		return errors.New("Неверный тип записи")
	}
	if utf8.RuneCountInString(d.Title) > 300 || utf8.RuneCountInString(d.Notes) > 6000 {
		return errors.New("Слишком длинный заголовок или примечание")
	}
	if d.Kind == "intro" {
		if len(d.Services) > 0 || d.Date != "" {
			return errors.New("Общие пояснения не должны содержать дату и службы")
		}
		if d.Notes == "" {
			return errors.New("Заполните общие пояснения")
		}
	} else {
		date, err := time.Parse("2006-01-02", d.Date)
		if err != nil || date.Year() < 2000 || date.Year() > 2100 {
			return errors.New("Укажите дату между 2000 и 2100 годом")
		}
		if len(d.Services) > 20 {
			return errors.New("Не более 20 служб в день")
		}
		if len(d.Services) == 0 && d.Title == "" && d.Notes == "" {
			return errors.New("Добавьте службу или объявление об этом дне")
		}
		for i := range d.Services {
			s := &d.Services[i]
			s.Name = strings.TrimSpace(s.Name)
			if _, err := time.Parse("15:04", s.Time); err != nil || len(s.Time) != 5 {
				return fmt.Errorf("Проверьте время службы №%d", i+1)
			}
			if s.Name == "" || utf8.RuneCountInString(s.Name) > 500 {
				return fmt.Errorf("Заполните название службы №%d (до 500 символов)", i+1)
			}
		}
	}
	if d.Services == nil {
		d.Services = []Service{}
	}
	d.Hash = d.Source().Hash()
	return nil
}

func (d Document) Localized(locale string) Document {
	d.Lang = "ru"
	if locale == "ru" {
		return d
	}
	for _, tr := range d.Translations {
		if tr.Locale == locale && tr.Status == "ready" && len(tr.Text.Services) == len(d.Services) {
			d.Title, d.Notes, d.Lang = tr.Text.Title, tr.Text.Notes, locale
			d.Services = append([]Service(nil), d.Services...)
			for i := range d.Services {
				d.Services[i].Name = tr.Text.Services[i]
			}
			break
		}
	}
	return d
}
