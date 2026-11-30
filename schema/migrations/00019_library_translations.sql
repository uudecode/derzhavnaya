-- +goose Up
CREATE TABLE web.library_section_translation (
    section_id integer NOT NULL REFERENCES web.library_section(id),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    PRIMARY KEY (section_id,locale)
);
CREATE TABLE web.library_subsection_translation (
    subsection_id integer NOT NULL REFERENCES web.library_subsection(id),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    header text NOT NULL DEFAULT '',
    footer text NOT NULL DEFAULT '',
    PRIMARY KEY (subsection_id,locale)
);
CREATE TABLE web.library_document_translation (
    document_code text NOT NULL REFERENCES web.library_document(code),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    body text NOT NULL CHECK (btrim(body) <> ''),
    search_text text NOT NULL CHECK (btrim(search_text) <> ''),
    note text NOT NULL DEFAULT '',
    PRIMARY KEY (document_code,locale)
);
CREATE TABLE web.library_entry_translation (
    entry_id integer NOT NULL REFERENCES web.library_entry(id),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    search_text text NOT NULL DEFAULT '',
    PRIMARY KEY (entry_id,locale)
);
CREATE INDEX library_entry_translation_search_idx ON web.library_entry_translation
USING gin(to_tsvector('simple',title || ' ' || search_text));

INSERT INTO web.translation(key,lang,value) VALUES
('library.russian_archive', 'ru', 'Часть материалов пока доступна только на русском языке.'),
('library.russian_archive', 'en', 'Some materials are currently available only in Russian.'),
('library.russian_archive', 'fr', 'Certains documents ne sont actuellement disponibles qu’en russe.');

-- +goose Down
DELETE FROM web.translation WHERE key='library.russian_archive';
DROP TABLE web.library_entry_translation,web.library_document_translation,
           web.library_subsection_translation,web.library_section_translation;
