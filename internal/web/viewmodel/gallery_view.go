package viewmodel

import "html/template"

type GalleryLink struct {
	Title    string
	Lang     string
	URL      string
	CoverURL string
}

type GalleryPhoto struct {
	URL          string
	ThumbnailURL string
	Width        int32
	Height       int32
	Caption      string
	CaptionLang  string
	Alt          string
	AltLang      string
}

type GalleryView struct {
	Title           string
	TitleLang       string
	Description     template.HTML
	DescriptionLang string
	Trail           []GalleryLink
	Albums          []GalleryLink
	Photos          []GalleryPhoto
	PreviousURL     string
	NextURL         string
}
