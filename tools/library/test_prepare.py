import json
import unittest
from pathlib import Path
from urllib.parse import unquote, urlsplit

from bs4 import BeautifulSoup
from prepare import restore_symbol_letters, prepare
from build_import import literal
import thoughts
from validate import words, audit


class ArchiveTests(unittest.TestCase):
    def test_real_ssi_article_survives_unclosed_head(self):
        raw = (Path(__file__).parent / 'testdata/eglise-razvod.html').read_text(encoding='utf-8')
        path = 'lib/famille/eglise-razvod.html'
        source = {'pages': {path: {'html': raw, 'sha256': 'fixture'}}, 'aliases': {}, 'assets': {}, 'missing': [], 'talks': [], 'catalogue': {'sections': [{'id': 11, 'name': 'Семья', 'weight': 0}], 'subsections': [{'id': 1, 'id_section': 11, 'name': 'Семья', 'weight': 0, 'header': '', 'footer': ''}], 'items': [{'id': 1, 'id_subsection': 1, 'name': 'Церковь и развод', 'filename': path}]}}
        result = prepare(source, {'categories': []})
        self.assertEqual(audit(source, result)['failures'], [])
        self.assertGreater(sum(words(result['documents'][0]['body']).values()), 500)
        self.assertIn('Церковь настаивает на пожизненной верности', result['documents'][0]['search_text'])

    def test_independent_audit_keeps_unclosed_head_content(self):
        source = '<html><head><title>Metadata</title><!--#include virtual="/top.html"--><h2>Церковь и развод</h2><p>Первый абзац.</p><p>Второй абзац.</p>'
        self.assertEqual(words(source)['абзац'], 2)
        snapshot = {'pages': {'article.html': {'html': source}}}
        broken = {'documents': [{'source_path': 'article.html', 'body': '<!DOCTYPE html>'}]}
        self.assertEqual(len(audit(snapshot, broken)['failures']), 1)
        partial = {'documents': [{'source_path': 'article.html', 'body': '<h2>Церковь и развод</h2><p>Первый абзац.</p>'}]}
        self.assertEqual(audit(snapshot, partial)['failures'][0]['missing'], {'Второй': 1, 'абзац': 1})

    def test_thoughts_omitted_closing_tags_and_inline_emphasis(self):
        topics = thoughts.extract('<h2>О молитве</h2><dl><dt><b>Автор:</b><dd><li>Первый<li>М<b>о</b>литесь.</dl><h2>О любви</h2><dl><dt>Другой<dd><li>Третий</dl>')
        self.assertEqual(len(topics), 2)
        self.assertEqual([q['html'] for q in topics[0]['quotes']], ['Первый', 'М<b>о</b>литесь.'])
        self.assertEqual(topics[0]['quotes'][1]['author'], 'Автор')
        self.assertEqual(topics[1]['quotes'][0]['author'], 'Другой')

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
            self.assertTrue(soup.get_text(strip=True), 'empty article: ' + d['source_path'])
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
