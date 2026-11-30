import copy
import unittest
import json
import tempfile
from pathlib import Path

from translate import apply_overrides, batches, merge, uid, units, validate


class TranslationTests(unittest.TestCase):
    def test_rejects_missing_ids_and_preserves_markup_numbers_and_links(self):
        item={'id':'a','source':'<p>15.03.2005 <a href="https://example.org/2005">Храм</a></p>','format':'html'}
        good={'id':'a','en':'<p>15.03.2005 <a href="https://example.org/2005">Church</a></p>',
              'fr':'<p>15.03.2005 <a href="https://example.org/2005">Église</a></p>'}
        self.assertEqual(validate([item],[good]),[])
        with self.assertRaises(ValueError):validate([item],[])
        for bad in [good['en'].replace('2005','2006'),good['en'].replace('<p>','<div>'),good['en'].replace('Church','Храм')]:
            self.assertTrue(validate([item],[dict(good,en=bad)]))

    def test_merge_preserves_existing_translation_and_russian(self):
        old={'title':'Hand-edited title','description':'Existing','slug':'hand-edited'}
        manifest={'categories':[{'code':'album-test','translations':{'ru':{'title':'Храм','description':'','slug':'hram'},'en':old},
            'photos':[{'translations':{'ru':{'caption':'Храм','alt':'Храм'}}}]}]}
        original=copy.deepcopy(manifest)
        work=units(manifest)
        self.assertEqual(len(work),1)
        result=merge(manifest,{uid('Храм','text'):{'en':'Church','fr':'Église'}})
        self.assertEqual(manifest,original)
        category=result['categories'][0]
        self.assertEqual(category['translations']['en'],old)
        self.assertEqual(category['translations']['ru'],original['categories'][0]['translations']['ru'])
        self.assertEqual(category['translations']['fr']['title'],'Église')
        self.assertEqual(category['photos'][0]['translations']['en'],{'caption':'Church','alt':'Church'})

    def test_batches_keep_long_text_intact(self):
        work=[{'source':'a'*7000},{'source':'b'}]
        self.assertEqual(list(batches(work)),[[work[0]],[work[1]]])

    def test_manual_override_preserves_numeric_value(self):
        items=[{'id':'a','source':'1,5 года','format':'text'}]
        rows={'a':{'id':'a','en':'1,5 years','fr':'1,5 an'}}
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'overrides.json'
            path.write_text(json.dumps([{'id':'a','lang':'en','value':'1.5 years'}]),encoding='utf-8')
            apply_overrides(items,rows,path)
            self.assertEqual(rows['a']['en'],'1.5 years')
            path.write_text(json.dumps([{'id':'a','lang':'en','value':'9 years'}]),encoding='utf-8')
            with self.assertRaises(ValueError):apply_overrides(items,rows,path)


if __name__=='__main__':unittest.main()
