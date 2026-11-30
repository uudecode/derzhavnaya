-- +goose Up
CREATE TABLE web.library_section (
    id integer PRIMARY KEY,
    title text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    url text NOT NULL DEFAULT ''
);
CREATE TABLE web.library_subsection (
    id integer PRIMARY KEY,
    section_id integer NOT NULL REFERENCES web.library_section(id),
    title text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    header text NOT NULL DEFAULT '',
    footer text NOT NULL DEFAULT ''
);
CREATE TABLE web.library_document (
    code text PRIMARY KEY,
    source_path text NOT NULL UNIQUE,
    source_sha256 text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    search_text text NOT NULL
);
CREATE TABLE web.library_entry (
    id integer PRIMARY KEY,
    subsection_id integer NOT NULL REFERENCES web.library_subsection(id),
    title text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('article','answer','file','audio','external','note','missing')),
    url text NOT NULL DEFAULT '',
    document_code text REFERENCES web.library_document(code),
    search_text text NOT NULL DEFAULT '',
    format text NOT NULL DEFAULT '',
    size bigint NOT NULL DEFAULT 0,
    source_url text NOT NULL DEFAULT ''
);
CREATE INDEX library_entry_subsection_idx ON web.library_entry(subsection_id);
CREATE INDEX library_entry_search_idx ON web.library_entry USING gin(to_tsvector('russian',title || ' ' || search_text));

INSERT INTO web.translation(key,lang,value) VALUES
('library.intro', 'ru', 'Книги, статьи, богослужебные тексты и записи из приходского архива.'),
('library.intro', 'en', 'Books, articles, liturgical texts and recordings from the parish archive.'),
('library.intro', 'fr', 'Livres, articles, textes liturgiques et enregistrements des archives paroissiales.'),
('library.search', 'ru', 'Поиск по библиотеке'),
('library.search', 'en', 'Search the library'),
('library.search', 'fr', 'Rechercher dans la bibliothèque'),
('library.search_hint', 'ru', 'Название или слова из текста'),
('library.search_hint', 'en', 'Title or words in the text'),
('library.search_hint', 'fr', 'Titre ou mots du texte'),
('library.find', 'ru', 'Найти'),
('library.find', 'en', 'Search'),
('library.find', 'fr', 'Rechercher'),
('library.all', 'ru', 'Все разделы'),
('library.all', 'en', 'All sections'),
('library.all', 'fr', 'Toutes les rubriques'),
('library.subsections', 'ru', 'В этом разделе'),
('library.subsections', 'en', 'In this section'),
('library.subsections', 'fr', 'Dans cette rubrique'),
('library.empty', 'ru', 'Материалы не найдены. Попробуйте другие слова или раздел.'),
('library.empty', 'en', 'No materials found. Try another search or section.'),
('library.empty', 'fr', 'Aucun résultat. Essayez une autre recherche ou rubrique.'),
('library.results', 'ru', 'Результаты поиска'),
('library.results', 'en', 'Search results'),
('library.results', 'fr', 'Résultats de recherche'),
('library.article', 'ru', 'Статья'),
('library.article', 'en', 'Article'),
('library.article', 'fr', 'Article'),
('library.answer', 'ru', 'Ответ священника'),
('library.answer', 'en', 'Priest’s answer'),
('library.answer', 'fr', 'Réponse du prêtre'),
('library.file', 'ru', 'Скачать документ'),
('library.file', 'en', 'Download document'),
('library.file', 'fr', 'Télécharger le document'),
('library.audio', 'ru', 'Аудиозапись'),
('library.audio', 'en', 'Audio recording'),
('library.audio', 'fr', 'Enregistrement audio'),
('library.external', 'ru', 'На другом сайте'),
('library.external', 'en', 'External website'),
('library.external', 'fr', 'Site externe'),
('library.note', 'ru', 'Информация'),
('library.note', 'en', 'Information'),
('library.note', 'fr', 'Information'),
('library.missing', 'ru', 'Материал пока недоступен'),
('library.missing', 'en', 'Material currently unavailable'),
('library.missing', 'fr', 'Document momentanément indisponible'),
('library.previous', 'ru', 'Предыдущая страница'),
('library.previous', 'en', 'Previous page'),
('library.previous', 'fr', 'Page précédente'),
('library.next', 'ru', 'Следующая страница'),
('library.next', 'en', 'Next page'),
('library.next', 'fr', 'Page suivante'),
('library.contents', 'ru', 'Содержание'),
('library.contents', 'en', 'Contents'),
('library.contents', 'fr', 'Sommaire'),
('library.original', 'ru', 'Страница старого сайта'),
('library.original', 'en', 'Original website page'),
('library.original', 'fr', 'Page du site original'),
('library.russian', 'ru', 'Материал на русском языке'),
('library.russian', 'en', 'This material is in Russian'),
('library.russian', 'fr', 'Ce document est en russe'),
('library.back', 'ru', 'К библиотеке'),
('library.back', 'en', 'Back to library'),
('library.back', 'fr', 'Retour à la bibliothèque'),
('library.download', 'ru', 'Скачать'),
('library.download', 'en', 'Download'),
('library.download', 'fr', 'Télécharger'),
('library.print', 'ru', 'Распечатать'),
('library.print', 'en', 'Print'),
('library.print', 'fr', 'Imprimer');

-- +goose Down
DROP TABLE web.library_entry, web.library_document, web.library_subsection, web.library_section;
DELETE FROM web.translation WHERE key LIKE 'library.%';
