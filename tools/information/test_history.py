import copy,json,unittest
from unittest.mock import patch
from bs4 import BeautifulSoup
import prepare_history
from prepare_history import ROOT,prepare
from build_history import build,MIGRATION
from build_migration import digits

class HistoryTest(unittest.TestCase):
 def test_reproducible_complete_history(self):
  sql,rows=build();self.assertEqual(sql,MIGRATION.read_text(encoding='utf8'))
  self.assertEqual(rows,json.loads((ROOT/'localized.json').read_text(encoding='utf8'))['translations'])
  p=json.loads((ROOT/'catalogue.json').read_text(encoding='utf8'))['pages'][0]
  original=BeautifulSoup(p['body'],'html.parser')
  self.assertEqual(len(original.find_all('p')),22)
  for row in [p]+rows:
   soup=BeautifulSoup(row['body'],'html.parser')
   self.assertEqual(digits(original.get_text()),digits(soup.get_text()))
   self.assertEqual([(t.name,t.attrs) for t in original.find_all(True)],[(t.name,t.attrs) for t in soup.find_all(True)])
   self.assertEqual(len(soup.find_all('a')),9)
   self.assertFalse(soup.find_all(['script','iframe','img']))
   for a in soup.find_all('a'):self.assertTrue(a['href']=='/' or a['href'].startswith('/gallery/'))
  # Changed word order across anchor boundaries must not join words together.
  en=BeautifulSoup(rows[0]['body'],'html.parser').get_text()
  fr=BeautifulSoup(rows[1]['body'],'html.parser').get_text()
  self.assertIn('this website was launched.',en)
  self.assertIn('ce site a été inauguré.',fr)
  self.assertIn('Mother of God was painted',en)
  self.assertIn('« Souveraine » a été peinte',fr)

 def test_independent_source_audit(self):
  source=json.loads((ROOT/'source.json').read_text(encoding='utf8'))
  def damaged(*args,**kwargs):
   soup=BeautifulSoup(*args,**kwargs);soup.body.find_all('p')[-1].decompose();return soup
  with patch.object(prepare_history,'BeautifulSoup',damaged):
   with self.assertRaises(AssertionError):prepare(source)
  damaged_source=copy.deepcopy(source);damaged_source['files'][0]['text']+='changed'
  with self.assertRaises(AssertionError):prepare(damaged_source)

if __name__=='__main__':unittest.main()
