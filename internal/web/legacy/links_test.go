package legacy

import (
	"strings"
	"testing"
)

func TestPublicLinks(t *testing.T) {
	for raw, want := range map[string]string{
		"https://derzhavnaya.spb.ru/svytany.html": "/relics",
		"/svytany4.html": "/relics/sovereign-icon",
		"/svytany2.html": "/relics/sovereign-history",
		"https://derzhavnaya.spb.ru/relics/alexei-icon": "/relics/alexei-icon",
		"/stan.html": "/music",
		"https://derzhavnaya.spb.ru/stan2.html?parent=15#_subsection25": "/music/section/15#_subsection25",
		"/stan2.html?parent=12":                                              "/music/section/12",
		"https://derzhavnaya.spb.ru/music/item/79":                           "/music/item/79",
		"/note/znam/derzhavnaya-kondak.html":                                 "/music/item/79",
		"https://derzhavnaya.spb.ru/rh.html":                                 "/ruined",
		"https://derzhavnaya.spb.ru/ruined":                                  "/ruined",
		"https://derzhavnaya.spb.ru/history.html":                            "/history",
		"https://derzhavnaya.spb.ru/history":                                 "/history",
		"https://derzhavnaya.spb.ru/news/42":                                 "/news/42",
		"https://derzhavnaya.spb.ru/contact.html":                            "/contacts",
		"https://derzhavnaya.spb.ru/road.html":                               "/helios",
		"https://derzhavnaya.spb.ru/contacts":                                "/contacts",
		"https://derzhavnaya.spb.ru/helios":                                  "/helios",
		"http://www.derzhavnaya.spb.ru/libary2.html?parent=10#_subsection36": "/lib/section/10?sub=36",
		"//DERZHAVNAYA.SPB.RU/pelerinage.html":                               "/pilgrims",
		"/libary.html":                                                       "/lib",
		"https://derzhavnaya.spb.ru/pray_for/":                               "/prayers",
		"https://derzhavnaya.spb.ru/unknown.html":                            "",
		"https://derzhavnaya.spb.ru/talk.html?answer=108":                    "/talks/108",
		"https://media.derzhavnaya.spb.ru/gallery/a.jpg":                     "https://media.derzhavnaya.spb.ru/gallery/a.jpg",
		"https://example.org/?x=derzhavnaya.spb.ru":                          "https://example.org/?x=derzhavnaya.spb.ru",
		"mailto:mail@derzhavnaya.spb.ru":                                     "mailto:mail@derzhavnaya.spb.ru",
		"/news?year=2020":                                                    "/news?year=2020",
		"#note":                                                              "#note",
	} {
		if got := PublicURL(raw); got != want {
			t.Errorf("%s: %q != %q", raw, got, want)
		}
	}
}
func TestRewritePreservesTextAndUnrelatedMarkup(t *testing.T) {
	prefix := `<!DOCTYPE html><html><head><script>const x = "<a href='https://derzhavnaya.spb.ru/'>";</script></head><body><p class='keep'>Text &amp; space `
	suffix := `</p><a href="https://example.org/a">external</a><img src="https://media.derzhavnaya.spb.ru/a.jpg"></body></html>`
	raw := prefix + `<a href="https://derzhavnaya.spb.ru/pelerinage.html">Pilgrims</a> <a href="https://derzhavnaya.spb.ru/unknown.html">Historical citation</a>` + suffix
	want := prefix + `<a href="/pilgrims">Pilgrims</a> <span>Historical citation</span>` + suffix
	if got := RewriteHTML(raw); got != want {
		t.Fatalf("Unexpected rewrite: %s", got)
	}
	for path, target := range registry.Paths {
		if path == "/libary2.html" || path == "/libary.html" || path == "/libary.htm" {
			continue
		}
		if got := PublicURL("https://derzhavnaya.spb.ru" + path); got != target {
			t.Errorf("%s: %s", path, got)
		}
		if strings.Contains(target, "https://derzhavnaya.spb.ru/") {
			t.Fatal("Registry targets retired site")
		}
	}
}
