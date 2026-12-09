import copy,json,unittest
from unittest.mock import patch
from bs4 import BeautifulSoup
import prepare_ruined
from prepare_ruined import ROOT,prepare
from build_ruined import build,MIGRATION
from build_migration import digits

class RuinedTest(unittest.TestCase):
 def test_complete_reproducible_illustrated_archive(self):
  sql,rows=build();self.assertEqual(sql,MIGRATION.read_text(encoding='utf8'))
  self.assertEqual(rows,json.loads((ROOT/'localized.json').read_text(encoding='utf8'))['translations'])
  catalogue=json.loads((ROOT/'catalogue.json').read_text(encoding='utf8'))
  page=catalogue['pages'][0];original=BeautifulSoup(page['body'],'html.parser')
  urls={'https://media.derzhavnaya.spb.ru/'+a['object_key'] for a in catalogue['assets']}
  used=set()
  for p in [page]+rows:
   soup=BeautifulSoup(p['body'],'html.parser')
   self.assertEqual(digits(original.get_text()),digits(soup.get_text()))
   self.assertEqual(len(soup.find_all('h2')),22)
   self.assertEqual(len(soup.find_all('figure')),34)
   self.assertEqual(len(soup.find_all('img')),34)
   self.assertEqual([(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in original.find_all(True)],[(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in soup.find_all(True)])
   for f in soup.find_all('figure'):
    self.assertEqual(f.img['alt'],f.figcaption.get_text(' ',strip=True))
    self.assertTrue(f.img['alt']);self.assertEqual(f.img['loading'],'lazy')
    self.assertIn('data-gallery-photo',f.a.attrs)
    for url in (f.a['href'],f.img['src']):self.assertIn(url,urls);used.add(url)
   for a in soup.find_all('a',href=True):self.assertTrue(a['href'].startswith(('/gallery/','/lib/read/','https://media.derzhavnaya.spb.ru/library/')))
   self.assertFalse(soup.find_all(['script','iframe']))
  self.assertEqual(used,urls)
  self.assertEqual(len(original.select('a[href="/gallery/album-c9983ccae2020d66"]')),3)

 def test_source_audit_rejects_lost_text_or_caption(self):
  source=json.loads((ROOT/'source.json').read_text(encoding='utf8'))
  for damage in ('paragraph','caption'):
   def damaged(*args,**kwargs):
    soup=BeautifulSoup(*args,**kwargs)
    if damage=='paragraph':soup.body.find('p').decompose()
    else:
     magnifier=soup.body.find('img').find_next('a')
     magnifier.next_sibling.replace_with('Deleted caption')
    return soup
   with patch.object(prepare_ruined,'BeautifulSoup',damaged):
    with self.assertRaises(AssertionError):prepare(source)
  changed=copy.deepcopy(source);changed['files'][0]['text']+='changed'
  with self.assertRaises(AssertionError):prepare(changed)

if __name__=='__main__':unittest.main()
