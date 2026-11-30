package viewmodel

import "html/template"

type NewsItem struct {
	URL, Date, DateISO, SectionKey, BodyLang, MoreURL string
	Body                                              template.HTML
	Original                                          bool
}

type NewsView struct {
	Title                         string
	Items                         []NewsItem
	Years                         []int32
	Year                          int32
	Section, PreviousURL, NextURL string
	Detail                        bool
}
