-- +goose Up
-- +goose StatementBegin
UPDATE web.menu_item SET is_active = false WHERE url = '/calendar';

INSERT INTO web.translation (key, lang, value) VALUES
    ('footer.developer', 'ru', 'Разработка сайта'),
    ('footer.developer', 'en', 'Website development'),
    ('footer.developer', 'fr', 'Réalisation du site')
ON CONFLICT (key, lang) DO UPDATE SET value = EXCLUDED.value;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE web.menu_item SET is_active = true WHERE url = '/calendar';
DELETE FROM web.translation WHERE key = 'footer.developer';
-- +goose StatementEnd
