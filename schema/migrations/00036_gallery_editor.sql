-- +goose Up
-- +goose StatementBegin
ALTER TABLE web.gallery_category ADD COLUMN published boolean NOT NULL DEFAULT true;
ALTER TABLE web.gallery_category ALTER COLUMN published SET DEFAULT false;
ALTER TABLE web.gallery_category ADD COLUMN revision bigint NOT NULL DEFAULT 1;
ALTER TABLE web.gallery_category ADD COLUMN cover_photo_id integer REFERENCES web.gallery_photo(id) ON DELETE SET NULL;
ALTER TABLE web.gallery_photo ADD COLUMN published boolean NOT NULL DEFAULT true;
ALTER TABLE web.gallery_photo ADD COLUMN revision bigint NOT NULL DEFAULT 1;
-- Old imports supplied IDs explicitly; future inserts must not collide with them.
SELECT setval(pg_get_serial_sequence('web.gallery_category','id'),GREATEST(COALESCE((SELECT max(id) FROM web.gallery_category),0)+1,1),false);
SELECT setval(pg_get_serial_sequence('web.gallery_photo','id'),GREATEST(COALESCE((SELECT max(id) FROM web.gallery_photo),0)+1,1),false);
CREATE VIEW web.gallery_visible_category AS
WITH RECURSIVE visible AS (
 SELECT c.id,c.parent_id,c.code,c.sort_order,c.cover_photo_id,ARRAY[c.id] AS visited FROM web.gallery_category c WHERE c.parent_id IS NULL AND c.published
 UNION ALL
 SELECT c.id,c.parent_id,c.code,c.sort_order,c.cover_photo_id,v.visited||c.id FROM web.gallery_category c JOIN visible v ON c.parent_id=v.id
 WHERE c.published AND NOT c.id=ANY(v.visited)
) SELECT id,parent_id,code,sort_order,cover_photo_id FROM visible;
CREATE TABLE web.gallery_translation_job (
 kind text NOT NULL CHECK(kind IN ('album','photo')), entity_id integer NOT NULL,
 category_id integer NOT NULL REFERENCES web.gallery_category(id) ON DELETE CASCADE,
 photo_id integer REFERENCES web.gallery_photo(id) ON DELETE CASCADE,
 locale text NOT NULL CHECK(locale IN ('en','fr')), source text NOT NULL,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','working','ready','error')),
 attempts integer NOT NULL DEFAULT 0, last_error text NOT NULL DEFAULT '',
 retry_at timestamptz NOT NULL DEFAULT now(), lease uuid, lease_until timestamptz,
 model text NOT NULL DEFAULT '', usage jsonb NOT NULL DEFAULT '{}',
 PRIMARY KEY(kind,entity_id,locale),
 CHECK((kind='album' AND entity_id=category_id AND photo_id IS NULL) OR (kind='photo' AND entity_id=photo_id))
);
CREATE INDEX gallery_translation_queue ON web.gallery_translation_job(status,retry_at);
INSERT INTO web.menu_item(position,icon,label,url,role) VALUES(104,'📷','menu.item.admin_gallery','/admin/gallery','admin');
INSERT INTO web.translation(key,lang,value) VALUES
('menu.item.admin_gallery','ru','Редактор галереи'),('menu.item.admin_gallery','en','Gallery editor'),('menu.item.admin_gallery','fr','Gestion de la galerie')
ON CONFLICT(key,lang) DO NOTHING;
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM web.menu_item WHERE url='/admin/gallery';
DELETE FROM web.translation WHERE key='menu.item.admin_gallery';
DROP TABLE web.gallery_translation_job;
DROP VIEW web.gallery_visible_category;
ALTER TABLE web.gallery_category DROP COLUMN cover_photo_id, DROP COLUMN revision, DROP COLUMN published;
ALTER TABLE web.gallery_photo DROP COLUMN revision, DROP COLUMN published;
-- +goose StatementEnd
