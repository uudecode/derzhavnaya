import copy
import json
import unittest
from pathlib import Path

from build_import import prepare, build

ROOT = Path(__file__).resolve().parents[2]


class PrayerImportTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.source = json.loads((ROOT / 'data/prayers/source.json').read_text(encoding='utf-8'))
        cls.translations = json.loads((ROOT / 'data/prayers/translations.json').read_text(encoding='utf-8'))

    def test_all_lines_order_duplicates_and_dates(self):
        rows = prepare(self.source, self.translations)
        self.assertEqual(len(rows['prayer_list']), 2)
        self.assertEqual(len(rows['prayer_entry']), 27)
        self.assertEqual(len(rows['prayer_entry_translation']), 54)
        for kind, file in zip(('living', 'departed'), self.source['files'][1:]):
            expected = [(i, s.strip()) for i, s in enumerate(file['text'].splitlines(), 1) if s.strip()]
            actual = [(r['source_line'], r['original_text']) for r in rows['prayer_entry'] if r['list_kind'] == kind]
            self.assertEqual(actual, expected)
        self.assertEqual(sum(r['original_text'] == 'болящей Татианы' for r in rows['prayer_entry']), 2)
        self.assertEqual(sum(r['entry_type'] == 'heading' for r in rows['prayer_entry']), 1)

    def test_source_or_incomplete_translation_is_rejected(self):
        changed = copy.deepcopy(self.source)
        changed['files'][1]['text'] += 'Extra name'
        with self.assertRaisesRegex(ValueError, 'digest'):
            prepare(changed, self.translations)
        for change in ('missing', 'empty', 'date'):
            t = copy.deepcopy(self.translations)
            if change == 'missing': t.pop('болящей Татианы')
            if change == 'empty': t['болящей Татианы']['fr'] = ''
            if change == 'date': t['Лидии (+23.12.12)']['fr'] = 'Lidia (+24.12.12)'
            with self.subTest(change=change), self.assertRaises(ValueError):
                prepare(self.source, t)

    def test_no_overwriting_existing_entries(self):
        sql = build(self.source, self.translations)
        self.assertNotIn('UPDATE ', sql)
        self.assertNotIn('DELETE ', sql)
        self.assertIn('Prayer import conflict', sql)
        self.assertEqual(sql.count('INSERT INTO'), 83)


if __name__ == '__main__':
    unittest.main()
