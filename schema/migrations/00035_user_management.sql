-- +goose Up
-- +goose StatementBegin
ALTER TABLE web.users ADD COLUMN is_active boolean NOT NULL DEFAULT true;
ALTER TABLE web.users ADD COLUMN must_change_password boolean NOT NULL DEFAULT false;
ALTER TABLE web.users ADD COLUMN revision bigint NOT NULL DEFAULT 1;
CREATE UNIQUE INDEX users_email_normalized ON web.users(lower(btrim(email)));
INSERT INTO web.menu_item(position,icon,label,url,role) VALUES(103,'👥','menu.item.admin_users','/admin/users','admin');
INSERT INTO web.translation(key,lang,value) VALUES
('menu.item.admin_users','ru','Пользователи'),('menu.item.admin_users','en','Users'),('menu.item.admin_users','fr','Utilisateurs'),
('account.password','ru','Сменить пароль'),('account.password','en','Change password'),('account.password','fr','Changer le mot de passe'),
('account.current','ru','Текущий пароль'),('account.current','en','Current password'),('account.current','fr','Mot de passe actuel'),
('account.new','ru','Новый пароль'),('account.new','en','New password'),('account.new','fr','Nouveau mot de passe'),
('account.confirm','ru','Повторите новый пароль'),('account.confirm','en','Repeat new password'),('account.confirm','fr','Confirmez le nouveau mot de passe'),
('account.hint','ru','Не менее 12 символов. Можно использовать длинную фразу. После смены пароля потребуется войти заново на всех устройствах.'),
('account.hint','en','Use at least 12 characters. You can use a long passphrase. After changing your password, you will need to sign in again on all devices.'),
('account.hint','fr','Utilisez au moins 12 caractères. Vous pouvez choisir une longue phrase secrète. Après le changement, vous devrez vous reconnecter sur tous vos appareils.'),
('account.required','ru','Перед продолжением смените начальный пароль.'),('account.required','en','Change your initial password before continuing.'),('account.required','fr','Changez votre mot de passe initial avant de continuer.'),
('account.changed','ru','Пароль изменён. Войдите с новым паролем.'),('account.changed','en','Password changed. Sign in with your new password.'),('account.changed','fr','Mot de passe modifié. Connectez-vous avec votre nouveau mot de passe.'),
('account.error.current','ru','Текущий пароль неверен.'),('account.error.current','en','The current password is incorrect.'),('account.error.current','fr','Le mot de passe actuel est incorrect.'),
('account.error.password','ru','Новый пароль должен содержать не менее 12 символов и отличаться от текущего. Слишком длинную фразу потребуется сократить.'),
('account.error.password','en','The new password must contain at least 12 characters and differ from the current one. An excessively long passphrase will need to be shortened.'),
('account.error.password','fr','Le nouveau mot de passe doit contenir au moins 12 caractères et être différent du précédent. Une phrase trop longue devra être raccourcie.'),
('account.error.confirm','ru','Пароли не совпадают.'),('account.error.confirm','en','The passwords do not match.'),('account.error.confirm','fr','Les mots de passe ne correspondent pas.'),
('account.error.limit','ru','Слишком много попыток. Повторите через 15 минут.'),('account.error.limit','en','Too many attempts. Try again in 15 minutes.'),('account.error.limit','fr','Trop de tentatives. Réessayez dans 15 minutes.'),
('account.error.save','ru','Не удалось изменить пароль. Попробуйте ещё раз.'),('account.error.save','en','The password could not be changed. Please try again.'),('account.error.save','fr','Le mot de passe n’a pas pu être modifié. Veuillez réessayer.')
ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
-- +goose StatementEnd
-- +goose Down
DELETE FROM web.menu_item WHERE url='/admin/users';
DELETE FROM web.translation WHERE key='menu.item.admin_users' OR key LIKE 'account.%';
DROP INDEX web.users_email_normalized;
ALTER TABLE web.users DROP COLUMN revision, DROP COLUMN must_change_password, DROP COLUMN is_active;
