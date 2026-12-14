package render

import (
	"github.com/microcosm-cc/bluemonday"
	"regexp"
)

// Rich historical articles need footnotes, tables and illustrations. Imported
// styles and executable markup are never trusted, even after offline cleanup.
func libraryPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowStandardURLs()
	p.AllowElements("p", "br", "div", "span", "b", "strong", "i", "em", "u", "s", "sup", "sub", "blockquote", "pre", "code", "ul", "ol", "li", "dl", "dt", "dd", "hr", "h1", "h2", "h3", "h4", "h5", "h6", "table", "thead", "tbody", "tfoot", "tr", "td", "th", "caption")
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^[\pL\pN_.:-]+$`)).Globally()
	p.AllowAttrs("href").OnElements("a")
	p.AllowElements("figure", "figcaption")
	p.AllowAttrs("data-gallery-photo").Matching(regexp.MustCompile(`^$`)).OnElements("a")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^https://media\.derzhavnaya\.spb\.ru/library/[a-f0-9]{64}\.(jpg|jpeg|png|gif|webp)$`)).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	p.AllowAttrs("loading").Matching(regexp.MustCompile(`^lazy$`)).OnElements("img")
	p.AllowAttrs("colspan", "rowspan").Matching(regexp.MustCompile(`^[1-9][0-9]?$|^100$`)).OnElements("td", "th")
	return p
}

var LibraryPolicy = libraryPolicy()
var ArchivePolicy = func() *bluemonday.Policy {
	p := libraryPolicy()
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^https://media\.derzhavnaya\.spb\.ru/library/[a-f0-9]{64}\.(mp4|mp3)$`)).OnElements("video", "audio")
	p.AllowAttrs("controls").OnElements("video", "audio")
	p.AllowAttrs("preload").Matching(regexp.MustCompile(`^none$`)).OnElements("video", "audio")
	return p
}()
