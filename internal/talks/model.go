package talks

import (
	"errors"
	"html"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
)

var ErrConflict = errors.New("question changed by another editor")
var ErrRate = errors.New("submission rate exceeded")
var plainPolicy = bluemonday.StrictPolicy()
var policy = bluemonday.UGCPolicy()

func Clean(s string) string { return policy.Sanitize(s) }
func Text(s string) string  { return html.UnescapeString(plainPolicy.Sanitize(s)) }

type Document struct {
	ID, Revision                                       int64
	Name, Email, Question, Answer, DateQ, DateA, State string
	Translations                                       []Translation
	ScreeningStatus, ScreeningVerdict, ScreeningReason string
}

func (d Document) ScreeningLabel() string {
	switch d.ScreeningStatus {
	case "pending", "working":
		return "Проверка на спам ожидается"
	case "error":
		return "Проверка на спам не удалась — проверьте вручную"
	case "stale":
		return "Текст изменён — прежняя оценка ИИ не применяется"
	case "ready":
		switch d.ScreeningVerdict {
		case "suspicious":
			return "Подозрительный вопрос · оценка ИИ"
		case "clear":
			return "Признаков спама не найдено · оценка ИИ"
		default:
			return "ИИ затрудняется оценить — проверьте вручную"
		}
	}
	return ""
}

type Translation struct {
	Locale, Status, Name, Question, Answer, Error string
	Attempts                                      int
}

func (d Document) Summary() string {
	r := []rune(strings.Join(strings.Fields(Text(d.Question)), " "))
	if len(r) > 160 {
		return string(r[:160]) + "…"
	}
	return string(r)
}
func (d Document) Validate() error {
	for _, s := range []string{d.Name, d.Email, d.Question, d.Answer} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return errors.New("Проверьте текст: недопустимые символы")
		}
	}
	if utf8.RuneCountInString(d.Name) > 255 || utf8.RuneCountInString(d.Email) > 255 {
		return errors.New("Имя или почта слишком длинные")
	}
	if len(d.Question) > 200000 || len(d.Answer) > 200000 {
		return errors.New("Текст слишком длинный (не более 200 КБ на поле)")
	}
	if strings.TrimSpace(Text(d.Question)) == "" {
		return errors.New("Добавьте текст вопроса")
	}
	if d.State != "pending" && d.State != "hidden" && d.State != "published" {
		return errors.New("Выберите состояние вопроса")
	}
	if d.State == "published" && strings.TrimSpace(Text(d.Answer)) == "" {
		return errors.New("Для публикации нужен ответ священника")
	}
	if d.DateA != "" {
		v, e := time.Parse("2006-01-02", d.DateA)
		if e != nil || v.Year() < 1900 || v.Year() > 2100 {
			return errors.New("Проверьте дату ответа")
		}
	}
	return nil
}
func ValidSubmission(name, email, question string) bool {
	if !utf8.ValidString(name+email+question) || strings.ContainsRune(name+email+question, 0) {
		return false
	}
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 120 || utf8.RuneCountInString(question) > 10000 || utf8.RuneCountInString(strings.TrimSpace(question)) < 5 || len(email) > 254 {
		return false
	}
	if email != "" {
		a, e := mail.ParseAddress(email)
		if e != nil || a.Address != email {
			return false
		}
	}
	return true
}
