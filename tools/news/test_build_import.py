import copy
import unittest
from build_import import build


class ImportTests(unittest.TestCase):
    def setUp(self):
        self.catalogue = {'news': [{'id': 1, 'data': '2026-02-15', 'news': "<p>O'Brien \\ $news_guard$</p>", 'url': '/story.html', 'chapter': 'ОБЩЕЦЕРКОВНЫЕ', 'translations': {'en': '<p>English</p>', 'fr': '<p>Français</p>'}}]}

    def test_quote_and_atomic_guard(self):
        sql = build(self.catalogue)
        self.assertIn("O''Brien \\ $news_guard$", sql)
        self.assertIn('FULL JOIN public.hram_news', sql)
        self.assertIn('ON CONFLICT (news_id, locale) DO NOTHING', sql)
        self.assertTrue(sql.startswith('BEGIN;'))
        self.assertTrue(sql.endswith('COMMIT;\n'))
        self.assertNotIn('UPDATE public.hram_news', sql)

    def test_reject_duplicate_or_missing_translation(self):
        duplicate = copy.deepcopy(self.catalogue)
        duplicate['news'] *= 2
        with self.assertRaises(ValueError): build(duplicate)
        self.catalogue['news'][0]['translations']['fr'] = ''
        with self.assertRaises(ValueError): build(self.catalogue)


if __name__ == '__main__': unittest.main()
