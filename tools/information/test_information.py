import copy,json,unittest
from pathlib import Path
from unittest.mock import patch
from bs4 import BeautifulSoup
import prepare
from build_migration import build,checked
from build_links import build as build_links

class InformationTest(unittest.TestCase):
 def test_legacy_registry_matches_migrated_catalogues(self):
  self.assertEqual(build_links(),json.loads(Path('internal/web/legacy/links.json').read_text(encoding='utf8')))
 def test_reproducible_seed_and_links(self):
  sql,rows=build()
  self.assertEqual(sql,Path('schema/migrations/00022_information_pages.sql').read_text(encoding='utf8'))
  self.assertEqual(rows,json.loads(Path('data/information/localized.json').read_text(encoding='utf8'))['translations'])
  pages=json.loads(Path('data/information/catalogue.json').read_text(encoding='utf8'))['pages']
  routes={p['path'] for p in pages}|{'/gallery/our-pilgrimages'}
  for page in pages+rows:
   soup=BeautifulSoup(page['body'],'html.parser')
   self.assertFalse(soup.find_all(['form','script','iframe','img']))
   for a in soup.find_all('a'):
    self.assertTrue(a['href'] in routes or a['href'].startswith('https://'))
  self.assertEqual(len(rows),10)

 def test_independent_audit_catches_lost_paragraph(self):
  source=json.loads(Path('data/information/source.json').read_text(encoding='utf8'))
  def damaged(*args,**kwargs):
   soup=BeautifulSoup(*args,**kwargs)
   if soup.body and soup.body.find('table'):soup.body.find('table').decompose()
   return soup
  with patch.object(prepare,'BeautifulSoup',damaged):
   with self.assertRaises(AssertionError):prepare.prepare(source)

 def test_source_hash_and_translation_guards(self):
  source=json.loads(Path('data/information/source.json').read_text(encoding='utf8'))
  damaged=copy.deepcopy(source);damaged['files'][0]['text']+='x'
  with self.assertRaises(AssertionError):prepare.prepare(damaged)
  for bad in ('Article 7','Article 4 <script>','Статья 4',''):
   with self.assertRaises(AssertionError):checked('Статья 4',bad)
  self.assertEqual(checked('Статья 4','Article 4'),'Article 4')

if __name__=='__main__':unittest.main()
