import copy
import json
import unittest
from pathlib import Path

from bs4 import BeautifulSoup
from build_thoughts_translations import translated_rows, build, plain

ROOT = Path(__file__).resolve().parents[2]


class ThoughtsTranslationsTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.catalogue = json.loads((ROOT / 'data/library/catalogue.json').read_text(encoding='utf-8'))
        cls.translations = json.loads((ROOT / 'data/library/thoughts-translations.json').read_text(encoding='utf-8'))

    def test_all_quotes_authors_and_topic_anchors_survive(self):
        rows = translated_rows(self.catalogue, self.translations)
        self.assertEqual(len(rows), 38)
        mapping = {q['ru']: q for q in self.translations['quotes']}
        self.assertEqual(len(mapping), 49)
        for lang in ('en', 'fr'):
            doc = next(row for kind, _, row in rows if kind == 'document' and row['locale'] == lang)
            soup = BeautifulSoup(doc['body'], 'html.parser')
            self.assertEqual(len(soup.select('li')), 58)
            expected = [mapping[plain(q['html'])][lang] for t in self.catalogue['thoughts'] for q in t['quotes']]
            self.assertEqual([q.get_text() for q in soup.select('li')], expected)
            self.assertEqual([h['id'] for h in soup.select('h2')], [t['anchor'] for t in self.catalogue['thoughts']])
            self.assertEqual(len(soup.select('strong')), len({q['group'] for t in self.catalogue['thoughts'] for q in t['quotes']}))
            self.assertNotIn('<script', doc['body'])
            self.assertTrue(doc['note'])
            entries = [row for kind, _, row in rows if kind == 'entry' and row['locale'] == lang]
            self.assertEqual(len(entries), 16)
            for topic, entry in zip(self.catalogue['thoughts'], entries):
                for q in topic['quotes']:
                    self.assertIn(mapping[plain(q['html'])][lang], entry['search_text'])

    def test_missing_duplicate_empty_and_changed_source_rejected(self):
        for mutation in ('missing', 'duplicate', 'empty', 'source', 'topic'):
            t = copy.deepcopy(self.translations)
            if mutation == 'missing': t['quotes'].pop()
            if mutation == 'duplicate': t['quotes'].append(t['quotes'][0])
            if mutation == 'empty': t['quotes'][0]['fr'] = ' '
            if mutation == 'source': t['source_sha256'] = 'changed'
            if mutation == 'topic': t['topics'][0]['ru'] = 'changed'
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                translated_rows(self.catalogue, t)

    def test_only_translation_tables_written(self):
        before = copy.deepcopy(self.catalogue)
        sql = build(self.catalogue, self.translations)
        self.assertEqual(before, self.catalogue)
        self.assertEqual(sql.count('INSERT INTO'), 38)
        self.assertNotIn('UPDATE ', sql)
        self.assertNotIn('DELETE ', sql)
        self.assertIn('Thoughts source conflict', sql)
        self.assertIn('Thoughts translation conflict', sql)


if __name__ == '__main__':
    unittest.main()
