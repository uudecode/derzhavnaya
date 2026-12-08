package viewmodel

import "html/template"

type InformationView struct {
	Title, ContentLang, Section, SourceURL string
	Translated                             bool
	Body                                   template.HTML
	Trail, Contents                        []LibraryLink
}

func (v InformationView) ActiveMenuURL() string { return "/" + v.Section }
