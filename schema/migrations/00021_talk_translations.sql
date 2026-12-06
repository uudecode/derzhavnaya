-- +goose Up
CREATE TABLE web.talk_translation (
    talk_id integer NOT NULL REFERENCES public.hram_talk(id) ON DELETE CASCADE,
    locale text NOT NULL CHECK (locale IN ('en', 'fr')),
    source_name text NOT NULL,
    source_question text NOT NULL,
    source_answer text NOT NULL,
    name text NOT NULL,
    question text NOT NULL,
    answer text NOT NULL,
    PRIMARY KEY (talk_id, locale),
    CHECK (btrim(source_name) = '' OR btrim(name) <> ''),
    CHECK (btrim(source_question) = '' OR btrim(question) <> ''),
    CHECK (btrim(source_answer) = '' OR btrim(answer) <> '')
);

-- +goose Down
DROP TABLE web.talk_translation;
