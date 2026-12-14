// Package music reads the preserved parish score catalogue.
package music

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Text map[string]string

func (t Text) In(lang string) string {
	if s := t[lang]; s != "" {
		return s
	}
	return t["ru"]
}

type Section struct {
	ID         int    `json:"id"`
	Title      Text   `json:"title"`
	LibraryURL string `json:"library_url"`
}
type Subsection struct {
	ID        int    `json:"id"`
	SectionID int    `json:"section_id"`
	Title     Text   `json:"title"`
	Body      string `json:"body"`
}
type Page struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}
type File struct {
	URL  string `json:"url"`
	Size int64  `json:"size"`
}
type Item struct {
	ID           int    `json:"id"`
	SubsectionID int    `json:"subsection_id"`
	Title        Text   `json:"title"`
	Kind         string `json:"kind"`
	FileURL      string `json:"file_url"`
	Format       string `json:"format"`
	Size         int64  `json:"size"`
	Pages        []Page `json:"pages"`
	MIDI         []File `json:"midi"`
	Description  Text   `json:"description"`
}
type Catalogue struct {
	Sections    []Section    `json:"sections"`
	Subsections []Subsection `json:"subsections"`
	Items       []Item       `json:"items"`
}
type Store struct{ Pool *pgxpool.Pool }

func (s Store) Load(ctx context.Context) (Catalogue, error) {
	var raw []byte
	err := s.Pool.QueryRow(ctx, `SELECT jsonb_build_object(
        'sections',(SELECT coalesce(jsonb_agg(s ORDER BY position DESC,id),'[]') FROM web.music_section s),
        'subsections',(SELECT coalesce(jsonb_agg(s ORDER BY position DESC,id),'[]') FROM web.music_subsection s),
        'items',(SELECT coalesce(jsonb_agg(i ORDER BY position DESC,id),'[]') FROM web.music_item i))`).Scan(&raw)
	var c Catalogue
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(raw, &c)
	return c, err
}
