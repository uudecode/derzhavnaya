package viewmodel

import "html/template"

type LibraryLink struct {
	Title, URL, Lang string
	Count            int32
}
type LibraryItem struct {
	Lang, SubsectionLang                                                    string
	Title, URL, Kind, Format, Size, Excerpt, SubsectionTitle, SubsectionURL string
}
type LibraryView struct {
	TitleLang, ContentLang, TranslationNote                      string
	Title, Search, SearchAction, PreviousURL, NextURL, SourceURL string
	SectionID, SubsectionID                                      int32
	Root, Reader, RussianNotice                                  bool
	Sections, Subsections, Trail, Contents                       []LibraryLink
	Items                                                        []LibraryItem
	Body, Header, Footer                                         template.HTML
}

// ActiveMenuURL follows the content section even when its URL is under /lib.
func (v LibraryView) ActiveMenuURL() string {
	if v.SectionID == 13 {
		return "/thoughts"
	}
	return "/lib"
}
