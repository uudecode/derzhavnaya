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
	ID               int    `json:"id"`
	SectionID        int    `json:"section_id"`
	Title            Text   `json:"title"`
	Body             string `json:"body"`
	BodyTranslations Text   `json:"body_translations,omitempty"`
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
	Audio        []File `json:"audio,omitempty"`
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
        'sections',(SELECT coalesce(jsonb_agg(s ORDER BY position DESC,id),'[]') FROM web.music_section s WHERE s.published),
        'subsections',(SELECT coalesce(jsonb_agg(s ORDER BY position DESC,id),'[]') FROM web.music_subsection s WHERE s.published AND EXISTS(SELECT 1 FROM web.music_section sec WHERE sec.id=s.section_id AND sec.published)),
        'items',(SELECT coalesce(jsonb_agg(i ORDER BY position DESC,id),'[]') FROM web.music_item i WHERE EXISTS(SELECT 1 FROM web.music_visible_item v WHERE v.id=i.id)))`).Scan(&raw)
	var c Catalogue
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(raw, &c)
	if err == nil {
		for i := range c.Subsections {
			if len(c.Subsections[i].BodyTranslations) == 0 {
				c.Subsections[i].BodyTranslations = nil
			}
		}
		for i := range c.Items {
			if len(c.Items[i].Audio) == 0 {
				c.Items[i].Audio = nil
			}
		}
	}
	return c, err
}
