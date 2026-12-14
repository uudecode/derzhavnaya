"""Build the remaining public archive, with an independent source-text audit."""
import base64,hashlib,json,re,sys
from collections import Counter
from pathlib import Path
from urllib.parse import urljoin,urlsplit,unquote
from bs4 import BeautifulSoup,Comment
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'information'))
from prepare import SourceText,tokens

ROOT=Path('data/cutover')
def build():
 source=json.loads((ROOT/'source.json').read_text(encoding='utf8'))
 registry=json.loads(Path('internal/web/legacy/links.json').read_text(encoding='utf8'))['paths']
 routes={p['source_path']:'/archive/'+hashlib.sha256(p['source_path'].encode()).hexdigest()[:16] for p in source['pages']}
 assets={a['source_path']:'https://media.derzhavnaya.spb.ru/'+a['object_key'] for a in source['assets']}
 links={**registry,**{'/'+k:v for k,v in routes.items()},**{'/'+k:v for k,v in assets.items()}}
 links.update({'/talk/':'/talks','/talk/index.html':'/talks','/urist.html':'/lawyer','/timetable.html':'/schedule','/stan.html':'/music','/search.html':'/search','/novosti.html':'https://pravoslavie.ru/'})
 links['/news/07/gatchina-droit.html']=links['/news/2006/07/gatchina-droit.html']
 for old,new in [('putilov-premiere.html','putilov-premier.html'),('putilov-view.html','putilov-vie.html')]:links['/news/2005/5/'+old]=links['/news/2005/5/'+new]
 links['/news/2004/11/kamno.html"']=links['/news/2004/11/kamno.html']
 pages=[];unresolved=set()
 for p in source['pages']:
  raw=base64.b64decode(p['raw']);assert hashlib.sha256(raw).hexdigest()==p['sha256']
  audit=SourceText();audit.feed(p['text'])
  soup=BeautifulSoup(p['text'].replace('<a href="<a href="','<a href="'),'html5lib');body=soup.body
  title=soup.title.get_text(' ',strip=True) if soup.title else p['source_path']
  title=title.split('::')[-1].strip() or p['source_path']
  title=BeautifulSoup(title,'html.parser').get_text(' ',strip=True)
  title={'eng/library/index.html':'Orthodox library','eng/links.html':'Links','fr/links.html':'Liens vers d’autres sites','fr/contact.html':'Notre adresse'}.get(p['source_path'],title)
  if p['source_path']=='links-spb.html':title='Православные сайты Санкт-Петербурга'
  if p['source_path']=='links-derzhavnaya.html':title='Храмы Державной иконы Божией Матери'
  for c in body.find_all(string=lambda x:isinstance(x,Comment)):c.extract()
  for t in list(body.find_all(['script','style'])):t.decompose()
  for t in body.find_all('textarea'):t.name='pre';t.attrs={}
  for t in list(body.find_all(['font','center','form','html','head','body','noscript'])):t.unwrap()
  for t in list(body.find_all(True)):
   attrs={}
   for key in ('id','colspan','rowspan'):
    if t.get(key):attrs[key]=t[key]
   if t.get('name') and t.name=='a':attrs['id']=t['name']
   if t.name in ('a','img'):
    key='href' if t.name=='a' else 'src';old=t.get(key,'');u=urlsplit(urljoin('https://derzhavnaya.spb.ru/'+p['source_path'],old));target=old
    if u.hostname in ('derzhavnaya.spb.ru','www.derzhavnaya.spb.ru'):
     if u.path=='/'+p['source_path'] and u.fragment:target='#'+u.fragment
     else:
      target=links.get(unquote(u.path),'')
      if target and u.fragment:target+='#'+u.fragment
      if not target:unresolved.add(u.path)
    if target:attrs[key]=target
    if t.name=='img':
     if target.startswith('https://media.derzhavnaya.spb.ru/library/'):
      attrs.update(alt=t.get('alt',''),loading='lazy')
     else:
      t.name='span';t.clear();t.string=t.get('alt','');attrs={}
   t.attrs=attrs
  # Original prose survives cleanup even when a missing image adds its alt text.
  want=Counter(tokens(' '.join(audit.parts)));got=Counter(tokens(body.get_text(' ')))
  assert not want-got,(p['source_path'],want-got)
  for a in body.find_all('a',href=True):
   href=a['href']
   if href.startswith('https://media.derzhavnaya.spb.ru/library/'):
    if a.find('img') and href.endswith(('.jpg','.jpeg','.png','.gif','.webp')):
     a['data-gallery-photo']='';a.img['src']=href
    elif href.endswith(('.mp4','.mp3')):
     player=soup.new_tag('video' if href.endswith('.mp4') else 'audio',src=href,controls='',preload='none');a.insert_after(player)
  locale='en' if p['source_path'].startswith('eng/') else 'fr' if p['source_path'].startswith('fr/') else 'ru'
  cleaned='\n'.join(line.rstrip() for line in body.decode_contents().splitlines()).strip()
  pages.append(dict(path=routes[p['source_path']],source_path=p['source_path'],source_sha256=p['sha256'],title=title,body=cleaned,locale=locale))
 recordings=[dict(source_path=a['source_path'],url=assets[a['source_path']],video=a['source_path'].endswith('.mp4')) for a in source['assets'] if a['source_path'].endswith(('.mp3','.mp4'))]
 catalogue=dict(pages=pages,assets=source['assets'],recordings=recordings,missing=source['missing'],unresolved=sorted(unresolved),routes=routes)
 (ROOT/'catalogue.json').write_text(json.dumps(catalogue,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 def q(x):return "'"+x.replace("'","''")+"'"
 sql=['-- +goose Up','-- +goose StatementBegin',"CREATE TABLE web.archive_page (path text PRIMARY KEY, source_path text NOT NULL UNIQUE, source_sha256 text NOT NULL, title text NOT NULL, body text NOT NULL, locale text NOT NULL CHECK(locale IN ('ru','en','fr')));"]
 for p in pages:sql.append('INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('+','.join(q(p[k]) for k in ['path','source_path','source_sha256','title','body','locale'])+');')
 sql.append('CREATE TABLE web.archive_recording (source_path text PRIMARY KEY, url text NOT NULL, video boolean NOT NULL);')
 for r in recordings:sql.append('INSERT INTO web.archive_recording(source_path,url,video) VALUES('+q(r['source_path'])+','+q(r['url'])+','+str(r['video']).lower()+');')
 ui={'archive.title':['Архив и полезные ссылки','Archive and useful links','Archives et liens utiles'],'archive.notice':['Историческая публикация. Сведения и внешние ссылки сохранены по старому сайту; они могут быть неактуальны.','Historical publication. Information and external links are preserved from the old website and may be out of date.','Publication historique. Les informations et les liens externes proviennent de l’ancien site et peuvent être obsolètes.'],'archive.original':['Материал показан на языке оригинала.','This material is shown in its original language.','Ce contenu est présenté dans sa langue d’origine.'],'search.title':['Поиск по сайту','Search the site','Rechercher sur le site'],'search.submit':['Найти','Search','Rechercher'],'search.library':['Поиск по библиотеке','Search the library','Rechercher dans la bibliothèque'],'search.web':['Поиск по всему сайту в Google','Search the whole site with Google','Rechercher sur tout le site avec Google']}
 ui['archive.recordings']=['Аудио и видео из архива','Archive audio and video','Archives audio et vidéo']
 for key,values in ui.items():
  for lang,value in zip(['ru','en','fr'],values):sql.append('INSERT INTO web.translation(key,lang,value) VALUES('+','.join(map(q,[key,lang,value]))+') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;')
 sql+=['-- +goose StatementEnd','-- +goose Down','-- +goose StatementBegin','DROP TABLE web.archive_recording;','DROP TABLE web.archive_page;', 'DELETE FROM web.translation WHERE key IN ('+','.join(q(k) for k in ui)+');','-- +goose StatementEnd']
 Path('schema/migrations/00032_remaining_archive.sql').write_text('\n'.join(line.rstrip() for line in '\n'.join(sql).splitlines())+'\n',encoding='utf8')
 Path('web/verification').mkdir(exist_ok=True)
 for name,raw in source['verification'].items():Path('web/verification',name).write_bytes(base64.b64decode(raw))
 print(json.dumps({'pages':len(pages),'assets':len(source['assets']),'unresolved':sorted(unresolved)},ensure_ascii=False))
if __name__=='__main__':build()
