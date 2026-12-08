-- +goose Up
-- Keep the historical snapshot intact; make the live contact action independent
-- of the retired website in Russian and both translated versions.
UPDATE web.information_page SET body=replace(body,'https://derzhavnaya.spb.ru/contact.html','mailto:mail@derzhavnaya.spb.ru') WHERE path='/pilgrims';
UPDATE web.information_page_translation SET body=replace(body,'https://derzhavnaya.spb.ru/contact.html','mailto:mail@derzhavnaya.spb.ru') WHERE page_path='/pilgrims';

-- +goose Down
UPDATE web.information_page SET body=replace(body,'mailto:mail@derzhavnaya.spb.ru','https://derzhavnaya.spb.ru/contact.html') WHERE path='/pilgrims';
UPDATE web.information_page_translation SET body=replace(body,'mailto:mail@derzhavnaya.spb.ru','https://derzhavnaya.spb.ru/contact.html') WHERE page_path='/pilgrims';
