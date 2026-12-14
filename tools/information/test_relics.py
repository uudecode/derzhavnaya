import copy,json,unittest
from unittest.mock import patch
from pathlib import Path
from bs4 import BeautifulSoup
import prepare_relics
from prepare_relics import ROOT,prepare,ROUTES,ALIASES
from build_relics import build,MIGRATION
from build_migration import digits

class RelicsTest(unittest.TestCase):
 def test_complete_reproducible_catalogue(self):
  sql,rows=build();self.assertEqual(sql,MIGRATION.read_text(encoding='utf8'))
  data=json.loads((ROOT/'catalogue.json').read_text(encoding='utf8'))
  self.assertEqual(len(data['pages']),17);self.assertEqual(len(rows),34)
  self.assertEqual(rows,json.loads((ROOT/'localized.json').read_text(encoding='utf8'))['translations'])
  targets=set(ROUTES.values());links=json.loads(Path('internal/web/legacy/links.json').read_text(encoding='utf8'))['paths']
  for p in data['pages']:
   original=BeautifulSoup(p['body'],'html.parser')
   for r in [p]+[r for r in rows if r['page_path']==p['path']]:
    soup=BeautifulSoup(r['body'],'html.parser')
    self.assertEqual(digits(original.get_text()),digits(soup.get_text()))
    self.assertEqual([(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in original.find_all(True)],[(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in soup.find_all(True)])
    self.assertFalse(soup.find_all(['script','iframe','table','font']))
    for a in soup.find_all('a'):
     href=a['href'];self.assertNotIn('://derzhavnaya.spb.ru',href)
     if href.startswith('/relics'):self.assertIn(href,targets)
    for img in soup.find_all('img'):
     self.assertTrue(img['src'].startswith('https://media.derzhavnaya.spb.ru/library/'))
     self.assertIsNotNone(img.find_parent('a').get('data-gallery-photo'))
  for old,dest in ALIASES.items():self.assertEqual(links['/'+old],ROUTES[dest])
  root=BeautifulSoup(data['pages'][0]['body'],'html.parser')
  self.assertEqual(len(root.find_all('h2')),3)
  self.assertEqual(len(root.find_all('figure')),3)

 def test_independent_text_audit_detects_cleaner_loss(self):
  source=json.loads((ROOT/'source.json').read_text(encoding='utf8'))
  real=BeautifulSoup
  def damaged(*args,**kw):
   soup=real(*args,**kw)
   for p in soup.find_all('p'):
    if len(p.get_text(strip=True))>100:p.decompose();break
   return soup
  with patch.object(prepare_relics,'BeautifulSoup',damaged):
   with self.assertRaises(AssertionError):prepare(source)
  changed=copy.deepcopy(source);changed['files'][0]['text']+='changed'
  with self.assertRaises(AssertionError):prepare(changed)

if __name__=='__main__':unittest.main()
