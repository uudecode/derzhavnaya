-- +goose Up
CREATE TABLE web.news_translation (
    news_id integer NOT NULL REFERENCES public.hram_news(id) ON DELETE CASCADE,
    locale text NOT NULL CHECK (locale IN ('en', 'fr')),
    source_news text NOT NULL,
    body text NOT NULL,
    PRIMARY KEY (news_id, locale)
);
CREATE INDEX hram_news_date_id_idx ON public.hram_news(data DESC NULLS LAST, id DESC);

INSERT INTO web.translation(key, lang, value) VALUES
('news.all', 'ru', 'Все новости'), ('news.all', 'en', 'All news'), ('news.all', 'fr', 'Toutes les actualités'),
('news.church', 'ru', 'Церковные новости'), ('news.church', 'en', 'Church news'), ('news.church', 'fr', 'Vie de l’Église'),
('news.site', 'ru', 'Новости сайта'), ('news.site', 'en', 'Website news'), ('news.site', 'fr', 'Actualités du site'),
('news.year', 'ru', 'Год'), ('news.year', 'en', 'Year'), ('news.year', 'fr', 'Année'),
('news.years', 'ru', 'Все годы'), ('news.years', 'en', 'All years'), ('news.years', 'fr', 'Toutes les années'),
('news.section', 'ru', 'Раздел'), ('news.section', 'en', 'Section'), ('news.section', 'fr', 'Rubrique'),
('news.filter', 'ru', 'Показать'), ('news.filter', 'en', 'Show'), ('news.filter', 'fr', 'Afficher'),
('news.empty', 'ru', 'Новостей за выбранный период нет.'), ('news.empty', 'en', 'No news for the selected period.'), ('news.empty', 'fr', 'Aucune actualité pour la période sélectionnée.'),
('news.more', 'ru', 'Подробнее'), ('news.more', 'en', 'Read more'), ('news.more', 'fr', 'En savoir plus'),
('news.permalink', 'ru', 'Ссылка на новость'), ('news.permalink', 'en', 'Link to this news item'), ('news.permalink', 'fr', 'Lien vers cette actualité'),
('news.back', 'ru', 'К новостям'), ('news.back', 'en', 'Back to news'), ('news.back', 'fr', 'Retour aux actualités'),
('news.previous', 'ru', 'Более новые'), ('news.previous', 'en', 'Newer news'), ('news.previous', 'fr', 'Actualités plus récentes'),
('news.next', 'ru', 'Более ранние'), ('news.next', 'en', 'Older news'), ('news.next', 'fr', 'Actualités plus anciennes'),
('news.original', 'ru', 'Текст на русском языке'), ('news.original', 'en', 'Original text in Russian'), ('news.original', 'fr', 'Texte original en russe'),
('news.unavailable', 'ru', 'Новости временно недоступны.'), ('news.unavailable', 'en', 'News is temporarily unavailable.'), ('news.unavailable', 'fr', 'Les actualités sont temporairement indisponibles.');

-- +goose Down
DELETE FROM web.translation WHERE key LIKE 'news.%';
DROP INDEX public.hram_news_date_id_idx;
DROP TABLE web.news_translation;
