-- name: GetUserByEmail :one
SELECT * FROM web.users
WHERE lower(btrim(email)) = lower(btrim($1::text)) AND is_active LIMIT 1;

-- name: ListNews :many
SELECT n.id, n.data, n.url, COALESCE(n.chapter, '')::text AS chapter,
       COALESCE(NULLIF(t.body, ''), n.news)::text AS body,
       CASE WHEN NULLIF(t.body, '') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS body_lang
FROM public.hram_news n
LEFT JOIN web.news_translation t ON t.news_id=n.id AND t.locale= @locale AND t.source_news=n.news
WHERE n.published AND (@news_id::integer=0 OR n.id= @news_id)
  AND (@news_year::integer=0 OR EXTRACT(YEAR FROM n.data)::integer= @news_year)
  AND (@chapter::text='' OR n.chapter= @chapter)
ORDER BY n.data DESC NULLS LAST, n.id DESC
LIMIT @page_limit::integer OFFSET @page_offset::integer;

-- name: ListNewsYears :many
SELECT DISTINCT EXTRACT(YEAR FROM data)::integer AS year
FROM public.hram_news WHERE published AND data IS NOT NULL
ORDER BY year DESC;

-- name: ListGalleryLegacyPaths :many
SELECT source_path, code FROM web.gallery_category WHERE source_path IS NOT NULL;

-- name: CreateSession :one
WITH valid_user AS (
    SELECT id FROM web.users
    WHERE id = @user_id::uuid AND is_active
      AND password = @expected_password::text AND revision = @expected_revision::bigint
    FOR SHARE
)
INSERT INTO web.sessions (id, user_id, expires_at)
SELECT @id::text, valid_user.id, @expires_at::timestamptz FROM valid_user
RETURNING *;

-- name: GetUserBySessionID :one
SELECT u.*
  FROM web.users u
       JOIN web.sessions s
         ON s.user_id = u.id
WHERE s.id = $1 AND s.expires_at > NOW() AND u.is_active;

-- name: CreateAdminIfNotExist :exec
INSERT INTO web.users (email, password, role, full_name)
SELECT @email::text, @password::text, 'admin', 'System Administrator'
WHERE NOT EXISTS (SELECT 1 FROM web.users)
ON CONFLICT DO NOTHING;

-- name: GetActiveMenuItems :many
SELECT * FROM web.menu_item
WHERE is_active = true
ORDER BY position ASC;

-- name: DeleteSession :exec
DELETE FROM  web.sessions WHERE id = $1;

-- name: ListAnsweredQuestions :many
SELECT q.id,q.data_q,COALESCE(q.data_a,q.data_q,DATE '0001-01-01')::date AS sort_date,
       COALESCE(t.name,q.name)::text AS name,
       COALESCE(t.question,q.question)::text AS question,
       COALESCE(t.answer,q.answer)::text AS answer,
       CASE WHEN t.talk_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS content_lang
FROM public.hram_talk q
LEFT JOIN web.talk_translation t ON t.talk_id=q.id AND t.locale= @locale
  AND ROW(t.source_name,t.source_question,t.source_answer)=ROW(q.name,q.question,q.answer)
WHERE q.flag=1 AND btrim(q.answer)<>''
  AND (@last_id::integer=0 OR (COALESCE(q.data_a,q.data_q,DATE '0001-01-01'),q.id) < (@last_date::date,@last_id::integer))
ORDER BY COALESCE(q.data_a,q.data_q,DATE '0001-01-01') DESC,q.id DESC
LIMIT @page_limit::integer;

-- name: GetTranslation :one
SELECT *
  FROM web.translation
WHERE key = @key
  AND lang = @lang;

-- name: GetEnglishGlossary :many
SELECT category, ru_term, en_trans
  FROM web.glossary;

-- name: GetFrenchGlossary :many
SELECT category, ru_term, fr_trans
FROM web.glossary;

-- name: GetGalleryCategory :one
SELECT c.id, c.parent_id, c.code,
       COALESCE(NULLIF(t.title, ''), ru.title, c.code)::text AS title,
       COALESCE(NULLIF(t.description, ''), ru.description, '')::text AS description,
       CASE WHEN NULLIF(t.title, '') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS title_lang,
       CASE WHEN NULLIF(t.description, '') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS description_lang
FROM web.gallery_category c
LEFT JOIN web.gallery_category_translation t ON t.category_id=c.id AND t.locale= @locale
LEFT JOIN web.gallery_category_translation ru ON ru.category_id=c.id AND ru.locale='ru'
WHERE c.code= @code AND EXISTS(SELECT 1 FROM web.gallery_visible_category v WHERE v.id=c.id);

