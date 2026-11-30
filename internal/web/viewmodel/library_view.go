package viewmodel

import "html/template"

type LibraryLink struct {
	Title, URL string
	Count      int32
}
type LibraryItem struct {
	Title, URL, Kind, Format, Size, Excerpt, SubsectionTitle, SubsectionURL string
}
type LibraryView struct {
	Title, Search, SearchAction, PreviousURL, NextURL, SourceURL string
	SectionID, SubsectionID                                      int32
	Root, Reader, RussianNotice                                  bool
	Sections, Subsections, Trail, Contents                       []LibraryLink
	Items                                                        []LibraryItem
	Body, Header, Footer                                         template.HTML
}
