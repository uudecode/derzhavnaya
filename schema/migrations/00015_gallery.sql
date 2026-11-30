-- +goose Up
-- +goose StatementBegin
ALTER TABLE web.gallery_category ADD COLUMN source_path text;
CREATE UNIQUE INDEX gallery_category_source_path_unique ON web.gallery_category(source_path) WHERE source_path IS NOT NULL;
ALTER TABLE web.gallery_category ADD COLUMN sort_order integer NOT NULL DEFAULT 0;
ALTER TABLE web.gallery_photo ADD COLUMN thumbnail_object_key text NOT NULL DEFAULT '';
ALTER TABLE web.gallery_photo ADD COLUMN width integer NOT NULL DEFAULT 0 CHECK (width >= 0);
ALTER TABLE web.gallery_photo ADD COLUMN height integer NOT NULL DEFAULT 0 CHECK (height >= 0);
ALTER TABLE web.gallery_photo ADD COLUMN source_index integer;
CREATE UNIQUE INDEX gallery_photo_source_unique ON web.gallery_photo(category_id, source_index) WHERE source_index IS NOT NULL;
ALTER TABLE web.gallery_photo_translation ADD COLUMN alt text NOT NULL DEFAULT '';
-- This article still belongs to the legacy site; it is not a v2 route.
UPDATE web.gallery_category_translation
SET description=replace(description, 'href="/svytany_derzhavnaya_history.html"', 'href="https://derzhavnaya.spb.ru/svytany_derzhavnaya_history.html"');

INSERT INTO web.translation(key, lang, value) VALUES
('gallery.empty', 'ru', 'В этом альбоме пока нет фотографий.'),
('gallery.empty', 'en', 'There are no photos in this album yet.'),
('gallery.empty', 'fr', 'Cet album ne contient pas encore de photos.'),
('gallery.albums', 'ru', 'Альбомы'), ('gallery.albums', 'en', 'Albums'), ('gallery.albums', 'fr', 'Albums'),
('gallery.photos', 'ru', 'Фотографии'), ('gallery.photos', 'en', 'Photos'), ('gallery.photos', 'fr', 'Photos'),
('gallery.open', 'ru', 'Открыть оригинал'), ('gallery.open', 'en', 'Open original'), ('gallery.open', 'fr', 'Ouvrir l’original'),
('gallery.previous', 'ru', 'Предыдущая страница'), ('gallery.previous', 'en', 'Previous page'), ('gallery.previous', 'fr', 'Page précédente'),
('gallery.next', 'ru', 'Следующая страница'), ('gallery.next', 'en', 'Next page'), ('gallery.next', 'fr', 'Page suivante'),
('gallery.navigation', 'ru', 'Навигация по галерее'), ('gallery.navigation', 'en', 'Gallery navigation'), ('gallery.navigation', 'fr', 'Navigation dans la galerie')
ON CONFLICT (key, lang) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM web.translation WHERE key LIKE 'gallery.%';
ALTER TABLE web.gallery_photo_translation DROP COLUMN alt;
DROP INDEX web.gallery_photo_source_unique;
ALTER TABLE web.gallery_photo DROP COLUMN source_index, DROP COLUMN thumbnail_object_key, DROP COLUMN width, DROP COLUMN height;
ALTER TABLE web.gallery_category DROP COLUMN source_path, DROP COLUMN sort_order;
-- +goose StatementEnd