-- name: ListGalleryCategories :many
SELECT c.id, c.code,
       COALESCE(NULLIF(t.title, ''), ru.title, c.code)::text AS title,
       CASE WHEN NULLIF(t.title, '') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS title_lang,
       COALESCE((SELECT p.object_key
                 FROM web.gallery_photo p WHERE p.category_id=c.id AND p.published ORDER BY (p.id=c.cover_photo_id) DESC NULLS LAST,p.sort_order,p.id LIMIT 1),'')::text AS cover_key
FROM web.gallery_category c
LEFT JOIN web.gallery_category_translation t ON t.category_id=c.id AND t.locale= @locale
LEFT JOIN web.gallery_category_translation ru ON ru.category_id=c.id AND ru.locale='ru'
WHERE c.parent_id IS NOT DISTINCT FROM sqlc.narg(parent_id)::integer AND EXISTS(SELECT 1 FROM web.gallery_visible_category v WHERE v.id=c.id)
ORDER BY c.sort_order, c.id;

-- name: ListGalleryPhotos :many
SELECT p.id, p.object_key, p.thumbnail_object_key, p.width, p.height,
       COALESCE(NULLIF(t.caption,''),ru.caption,'')::text AS caption,
       COALESCE(NULLIF(t.alt,''),NULLIF(t.caption,''),NULLIF(ru.alt,''),ru.caption,'')::text AS alt,
       CASE WHEN NULLIF(t.caption,'') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS caption_lang,
       CASE WHEN NULLIF(t.alt,'') IS NOT NULL OR NULLIF(t.caption,'') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS alt_lang
FROM web.gallery_photo p
LEFT JOIN web.gallery_photo_translation t ON t.photo_id=p.id AND t.locale= @locale
LEFT JOIN web.gallery_photo_translation ru ON ru.photo_id=p.id AND ru.locale='ru'
WHERE p.category_id= @category_id AND p.published AND EXISTS(SELECT 1 FROM web.gallery_visible_category v WHERE v.id=p.category_id)
ORDER BY p.sort_order,p.id
LIMIT @page_limit::integer OFFSET @page_offset::integer;

-- name: GetGalleryAncestors :many
WITH RECURSIVE ancestors AS (
    SELECT c.id,c.parent_id,c.code,0 AS depth,ARRAY[c.id] AS visited
    FROM web.gallery_category c WHERE c.id= @category_id
    UNION ALL
    SELECT c.id,c.parent_id,c.code,a.depth+1,a.visited||c.id
    FROM web.gallery_category c JOIN ancestors a ON c.id=a.parent_id
    WHERE NOT c.id=ANY(a.visited) AND a.depth < 30
)
SELECT a.code,
       COALESCE(NULLIF(t.title,''),ru.title,a.code)::text AS title,
       CASE WHEN NULLIF(t.title,'') IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS title_lang
FROM ancestors a
LEFT JOIN web.gallery_category_translation t ON t.category_id=a.id AND t.locale= @locale
LEFT JOIN web.gallery_category_translation ru ON ru.category_id=a.id AND ru.locale='ru'
ORDER BY a.depth DESC;

-- name: ListLibrarySections :many
SELECT s.id,coalesce(t.title,s.title)::text AS title,s.url,
       CASE WHEN t.section_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS title_lang,
       (SELECT count(*) FROM web.library_entry e JOIN web.library_visible_entry visible ON visible.id=e.id JOIN web.library_subsection c ON c.id=e.subsection_id WHERE c.section_id=s.id)::integer AS item_count
FROM web.library_section s
LEFT JOIN web.library_section_translation t ON t.section_id=s.id AND t.locale= @locale
WHERE s.published ORDER BY s.sort_order DESC,lower(coalesce(t.title,s.title)),s.id;

-- name: ListLibrarySubsections :many
SELECT s.id,s.section_id,coalesce(t.title,s.title)::text AS title,coalesce(t.header,s.header)::text AS header,coalesce(t.footer,s.footer)::text AS footer,
       CASE WHEN t.subsection_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS title_lang,
       (SELECT count(*) FROM web.library_entry e JOIN web.library_visible_entry visible ON visible.id=e.id WHERE e.subsection_id=s.id)::integer AS item_count
FROM web.library_subsection s
LEFT JOIN web.library_subsection_translation t ON t.subsection_id=s.id AND t.locale= @locale
WHERE s.section_id= @section_id AND s.published AND EXISTS(SELECT 1 FROM web.library_section sec WHERE sec.id=s.section_id AND sec.published) ORDER BY s.sort_order DESC,lower(coalesce(t.title,s.title)),s.id;

