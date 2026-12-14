import collections,json,unittest
from pathlib import Path
from bs4 import BeautifulSoup
from build import build,read,ROOT,SourceText,tokens

class MusicImportTests(unittest.TestCase):
    def test_catalogue_complete_and_reproducible(self):
        result=build()
        self.assertEqual(result,read(ROOT/'catalogue.json'))
        source=read(ROOT/'source.json')['catalogue']
        for kind in ('sections','subsections','items'):
            self.assertEqual({r['id'] for r in result[kind]},{r['id'] for r in source[kind]})
        self.assertEqual(sum(i['kind']=='score' for i in result['items']),39)
        self.assertEqual(sum(i['kind']=='article' for i in result['items']),6)
        self.assertEqual(sum(i['kind']=='external' for i in result['items']),1)

    def test_prose_survives_independent_of_import_cleaner(self):
        source=read(ROOT/'source.json')['catalogue']
        prepared={r['id']:r for r in read(ROOT/'catalogue.json')['subsections']}
        for s in source['subsections']:
            audit=SourceText();audit.feed((s['header'] or '')+(s['footer'] or ''))
            old=collections.Counter(tokens(' '.join(audit.parts)))
            new=collections.Counter(tokens(BeautifulSoup(prepared[s['id']]['body'],'html5lib').get_text(' ')))
            # The old decorative MIDI icon becomes an accessible text link.
            new.subtract({'MIDI':1} if s['id']==20 else {})
            self.assertEqual(+old,+new,s['id'])

    def test_tiff_thumbnails_are_not_pages(self):
        assets=read(ROOT/'assets.json')['assets']
        score=assets['lib/stepen-ionafan.zip']
        self.assertEqual(len(score['pages']),16)
        self.assertEqual(len(score['excluded_frames']),16)
        self.assertEqual([p['member'] for p in score['pages']],[f'{i:04}.tif' for i in range(1,17)])
        self.assertTrue(all(p['width']>1000 and p['height']>1000 for p in score['pages']))
        # Shared scores in the liturgy and Znamenny collections use the same media.
        items={i['id']:i for i in read(ROOT/'catalogue.json')['items']}
        self.assertEqual(items[58]['pages'],items[70]['pages'])
        self.assertEqual(items[61]['pages'],items[71]['pages'])

    def test_no_dependency_on_retired_site(self):
        d=read(ROOT/'catalogue.json')
        for item in d['items']:
            self.assertFalse('derzhavnaya.spb.ru' in item['file_url'] and not item['file_url'].startswith('https://media.'))
            for field in ('pages','midi'):
                self.assertTrue(all(p['url'].startswith('https://media.derzhavnaya.spb.ru/library/') for p in item[field]))
        for sub in d['subsections']:
            self.assertNotIn('href="/img/',sub['body']);self.assertNotIn('src="/img/',sub['body'])

if __name__=='__main__':unittest.main()
