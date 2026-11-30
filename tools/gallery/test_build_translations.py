import copy
import json
import unittest
from pathlib import Path

from build_translations import build_sql, check_unchanged, guard
from translate import merge, units


class TranslationImportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.original=json.loads((Path(__file__).resolve().parents[2]/'data/gallery/catalogue.json').read_text(encoding='utf-8'))
        cls.translated=merge(cls.original,{u['id']:{'en':'Translated EN','fr':'Traduit FR'} for u in units(cls.original)})

    def test_transaction_inserts_only_and_checks_source(self):
        sql=build_sql(self.original,self.translated)
        self.assertTrue(sql.startswith('BEGIN;'))
        self.assertTrue(sql.endswith('COMMIT;\n'))
        self.assertNotIn('DELETE ',sql)
        self.assertNotIn('UPDATE ',sql)
        self.assertIn('Gallery photo source changed',sql)

    def test_existing_text_and_media_cannot_change(self):
        for change in ('ru','en','object'):
            candidate=copy.deepcopy(self.translated)
            category=candidate['categories'][0]
            if change=='object':category['photos'][0]['object_key']='missing'
            else:category['translations'][change]['title']='Changed'
            with self.assertRaises(ValueError):check_unchanged(self.original,candidate)

    def test_dollar_quoted_text_does_not_end_guard(self):
        sql=guard("SELECT 1 WHERE 'original $gallery_guard$ text' <> ''",'Changed')
        self.assertTrue(sql.startswith('DO $gallery_guard_$'))
        self.assertTrue(sql.endswith('$gallery_guard_$;'))


if __name__=='__main__':unittest.main()
