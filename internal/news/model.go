package news

import (
	"errors"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrConflict = errors.New("news changed by another editor")

const Church = "ОБЩЕЦЕРКОВНЫЕ"
const Site = "НОВОСТИ САЙТА"

type Document struct {
	ID, Revision             int64
	Date, Body, URL, Chapter string
	Published                bool
	Translations             []Translation
}
type Translation struct {
	Locale, Status, Body, Error string
	Attempts                    int
}

var policy = func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(true)
	p.AllowElements("p", "div", "b", "strong", "i", "em", "br", "ul", "ol", "li", "h2", "h3", "blockquote")
	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^https://[^\s]+$`)).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	return p
}()

func Clean(raw string) string { return policy.Sanitize(raw) }
func fragment(raw string) (*html.Node, error) {
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(raw), root)
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		root.AppendChild(n)
	}
	return root, nil
}
func plain(n *html.Node) string {
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
	}
	visit(n)
	return b.String()
}
func (d Document) Summary() string {
	n, e := fragment(d.Body)
	if e != nil {
		return ""
	}
	r := []rune(strings.Join(strings.Fields(plain(n)), " "))
	if len(r) > 150 {
		return string(r[:150]) + "…"
	}
	return string(r)
}
func (d *Document) Validate() error {
	date, err := time.Parse("2006-01-02", d.Date)
	if err != nil || date.Year() < 1900 || date.Year() > 2100 {
		return errors.New("Укажите дату между 1900 и 2100 годом")
	}
	if d.Chapter != Church && d.Chapter != Site {
		return errors.New("Выберите раздел новости")
	}
	if !utf8.ValidString(d.Body) || len(d.Body) > 60000 {
		return errors.New("Текст слишком длинный (не более 60 КБ)")
	}
	d.Body = strings.TrimSpace(Clean(strings.ReplaceAll(d.Body, "\r\n", "\n")))
	n, err := fragment(d.Body)
	if err != nil || strings.TrimSpace(plain(n)) == "" {
		return errors.New("Добавьте текст новости")
	}
	d.URL = strings.TrimSpace(d.URL)
	if d.URL != "" {
		u, e := url.Parse(d.URL)
		if e != nil || u.User != nil || strings.ContainsAny(d.URL, "\\\r\n\x00") || len(d.URL) > 255 || !((u.Scheme == "https" || u.Scheme == "http") && u.Host != "" || u.Scheme == "" && u.Host == "" && strings.HasPrefix(d.URL, "/") && !strings.HasPrefix(d.URL, "//")) {
			return errors.New("Ссылка должна начинаться с https://, http:// или /")
		}
	}
	return nil
}
