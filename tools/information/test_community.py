import copy,json,re,unittest
from pathlib import Path
from unittest.mock import patch
from bs4 import BeautifulSoup
import prepare_community
from build_community import build,checked,MIGRATION
from build_migration import digits
from prepare_community import ROOT,prepare

class CommunityTest(unittest.TestCase):
 def test_reproducible_and_complete(self):
  sql,rows=build()
  self.assertEqual(sql,MIGRATION.read_text(encoding='utf8'))
  self.assertEqual(rows,json.loads((ROOT/'localized.json').read_text(encoding='utf8'))['translations'])
  catalogue=json.loads((ROOT/'catalogue.json').read_text(encoding='utf8'))
  for p in catalogue['pages']:
   original=BeautifulSoup(p['body'],'html.parser')
   for r in [r for r in rows if r['page_path']==p['path']]:
    translated=BeautifulSoup(r['body'],'html.parser')
    self.assertEqual(digits(original.get_text()),digits(translated.get_text()))
    self.assertEqual([(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in original.find_all(True)],[(t.name,{k:v for k,v in t.attrs.items() if k!='alt'}) for t in translated.find_all(True)])
    self.assertEqual(len(translated.find_all('img')),3 if p['path']=='/helios' else 0)
   for p2 in [p]+[r for r in rows if r['page_path']==p['path']]:
    soup=BeautifulSoup(p2['body'],'html.parser')
    for a in soup.find_all('a'):
     self.assertFalse(re.match(r'https?://(?:www\.)?derzhavnaya\.spb\.ru/',a['href']))
    if p['path']=='/contacts':
     for wallet in ('R506936892275','Z565874080535','E162288026904','U172787073033','B302292877084'):
      self.assertIn(wallet,soup.get_text())

 def test_independent_audit_catches_dropped_text(self):
  source=json.loads((ROOT/'source.json').read_text(encoding='utf8'))
  def damaged(*args,**kwargs):
   soup=BeautifulSoup(*args,**kwargs)
   soup.body.find('p').decompose()
   return soup
  with patch.object(prepare_community,'BeautifulSoup',damaged):
   with self.assertRaises(AssertionError):prepare(source)
  altered=copy.deepcopy(source);altered['files'][0]['text']+='corruption'
  with self.assertRaises(AssertionError):prepare(altered)

 def test_route_and_payment_guards(self):
  for old,new in [('486в','486b'),('R506936892275','R506936892276'),('Адрес','Адрес'),('Адрес','<script>')]:
   with self.assertRaises(AssertionError):checked(old,new)
  self.assertEqual(checked('маршрут 486в','bus 486в'),'bus 486в')

if __name__=='__main__':unittest.main()