-- name: ListLibraryEntries :many
SELECT e.id,coalesce(t.title,e.title)::text AS title,e.kind,e.url,e.format,e.size,
       coalesce(st.title,s.title)::text AS subsection_title,s.id AS subsection_id,s.section_id,
       left(coalesce(t.search_text,e.search_text),240)::text AS excerpt,
       CASE WHEN t.entry_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS content_lang,
       CASE WHEN st.subsection_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS subsection_lang
FROM web.library_entry e JOIN web.library_visible_entry visible ON visible.id=e.id JOIN web.library_subsection s ON s.id=e.subsection_id
LEFT JOIN web.library_entry_translation t ON t.entry_id=e.id AND t.locale= @locale
LEFT JOIN web.library_subsection_translation st ON st.subsection_id=s.id AND st.locale= @locale
WHERE (@section_id::integer=0 OR s.section_id= @section_id)
  AND (@subsection_id::integer=0 OR s.id= @subsection_id)
  AND (@search::text=''
       OR to_tsvector('russian',e.title || ' ' || e.search_text) @@ websearch_to_tsquery('russian', @search::text)
       OR strpos(lower(e.title),lower(@search::text))>0
       OR to_tsvector('simple',t.title || ' ' || t.search_text) @@ websearch_to_tsquery('simple', @search::text)
       OR strpos(lower(t.title),lower(@search::text))>0)
ORDER BY e.sort_order DESC,lower(coalesce(t.title,e.title)),e.id
LIMIT @page_limit::integer OFFSET @page_offset::integer;

-- name: GetLibraryDocument :one
SELECT d.code,d.source_path,d.source_sha256,coalesce(t.title,d.title)::text AS title,
       coalesce(t.body,d.body)::text AS body,coalesce(t.search_text,d.search_text)::text AS search_text,
       coalesce(t.note,'')::text AS translation_note,
       CASE WHEN t.document_code IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS content_lang
FROM web.library_document d
LEFT JOIN web.library_document_translation t ON t.document_code=d.code AND t.locale= @locale
WHERE d.code= @code AND EXISTS(SELECT 1 FROM web.library_visible_document visible WHERE visible.code=d.code);

-- name: GetLibraryDocumentTrail :many
SELECT DISTINCT s.id AS section_id,coalesce(st.title,s.title)::text AS section_title,
       c.id AS subsection_id,coalesce(ct.title,c.title)::text AS subsection_title,
       CASE WHEN st.section_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS section_lang,
       CASE WHEN ct.subsection_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS subsection_lang
FROM web.library_entry e JOIN web.library_visible_entry visible ON visible.id=e.id JOIN web.library_subsection c ON c.id=e.subsection_id JOIN web.library_section s ON s.id=c.section_id
LEFT JOIN web.library_section_translation st ON st.section_id=s.id AND st.locale= @locale
LEFT JOIN web.library_subsection_translation ct ON ct.subsection_id=c.id AND ct.locale= @locale
WHERE e.document_code= @code ORDER BY s.id,c.id;

-- name: GetPublishedQuestion :one
SELECT q.id,q.data_q,COALESCE(q.data_a,q.data_q,DATE '0001-01-01')::date AS sort_date,
       COALESCE(t.name,q.name)::text AS name,
       COALESCE(t.question,q.question)::text AS question,
       COALESCE(t.answer,q.answer)::text AS answer,
       CASE WHEN t.talk_id IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS content_lang
FROM public.hram_talk q
LEFT JOIN web.talk_translation t ON t.talk_id=q.id AND t.locale= @locale
  AND ROW(t.source_name,t.source_question,t.source_answer)=ROW(q.name,q.question,q.answer)
WHERE q.id= @id AND q.flag=1 AND btrim(q.answer)<>'';

-- name: ListPrayerLists :many
SELECT * FROM web.prayer_list ORDER BY CASE kind WHEN 'living' THEN 0 ELSE 1 END;

-- name: GetInformationPage :one
SELECT p.path,p.section,p.source_path,
       coalesce(t.title,p.title)::text AS title,coalesce(t.body,p.body)::text AS body,
       CASE WHEN t.page_path IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS content_lang
FROM web.information_page p
LEFT JOIN web.information_page_translation t ON t.page_path=p.path AND t.locale= @locale
  AND t.source_sha256=p.source_sha256
WHERE p.path= @path;

-- name: ListPrayerEntries :many
SELECT e.code,e.list_kind,e.source_line,e.entry_type,e.original_text,e.published,
       coalesce(t.text,e.original_text)::text AS text,
       CASE WHEN t.entry_code IS NOT NULL THEN @locale::text ELSE 'ru' END::text AS text_lang
FROM web.prayer_entry e
LEFT JOIN web.prayer_entry_translation t ON t.entry_code=e.code AND t.locale= @locale
ORDER BY CASE e.list_kind WHEN 'living' THEN 0 ELSE 1 END,e.position,e.code;
