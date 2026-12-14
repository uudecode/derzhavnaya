// Package legacy resolves links retained in imported parish content.
package legacy

import (
	_ "embed"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

//go:embed links.json
var catalogue []byte
var registry struct {
	Paths       map[string]string `json:"paths"`
	Sections    []int             `json:"sections"`
	Subsections map[string]int    `json:"subsections"`
}

func init() {
	if err := json.Unmarshal(catalogue, &registry); err != nil {
		panic(err)
	}
}

var currentRoute = regexp.MustCompile(`^/(?:news(?:/[1-9][0-9]*)?|talks(?:/[1-9][0-9]*)?|gallery(?:/[a-z0-9-]+)?|lib(?:/section/[1-9][0-9]*|/read/[a-z0-9-]+)?|music(?:/(?:section|item)/[1-9][0-9]*)?|relics(?:/[a-z0-9-]+)?|archive(?:/[a-f0-9]{16})?|search|schedule|thoughts|prayers|contacts|helios|history|ruined|pilgrims|lawyer(?:/common(?:/federal-law-125|/legal-positions)?)?)/?$`)

func OldHost(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return host == "derzhavnaya.spb.ru" || host == "www.derzhavnaya.spb.ru"
}

// Resolve accepts a URL belonging to the old site. Unknown destinations have no
// public link until their content has been migrated; their text is still shown.
func Resolve(u *url.URL) string {
	if u.Path == "/stan.html" || u.Path == "/stan2.html" {
		parent, _ := strconv.Atoi(u.Query().Get("parent"))
		if u.Path == "/stan2.html" {
			switch parent {
			case 10, 11, 12, 13, 15, 16:
				target := "/music/section/" + strconv.Itoa(parent)
				if strings.HasPrefix(u.Fragment, "_subsection") {
					target += "#" + u.Fragment
				}
				return target
			}
		}
		return "/music"
	}
	if u.Path == "/note/znam/derzhavnaya-kondak.html" {
		return "/music/item/79"
	}
	if registry.Paths[u.Path] == "" && currentRoute.MatchString(u.Path) {
		v := *u
		v.Scheme, v.Host, v.User = "", "", nil
		return v.String()
	}
	if u.Path == "/libary.html" || u.Path == "/libary2.html" || u.Path == "/libary.htm" {
		parent, _ := strconv.Atoi(u.Query().Get("parent"))
		for _, id := range registry.Sections {
			if id == parent {
				target := "/lib/section/" + strconv.Itoa(id)
				if sub, ok := strings.CutPrefix(u.Fragment, "_subsection"); ok && registry.Subsections[sub] == id {
					target += "?sub=" + sub
				}
				return target
			}
		}
		return "/lib"
	}
	if u.Path == "/talk.html" {
		id, err := strconv.Atoi(u.Query().Get("answer"))
		if err == nil && id > 0 {
			return "/talks/" + strconv.Itoa(id)
		}
		return "/talks"
	}
	if strings.HasPrefix(u.Path, "/talk/answer/") && strings.HasSuffix(u.Path, ".html") {
		id, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/talk/answer/"), ".html"))
		if err == nil && id > 0 {
			return "/talks/" + strconv.Itoa(id)
		}
	}
	target := registry.Paths[u.Path]
	if target == "" {
		return ""
	}
	if u.Fragment != "" && !strings.HasPrefix(target, "mailto:") {
		v, _ := url.Parse(target)
		v.Fragment = u.Fragment
		return v.String()
	}
	return target
}

// PublicURL leaves current relative routes, external sites and mail links alone.
func PublicURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "") && OldHost(u) {
		return Resolve(u)
	}
	if u.Scheme == "" && u.Host == "" && (registry.Paths[u.Path] != "" || u.Path == "/stan.html" || u.Path == "/stan2.html" || u.Path == "/note/znam/derzhavnaya-kondak.html") {
		return Resolve(u)
	}
	return raw
}

// RewriteHTML is a final rendering guard shared by all content types. Unchanged
// tokens are copied verbatim, preserving text, whitespace, scripts and markup.
func RewriteHTML(raw string) string {
	z := html.NewTokenizer(strings.NewReader(raw))
	var out strings.Builder
	var anchors []bool
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		original := string(z.Raw())
		if kind == html.EndTagToken {
			token := z.Token()
			if token.Data == "a" && len(anchors) > 0 {
				replaced := anchors[len(anchors)-1]
				anchors = anchors[:len(anchors)-1]
				if replaced {
					out.WriteString("</span>")
					continue
				}
			}
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			out.WriteString(original)
			continue
		}
		token := z.Token()
		changed := false
		inactiveAnchor := false
		attrs := token.Attr[:0]
		for _, a := range token.Attr {
			if a.Key == "href" || a.Key == "src" || a.Key == "poster" {
				target := PublicURL(a.Val)
				if target != a.Val {
					changed = true
					if target == "" {
						inactiveAnchor = token.Data == "a" && a.Key == "href"
						continue
					}
					a.Val = target
				}
			}
			attrs = append(attrs, a)
		}
		if token.Data == "a" {
			if kind == html.StartTagToken {
				anchors = append(anchors, inactiveAnchor)
			}
			if inactiveAnchor {
				token.Data = "span"
			}
		}
		if changed {
			token.Attr = attrs
			out.WriteString(token.String())
		} else {
			out.WriteString(original)
		}
	}
	return out.String()
}
