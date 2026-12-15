-- +goose Up
ALTER TABLE web.information_page ADD COLUMN revision bigint NOT NULL DEFAULT 1;
ALTER TABLE web.library_translation_job DROP CONSTRAINT library_translation_job_kind_check;
ALTER TABLE web.library_translation_job ADD CONSTRAINT library_translation_job_kind_check CHECK(kind IN ('section','subsection','entry','document','information'));
INSERT INTO web.menu_item(position,icon,label,url,role) VALUES(108,'📝','menu.item.admin_pages','/admin/pages','admin');
INSERT INTO web.translation(key,lang,value) VALUES
('menu.item.admin_pages','ru','Страницы сайта'),('menu.item.admin_pages','en','Site pages'),('menu.item.admin_pages','fr','Pages du site');
-- +goose Down
DELETE FROM web.menu_item WHERE url='/admin/pages';
DELETE FROM web.translation WHERE key='menu.item.admin_pages';
DELETE FROM web.library_translation_job WHERE kind='information';
ALTER TABLE web.library_translation_job DROP CONSTRAINT library_translation_job_kind_check;
ALTER TABLE web.library_translation_job ADD CONSTRAINT library_translation_job_kind_check CHECK(kind IN ('section','subsection','entry','document'));
ALTER TABLE web.information_page DROP COLUMN revision;
