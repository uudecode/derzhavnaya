-- +goose Up
INSERT INTO web.translation(key, lang, value) VALUES
('gallery.lightbox.view', 'ru', 'Увеличить фотографию'),
('gallery.lightbox.view', 'en', 'Enlarge photo'),
('gallery.lightbox.view', 'fr', 'Agrandir la photo'),
('gallery.lightbox.close', 'ru', 'Закрыть'),
('gallery.lightbox.close', 'en', 'Close'),
('gallery.lightbox.close', 'fr', 'Fermer'),
('gallery.lightbox.previous', 'ru', 'Предыдущая фотография'),
('gallery.lightbox.previous', 'en', 'Previous photo'),
('gallery.lightbox.previous', 'fr', 'Photo précédente'),
('gallery.lightbox.next', 'ru', 'Следующая фотография'),
('gallery.lightbox.next', 'en', 'Next photo'),
('gallery.lightbox.next', 'fr', 'Photo suivante'),
('gallery.lightbox.loading', 'ru', 'Загрузка фотографии…'),
('gallery.lightbox.loading', 'en', 'Loading photo…'),
('gallery.lightbox.loading', 'fr', 'Chargement de la photo…'),
('gallery.lightbox.error', 'ru', 'Не удалось загрузить фотографию. Попробуйте открыть оригинал.'),
('gallery.lightbox.error', 'en', 'Could not load the photo. Try opening the original.'),
('gallery.lightbox.error', 'fr', 'Impossible de charger la photo. Essayez d’ouvrir l’original.')
ON CONFLICT (key, lang) DO NOTHING;

-- +goose Down
DELETE FROM web.translation WHERE key IN (
    'gallery.lightbox.view', 'gallery.lightbox.close', 'gallery.lightbox.previous',
    'gallery.lightbox.next', 'gallery.lightbox.loading', 'gallery.lightbox.error'
);
