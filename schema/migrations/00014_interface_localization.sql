-- +goose Up
-- +goose StatementBegin
-- Goose runs this migration in a transaction. Preserve the lowest ID when
-- duplicates are identical; conflicting translations require explicit review.
LOCK TABLE web.translation IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM web.translation
        GROUP BY key, lang HAVING count(DISTINCT value) > 1
    ) THEN
        RAISE EXCEPTION 'Conflicting interface translations: resolve duplicate key/lang values before migration 14';
    END IF;
END $$;

DELETE FROM web.translation duplicate
USING web.translation original
WHERE duplicate.key = original.key
  AND duplicate.lang = original.lang
  AND duplicate.id > original.id;

DROP INDEX web.idx_translation_key_and_lang;
ALTER TABLE web.translation
    ADD CONSTRAINT translation_key_lang_unique UNIQUE (key, lang);

INSERT INTO web.translation (key, lang, value) VALUES
    ('site.title', 'ru', 'Храм «Державная»'),
    ('site.title', 'en', 'Church of the Derzhavnaya Icon'),
    ('site.title', 'fr', 'Église de l’icône « Derzhavnaya »'),
    ('common.close', 'ru', 'Закрыть'),
    ('common.close', 'en', 'Close'),
    ('common.close', 'fr', 'Fermer'),
    ('menu.empty', 'ru', 'Меню временно пусто'),
    ('menu.empty', 'en', 'The menu is temporarily empty'),
    ('menu.empty', 'fr', 'Le menu est temporairement vide'),
    ('wisdom.quote', 'ru', '«Покаяние тогда истинно, когда человек твердо решит не возвращаться к греху»'),
    ('wisdom.quote', 'en', '“Repentance is true when a person firmly resolves not to return to sin.”'),
    ('wisdom.quote', 'fr', '« Le repentir est véritable lorsque l’on prend la ferme résolution de ne plus retourner au péché. »'),
    ('wisdom.author', 'ru', '— прп. Иосиф Оптинский'),
    ('wisdom.author', 'en', '— St Joseph of Optina'),
    ('wisdom.author', 'fr', '— Saint Joseph d’Optina'),
    ('footer.nika', 'ru', 'Ника'),
    ('footer.nika', 'en', 'Nika'),
    ('footer.nika', 'fr', 'Nika'),
    ('index.events_placeholder', 'ru', 'Здесь будут новости прихода.'),
    ('index.events_placeholder', 'en', 'Parish news will appear here.'),
    ('index.events_placeholder', 'fr', 'Les actualités de la paroisse seront publiées ici.')
ON CONFLICT (key, lang) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM web.translation WHERE key IN (
    'site.title', 'common.close', 'menu.empty', 'wisdom.quote',
    'wisdom.author', 'footer.nika', 'index.events_placeholder'
);
ALTER TABLE web.translation DROP CONSTRAINT translation_key_lang_unique;
CREATE INDEX idx_translation_key_and_lang ON web.translation(key, lang);
-- Identical duplicate rows are intentionally not recreated on rollback.
-- +goose StatementEnd
