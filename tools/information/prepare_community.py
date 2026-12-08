"""Prepare contacts and Helios; audit text with an independent streaming parser."""
import hashlib, json, re
from pathlib import Path
from bs4 import BeautifulSoup, Comment
from prepare import SourceText, tokens

ROOT=Path('data/information/community')
TITLES={'contact.html':('/contacts','Как нас найти'), 'road.html':('/helios','Центр «Гелиос»: дорога к храму')}
ALT={'img/valentina.jpg':['Валентина В. Урбаневич','Valentina V. Urbanevich','Valentina V. Urbanevitch'],
     'img/gelios.jpg':['Вывеска центра «Гелиос»','The Helios centre sign','Enseigne du centre Hélios'],
     'img/img25.jpg':['Групповая фотография у здания центра','Group photograph outside the centre','Photographie de groupe devant le centre']}

def prepare(source):
 assert {f['path'] for f in source['files']}==set(TITLES)
 assets={a['source_path']:a for a in source['assets']}
 assert set(assets)==set(ALT)
 for a in assets.values():
  assert a['object_key']=='library/'+a['sha256']+'.jpg' and re.fullmatch('[a-f0-9]{64}',a['sha256']) and a['size']>0
 pages=[]
 for f in source['files']:
  assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
  # Decode the old JavaScript-protected email without executing JavaScript.
  raw=re.sub(r'<script\b[^>]*>.*?</script>','',f['text'],flags=re.S|re.I)
  raw=re.sub(r'<noscript>.*?</noscript>','<a href="mailto:mail@derzhavnaya.spb.ru">mail@derzhavnaya.spb.ru</a>',raw,flags=re.S|re.I)
  audit=SourceText();audit.feed(raw)
  soup=BeautifulSoup(raw,'html5lib');body=soup.body
  for c in body.find_all(string=lambda x:isinstance(x,Comment)):c.extract()
  heading=body.find('h5');removed=heading.get_text(' ',strip=True);heading.decompose()
  for tag in list(body.find_all(True)):
   attrs={}
   if tag.name=='a':attrs={'href':tag['href'].replace('http://maps.yandex.ru/','https://maps.yandex.ru/')}
   if tag.name=='img':
    key=tag['src'].lstrip('/');a=assets[key]
    attrs={'src':'https://media.derzhavnaya.spb.ru/'+a['object_key'],'alt':ALT[key][0],'loading':'lazy'}
   tag.attrs=attrs
   if tag.name in ('font','u'):tag.unwrap()
   elif tag.name=='h5':tag.name='h2'
   elif tag.name=='h3':tag.name='p'
  assert tokens(' '.join(audit.parts))==tokens(removed+' '+body.get_text(' ')),f['path']
  # Normalise formatting whitespace, retaining every source word in order.
  for node in list(body.find_all(string=True)):
   node.replace_with(re.sub(r'\s+',' ',str(node)))
  assert tokens(' '.join(audit.parts))==tokens(removed+' '+body.get_text(' ')),f['path']
  path,title=TITLES[f['path']]
  pages.append(dict(path=path,section=path[1:],source_path=f['path'],source_sha256=f['sha256'],title=title,body=body.decode_contents().strip()))
 return {'pages':pages,'assets':source['assets'],'audit':{'full_text_preserved':2,'email':'Legacy script replaced with a mailto link.','images':3,'confirmed_by_owner':'Address, bank details and all WebMoney identifiers confirmed current on 2026-12-08.'}}

if __name__=='__main__':
 data=prepare(json.loads((ROOT/'source.json').read_text(encoding='utf8')))
 (ROOT/'catalogue.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 for p in data['pages']:
  print(p['path'])
  for i,n in enumerate(n for n in BeautifulSoup(p['body'],'html.parser').strings if n.strip()):print(i,str(n).strip())
