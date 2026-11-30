import json
import unittest
from pathlib import Path

from translate import bridge, units


class ArchiveTests(unittest.TestCase):
    def test_committed_translations_preserve_numbers_links_and_markup(self):
        path = Path(__file__).resolve().parents[2] / 'data/news/catalogue.json'
        catalogue = json.loads(path.read_text(encoding='utf-8'))
        translations = {}
        for news in catalogue['news']:
            if not news['news'].strip():
                continue
            key = bridge.uid(news['news'], 'html')
            row = {'id': key, **news['translations']}
            if key in translations:
                self.assertEqual(translations[key], row, 'duplicate sources have different translations')
            translations[key] = row
        self.assertEqual(bridge.validate(units(catalogue), list(translations.values())), [])


if __name__ == '__main__':
    unittest.main()
