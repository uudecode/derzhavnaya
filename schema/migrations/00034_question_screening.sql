-- +goose Up
-- +goose StatementBegin
CREATE TABLE web.question_form_key (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton), secret text NOT NULL
);
INSERT INTO web.question_form_key(secret) VALUES(gen_random_uuid()::text || gen_random_uuid()::text);
CREATE TABLE web.talk_screening (
 talk_id integer PRIMARY KEY REFERENCES public.hram_talk(id) ON DELETE CASCADE,
 source_question text NOT NULL,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','working','ready','error','cancelled')),
 verdict text NOT NULL DEFAULT '' CHECK(verdict IN ('','clear','suspicious','uncertain')),
 reason text NOT NULL DEFAULT '', model text NOT NULL DEFAULT '', usage jsonb NOT NULL DEFAULT '{}',
 attempts integer NOT NULL DEFAULT 0, last_error text NOT NULL DEFAULT '',
 retry_at timestamptz NOT NULL DEFAULT now(), attempted_at timestamptz,
 lease uuid, lease_until timestamptz
);
CREATE INDEX talk_screening_queue ON web.talk_screening(status,retry_at);
CREATE TABLE web.talk_screening_budget (hour timestamptz PRIMARY KEY, attempts integer NOT NULL);
-- No backfill: existing private questions are not sent to an external service.
INSERT INTO web.translation(key,lang,value) VALUES
('talks.ask_token','ru','Проверка формы обновлена. Подождите несколько секунд и отправьте вопрос ещё раз — текст сохранён.'),
('talks.ask_token','en','The form check has been refreshed. Please wait a few seconds and send again — your text has been preserved.'),
('talks.ask_token','fr','La vérification du formulaire a été renouvelée. Patientez quelques secondes puis renvoyez votre question : votre texte a été conservé.'),
('talks.ask_screening','ru','Текст вопроса будет передан сервису ИИ для предварительной проверки на спам. Имя и поле электронной почты не передаются. Решение о публикации принимает администратор.'),
('talks.ask_screening','en','Your question text will be sent to an AI service for a preliminary spam check. Your name and email field are not sent. An administrator decides whether to publish it.'),
('talks.ask_screening','fr','Le texte de votre question sera transmis à un service d’IA pour une vérification préalable des pourriels. Votre nom et le champ courriel ne sont pas transmis. Un administrateur décide de la publication.')
ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
-- +goose StatementEnd
-- +goose Down
DROP TABLE web.talk_screening;
DROP TABLE web.talk_screening_budget;
DROP TABLE web.question_form_key;
DELETE FROM web.translation WHERE key IN ('talks.ask_token','talks.ask_screening');
