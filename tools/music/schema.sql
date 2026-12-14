CREATE TABLE web.music_section (
    id integer PRIMARY KEY,
    position integer NOT NULL,
    title jsonb NOT NULL CHECK (title ?& ARRAY['ru','en','fr']),
    library_url text NOT NULL DEFAULT ''
);
CREATE TABLE web.music_subsection (
    id integer PRIMARY KEY,
    section_id integer NOT NULL REFERENCES web.music_section,
    position integer NOT NULL,
    title jsonb NOT NULL CHECK (title ?& ARRAY['ru','en','fr']),
    body text NOT NULL DEFAULT ''
);
CREATE TABLE web.music_item (
    id integer PRIMARY KEY,
    subsection_id integer NOT NULL REFERENCES web.music_subsection,
    position integer NOT NULL,
    title jsonb NOT NULL CHECK (title ?& ARRAY['ru','en','fr']),
    kind text NOT NULL CHECK (kind IN ('score','article','external')),
    file_url text NOT NULL,
    format text NOT NULL DEFAULT '',
    size bigint NOT NULL DEFAULT 0 CHECK (size >= 0),
    pages jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(pages) = 'array'),
    midi jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(midi) = 'array'),
    description jsonb NOT NULL DEFAULT '{}',
    source_path text NOT NULL,
    source_sha256 text NOT NULL
);
CREATE INDEX music_subsection_section ON web.music_subsection(section_id);
CREATE INDEX music_item_subsection ON web.music_item(subsection_id);
