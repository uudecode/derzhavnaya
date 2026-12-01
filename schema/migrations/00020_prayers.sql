-- +goose Up
CREATE TABLE web.prayer_list (
    kind text PRIMARY KEY CHECK (kind IN ('living','departed')),
    source_path text NOT NULL UNIQUE,
    source_sha256 text NOT NULL CHECK (source_sha256 ~ '^[0-9a-f]{64}$')
);
CREATE TABLE web.prayer_entry (
    code text PRIMARY KEY,
    list_kind text NOT NULL REFERENCES web.prayer_list(kind),
    source_line integer NOT NULL CHECK (source_line > 0),
    entry_type text NOT NULL CHECK (entry_type IN ('name','heading')),
    original_text text NOT NULL CHECK (btrim(original_text) <> ''),
    UNIQUE (list_kind,source_line)
);
CREATE TABLE web.prayer_entry_translation (
    entry_code text NOT NULL REFERENCES web.prayer_entry(code),
    locale text NOT NULL CHECK (locale IN ('en','fr')),
    text text NOT NULL CHECK (btrim(text) <> ''),
    PRIMARY KEY (entry_code,locale)
);

INSERT INTO web.translation(key,lang,value) VALUES
('prayers.intro', 'ru', 'На этой странице мы помещаем имена тех, кто очень нуждается в молитве.'),
('prayers.intro', 'en', 'Here we list the names of those who are especially in need of prayer.'),
('prayers.intro', 'fr', 'Nous inscrivons ici les noms de ceux qui ont particulièrement besoin de nos prières.'),
('prayers.living', 'ru', 'О здравии'),
('prayers.living', 'en', 'For the living'),
('prayers.living', 'fr', 'Pour les vivants'),
('prayers.departed', 'ru', 'О упокоении'),
('prayers.departed', 'en', 'For the departed'),
('prayers.departed', 'fr', 'Pour les défunts'),
('prayers.empty', 'ru', 'Список пока не опубликован.'),
('prayers.empty', 'en', 'The list has not yet been published.'),
('prayers.empty', 'fr', 'La liste n’a pas encore été publiée.'),
('prayers.names', 'ru', 'Имена сохранены в написании старого сайта.'),
('prayers.names', 'en', 'The original Russian spelling is shown beneath each transliterated name.'),
('prayers.names', 'fr', 'La graphie russe d’origine figure sous chaque nom transcrit.'),
('prayers.source', 'ru', 'Страница старого сайта'),
('prayers.source', 'en', 'Page on the former website'),
('prayers.source', 'fr', 'Page de l’ancien site');

-- +goose Down
DROP TABLE web.prayer_entry_translation,web.prayer_entry,web.prayer_list;
DELETE FROM web.translation WHERE key LIKE 'prayers.%';
