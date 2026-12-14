-- +goose Up
-- +goose StatementBegin
CREATE TABLE web.schedule_document (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 kind text NOT NULL CHECK(kind IN ('day','intro')),
 day date UNIQUE,
 title text NOT NULL DEFAULT '', notes text NOT NULL DEFAULT '',
 services jsonb NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(services)='array'),
 published boolean NOT NULL DEFAULT false, revision bigint NOT NULL DEFAULT 1,
 source_hash text NOT NULL,
 updated_by uuid REFERENCES web.users(id) ON DELETE SET NULL,
 updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((kind='intro' AND day IS NULL) OR (kind='day' AND day IS NOT NULL))
);
CREATE UNIQUE INDEX schedule_one_intro ON web.schedule_document(kind) WHERE kind='intro';
CREATE TABLE web.schedule_translation (
 document_id bigint NOT NULL REFERENCES web.schedule_document(id) ON DELETE CASCADE,
 locale text NOT NULL CHECK(locale IN ('en','fr')), source_hash text NOT NULL,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','working','ready','error')),
 body jsonb, model text NOT NULL DEFAULT '', usage jsonb NOT NULL DEFAULT '{}',
 attempts integer NOT NULL DEFAULT 0, last_error text NOT NULL DEFAULT '',
 retry_at timestamptz NOT NULL DEFAULT now(), lease uuid, lease_until timestamptz,
 updated_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(document_id,locale)
);
CREATE INDEX schedule_translation_queue ON web.schedule_translation(status,retry_at);
INSERT INTO web.menu_item(position,icon,label,url,role) VALUES(102,'🕯','menu.item.admin_schedule','/admin/schedule','admin');
INSERT INTO web.translation(key,lang,value) VALUES ('menu.item.admin_schedule', 'ru', 'Редактор расписания') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('menu.item.admin_schedule', 'en', 'Schedule editor') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('menu.item.admin_schedule', 'fr', 'Gestion des offices') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.title', 'ru', 'Расписание богослужений') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.title', 'en', 'Service schedule') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.title', 'fr', 'Horaires des offices') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.empty', 'ru', 'На этот месяц расписание пока не опубликовано.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.empty', 'en', 'The schedule for this month has not been published yet.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.empty', 'fr', 'Les horaires de ce mois ne sont pas encore publiés.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.timezone', 'ru', 'Время московское.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.timezone', 'en', 'All times are Moscow time.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.timezone', 'fr', 'Tous les horaires sont indiqués à l’heure de Moscou.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.month', 'ru', 'Месяц') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.month', 'en', 'Month') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.month', 'fr', 'Mois') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.show', 'ru', 'Показать') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.show', 'en', 'Show') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.show', 'fr', 'Afficher') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.previous', 'ru', 'Предыдущий месяц') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.previous', 'en', 'Previous month') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.previous', 'fr', 'Mois précédent') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.next', 'ru', 'Следующий месяц') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.next', 'en', 'Next month') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.next', 'fr', 'Mois suivant') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.print', 'ru', 'Распечатать') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.print', 'en', 'Print') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.print', 'fr', 'Imprimer') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.original', 'ru', 'Перевод готовится; показан русский оригинал.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.original', 'en', 'Translation is pending; the Russian original is shown.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.original', 'fr', 'Traduction en cours ; le texte original russe est affiché.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.manage', 'ru', 'Редактировать расписание') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.manage', 'en', 'Edit schedule') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.manage', 'fr', 'Modifier les horaires') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.contacts', 'ru', 'Как нас найти') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.contacts', 'en', 'How to find us') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES ('schedule.contacts', 'fr', 'Nous trouver') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.schedule_document(kind,title,notes,published,source_hash) VALUES('intro','Общие сведения','В нашем храме проходят регулярные воскресные богослужения: в субботу — Всенощное бдение в 17:00; в воскресенье — Часы и Божественная литургия в 09:00.
Таким же образом богослужения совершаются в двунадесятые праздники. В остальные дни богослужения совершаются по особому расписанию. Начало вечерних служб в будние дни — в 17:00 или в 18:00.
Исповедь совершается после вечернего богослужения.',true,'b03a0dbf0b83b4387b6dfa6b3f67c17e3f699281fe2d1918778b9d62cf6fb92d');
INSERT INTO web.schedule_translation(document_id,locale,source_hash,status,body,model) SELECT id,'en','b03a0dbf0b83b4387b6dfa6b3f67c17e3f699281fe2d1918778b9d62cf6fb92d','ready','{"title": "General information", "notes": "Our church holds regular Sunday services: the All-Night Vigil on Saturday at 17:00, and the Hours and Divine Liturgy on Sunday at 09:00.\nThe same pattern is followed for the Twelve Great Feasts. On other days, services follow a special schedule. Evening services on weekdays begin at 17:00 or 18:00.\nConfession takes place after the evening service.", "services": []}','editorial' FROM web.schedule_document WHERE kind='intro';
INSERT INTO web.schedule_translation(document_id,locale,source_hash,status,body,model) SELECT id,'fr','b03a0dbf0b83b4387b6dfa6b3f67c17e3f699281fe2d1918778b9d62cf6fb92d','ready','{"title": "Informations générales", "notes": "Des offices dominicaux ont lieu régulièrement dans notre église : les Vigiles le samedi à 17:00 ; les Heures et la Divine Liturgie le dimanche à 09:00.\nLes offices des douze grandes fêtes suivent le même rythme. Les autres jours, les offices ont lieu selon un programme particulier. En semaine, les offices du soir commencent à 17:00 ou à 18:00.\nLa confession a lieu après l’office du soir.", "services": []}','editorial' FROM web.schedule_document WHERE kind='intro';
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM web.menu_item WHERE url='/admin/schedule';
DELETE FROM web.translation WHERE key LIKE 'schedule.%' OR key='menu.item.admin_schedule';
DROP TABLE web.schedule_translation;
DROP TABLE web.schedule_document;
-- +goose StatementEnd
