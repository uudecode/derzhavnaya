import json
import unittest
from pathlib import Path
from urllib.parse import unquote, urlsplit

from bs4 import BeautifulSoup
from prepare import restore_symbol_letters
from build_import import literal


class ArchiveTests(unittest.TestCase):
    def test_word_symbol_greek(self):
        soup = BeautifulSoup('<span style="font-family:Symbol">ekklhsia teloV <span style="font-family:Arial">Latin</span></span>', 'html.parser')
        restore_symbol_letters(soup)
        self.assertEqual(soup.get_text(), 'εκκλησια τελος Latin')

    def test_sql_preserves_newlines_and_escapes(self):
        self.assertEqual(literal("a\r\nb\\c'd"), "E'a\\r\\nb\\\\c''d'")

    def test_archive_internal_links_and_media(self):
        c = json.loads(Path('data/library/catalogue.json').read_text(encoding='utf-8'))
        docs = {d['code']: BeautifulSoup(d['body'], 'html.parser') for d in c['documents']}
        assets = {'https://media.derzhavnaya.spb.ru/' + a['object_key'] for a in c['assets']}
        for d in c['documents']:
            soup = docs[d['code']]
            for a in soup.find_all('a', href=True):
                u = urlsplit(a['href'])
                if u.path.startswith('/lib/read/') or (not u.path and u.fragment):
                    code = u.path.rsplit('/', 1)[-1] if u.path else d['code']
                    self.assertIn(code, docs, (d['source_path'], a['href']))
                    if u.fragment:
                        self.assertIsNotNone(docs[code].find(id=unquote(u.fragment)), (d['source_path'], a['href']))
                self.assertNotIn('go%20shmem', a['href'])
            for img in soup.find_all('img'):
                self.assertIn(img['src'], assets)
            self.assertFalse(soup.find(['script', 'iframe', 'object', 'style']))


if __name__ == '__main__':
    unittest.main()
