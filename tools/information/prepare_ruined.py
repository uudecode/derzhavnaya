"""Prepare the illustrated archive with a separate source-text preservation audit."""
import hashlib,json,re
from pathlib import Path
from urllib.parse import urljoin
from bs4 import BeautifulSoup,Comment
from prepare import SourceText,tokens

ROOT=Path('data/information/ruined')
def prepare(source):
 assert len(source['files'])==1
 f=source['files'][0];assert f['path']=='rh.html'
 assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
 assets={a['source_path']:a for a in source['assets']};assert len(assets)==68
 for a in assets.values():
  assert a['object_key']=='library/'+a['sha256']+Path(a['source_path']).suffix.lower()
 links=json.loads(Path('internal/web/legacy/links.json').read_text(encoding='utf8'))['paths']
 # Three source links put the 7 October pilgrimage under September.
 links['/news/2006/09/foto-rh-kotly.html']=links['/news/2006/10/foto-rh-kotly.html']
 audit=SourceText();audit.feed(f['text'])
 soup=BeautifulSoup(f['text'],'html5lib');body=soup.body
 for c in body.find_all(string=lambda n:isinstance(n,Comment)):c.extract()
 removed=[]
 for heading in [body.find('h5'),body.find('h2')]:removed.append(heading.get_text(' ',strip=True));heading.decompose()
 photos=[i for i in body.find_all('img') if 'magnify' not in i['src']];assert len(photos)==34
 for thumbnail in photos:
  magnifier=thumbnail.find_next('a');assert magnifier.find('img') and 'magnify' in magnifier.img['src']
  original=assets[magnifier['href'].lstrip('/')];small=assets[thumbnail['src'].lstrip('/')]
  figure=soup.new_tag('figure');link=soup.new_tag('a',href='https://media.derzhavnaya.spb.ru/'+original['object_key'])
  link['data-gallery-photo']=''
  image=soup.new_tag('img',src='https://media.derzhavnaya.spb.ru/'+small['object_key'],loading='lazy')
  caption=soup.new_tag('figcaption')
  node=magnifier.next_sibling
  while node and getattr(node,'name',None)!='br':
   following=node.next_sibling;caption.append(node.extract());node=following
  assert caption.get_text(strip=True)
  image['alt']=caption.get_text(' ',strip=True)
  # Remove only the old magnifying-glass control and its intervening spacers.
  node=thumbnail.next_sibling
  while node is not magnifier:
   following=node.next_sibling;assert getattr(node,'name',None)=='br' or not str(node).strip();node.extract();node=following
  magnifier.decompose();thumbnail.replace_with(figure)
  link.append(image);figure.append(link);figure.append(caption)
 for tag in body.find_all(True):
  if tag.name=='a':
   if 'data-gallery-photo' in tag.attrs:continue
   if not tag.get('href'):tag.attrs={};continue
   path=urljoin('/rh.html',tag['href']);assert path in links,path
   tag.attrs={'href':links[path]}
  elif tag.name=='img':continue
  else:
   tag.attrs={}
   if tag.name=='h3':tag.name='h2'
 assert tokens(' '.join(audit.parts))==tokens(' '.join(removed)+' '+body.get_text(' '))
 for node in list(body.find_all(string=True)):node.replace_with(re.sub(r'\s+',' ',str(node)))
 for img in body.find_all('img'):img['alt']=img.find_parent('figure').figcaption.get_text(' ',strip=True)
 assert tokens(' '.join(audit.parts))==tokens(' '.join(removed)+' '+body.get_text(' '))
 return {'pages':[dict(path='/ruined',section='ruined',source_path='rh.html',source_sha256=f['sha256'],title='Разрушенные храмы',body=body.decode_contents().strip())],
         'assets':source['assets'],'audit':{'full_text_preserved':True,'churches_and_chapels':22,'photos':34,'source_image_files':68,'note':'Historical accounts retained verbatim; magnifier controls replaced with linked figures; all text links resolved to migrated content.'}}

if __name__=='__main__':
 data=prepare(json.loads((ROOT/'source.json').read_text(encoding='utf8')))
 (ROOT/'catalogue.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 nodes=[str(n).strip() for n in BeautifulSoup(data['pages'][0]['body'],'html.parser').strings if n.strip()]
 Path('.temp/information/ruined-nodes.json').write_text(json.dumps(nodes,ensure_ascii=False,indent=2),encoding='utf8')
 print('Prepared',len(nodes),'text nodes;',data['audit'])
