-- +goose Up
ALTER TABLE web.prayer_entry ADD COLUMN position integer NOT NULL DEFAULT 0;
UPDATE web.prayer_entry SET position=source_line*10;
ALTER TABLE web.prayer_entry ADD COLUMN published boolean NOT NULL DEFAULT true;
ALTER TABLE web.prayer_entry ADD COLUMN revision bigint NOT NULL DEFAULT 1;
INSERT INTO web.menu_item(position,icon,label,url,role) VALUES(105,'🙏','menu.item.admin_prayers','/admin/prayers','admin');
INSERT INTO web.translation(key,lang,value) VALUES
('menu.item.admin_prayers','ru','Редактор молитвенных списков'),
('menu.item.admin_prayers','en','Prayer list editor'),
('menu.item.admin_prayers','fr','Gestion des listes de prières');

-- +goose Down
DELETE FROM web.menu_item WHERE url='/admin/prayers';
DELETE FROM web.translation WHERE key='menu.item.admin_prayers';
ALTER TABLE web.prayer_entry DROP COLUMN position,DROP COLUMN published,DROP COLUMN revision;
