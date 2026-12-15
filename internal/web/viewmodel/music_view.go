package viewmodel

import (
	"Derzhavnaya/internal/music"
	"html/template"
)

type MusicItem struct {
	ID                                                                  int
	Title, OriginalTitle, URL, FileURL, Kind, Format, Size, Description string
	SectionTitle, SectionURL                                            string
	Pages                                                               []music.Page
	MIDI                                                                []music.File
	Audio                                                               []music.File
}
type MusicGroup struct {
	ID       int
	Title    string
	BodyLang string
	Body     template.HTML
	Items    []MusicItem
}
type MusicView struct {
	Title, Search, SearchAction, LibraryURL string
	Root, Searching, Foreign                bool
	Sections, Trail                         []LibraryLink
	Groups                                  []MusicGroup
	Results                                 []MusicItem
	Item                                    *MusicItem
}

func (v MusicView) ActiveMenuURL() string { return "/music" }
