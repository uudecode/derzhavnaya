CREATE TABLE web.information_page (
    path text PRIMARY KEY,
    section text NOT NULL CHECK (section IN ('pilgrims','lawyer')),
    source_path text NOT NULL UNIQUE,
    source_sha256 text NOT NULL CHECK (source_sha256 ~ '^[0-9a-f]{64}$'),
    title text NOT NULL CHECK (btrim(title) <> ''),
    body text NOT NULL CHECK (btrim(body) <> '')
);
CREATE TABLE web.information_page_translation (
    page_path text NOT NULL REFERENCES web.information_page(path),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    source_sha256 text NOT NULL,
    title text NOT NULL CHECK (btrim(title) <> ''),
    body text NOT NULL CHECK (btrim(body) <> ''),
    PRIMARY KEY (page_path,locale)
);
