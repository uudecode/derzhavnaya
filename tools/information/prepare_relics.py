"""Build independent relics pages with a streaming source-text audit."""
import hashlib,json,re
from collections import Counter
from pathlib import Path
from urllib.parse import urljoin,urlsplit
from bs4 import BeautifulSoup,Comment
from prepare import SourceText,tokens

ROOT=Path('data/information/relics')
SLUGS={'svytany.html':'','svytany1.html':'alexei-life','svytany10.html':'appeal',
 'svytany11.html':'alexei-icon','svytany12.html':'alexei-troparion','svytany13.html':'alexei-kontakion',
 'svytany14.html':'diveyevo-troparion','svytany15.html':'diveyevo-kontakion','svytany3.html':'diveyevo',
 'svytany5.html':'recollections','svytany6.html':'pererva','svytany7.html':'zharov',
 'svytany8.html':'akathist-excerpts','svytany9.html':'prayers','svytany-marche.html':'procession-2004',
 'svytany_derzhavnaya-.html':'sovereign-icon','svytany_derzhavnaya_history.html':'sovereign-history'}
ROUTES={k:'/relics'+('/'+v if v else '') for k,v in SLUGS.items()}
ALIASES={'svytany4.html':'svytany_derzhavnaya-.html','svytany4-.html':'svytany_derzhavnaya-.html','svytany2.html':'svytany_derzhavnaya_history.html'}
TITLES={
 '':'Наши святыни','alexei-life':'«Я хочу, чтобы все были счастливы»: к 100-летию цесаревича Алексия',
 'appeal':'Обращение прихода, 2004 год','alexei-icon':'История иконы цесаревича Алексия',
 'alexei-troparion':'Тропарь цесаревичу Алексию, глас 3','alexei-kontakion':'Кондак цесаревичу Алексию, глас 6',
 'diveyevo-troparion':'Тропарь Дивеевским святым, глас 4','diveyevo-kontakion':'Кондак Дивеевским святым, глас 8',
 'diveyevo':'Частицы мощей преподобных Марфы и Александры Дивеевских',
 'recollections':'Державная икона: воспоминания современников','pererva':'«Державный» образ Николо-Перервенской обители',
 'zharov':'Мироточивый список «Державной» иконы, написанный П. А. Жаровым',
 'akathist-excerpts':'Мамонов. Фрагменты из «Акафист Державной Божьей Матери» (1983)',
 'prayers':'Молитвы перед Державной иконой Божией Матери',
 'procession-2004':'Крестный ход к 100-летию цесаревича Алексия, 2004 год',
 'sovereign-icon':'Храмовая икона Божией Матери «Державная»','sovereign-history':'История Державной иконы Божией Матери'}

def prepare(source):
 files={f['path']:f for f in source['files']}
 assert set(files)==set(ROUTES)|{'svytany4-.html','svytany2.html'}
 for f in files.values():assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
 def source_words(name):
  a=SourceText();a.feed(files[name]['text']);return tokens(' '.join(a.parts))
 assert source_words('svytany4-.html')==source_words('svytany_derzhavnaya-.html')
 old=source_words('svytany2.html');new=source_words('svytany_derzhavnaya_history.html')
 # The newer history only adds a gallery sentence; the old article is intact.
 added=tokens('Иконография Державного образа Божией Матери можно посмотреть здесь')
 start=next(i for i in range(len(new)) if new[i:i+len(added)]==added)
 assert old==new[:start]+new[start+len(added):]
 assets={a['source_path']:a for a in source['assets'] if 'magnify' not in a['source_path']}
 links=json.loads(Path('internal/web/legacy/links.json').read_text(encoding='utf8'))['paths'].copy()
 links.update({'/'+k:v for k,v in ROUTES.items()})
 links.update({'/'+k:ROUTES[v] for k,v in ALIASES.items()})
 def media(path):return 'https://media.derzhavnaya.spb.ru/'+assets[path]['object_key']
 pages=[];audits=[]
 for name,route in ROUTES.items():
  f=files[name];assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
  audit=SourceText();audit.feed(f['text'])
  soup=BeautifulSoup(f['text'],'html5lib');body=soup.body;removed=[]
  for c in body.find_all(string=lambda n:isinstance(n,Comment)):c.extract()
  for t in list(body.find_all(['font','span','u'])):t.unwrap()
  # Only the repeated section label and old image-window controls are removed.
  nav=next(t for t in body.find_all(['center','h5']) if t.get_text(' ',strip=True)=='НАШИ СВЯТЫНИ')
  removed.append(nav.get_text(' ',strip=True));nav.decompose()
  for a in list(body.find_all('a')):
   href=a.get('href','');u=urlsplit(urljoin('/'+name,href))
   if u.path.lstrip('/') in assets and not u.netloc:
    path=u.path.lstrip('/');img=a.find('img')
    if img and 'magnify' in img.get('src',''):
     preview=a.find_previous('img');assert 'magnify' not in preview['src']
    elif not img:preview=a.find_previous('img')
    else:preview=img
    assert preview is not None
    if preview is not img:
     removed.append(a.get_text(' ',strip=True));a.decompose()
     a=soup.new_tag('a',href=media(path));preview.wrap(a)
    a.attrs={'href':media(path),'data-gallery-photo':''}
   elif href:
    if not u.netloc or u.hostname in ('derzhavnaya.spb.ru','www.derzhavnaya.spb.ru'):
     assert u.path in links,(name,href)
     a.attrs={'href':links[u.path]}
    else:a.attrs={'href':href,'rel':'noopener noreferrer'}
  for img in list(body.find_all('img')):
   assert 'magnify' not in img['src']
   path=urlsplit(urljoin('/'+name,img['src'])).path.lstrip('/')
   img.attrs={'src':media(path),'alt':img.get('alt') or TITLES[SLUGS[name]],'loading':'lazy'}
   if not img.find_parent('a'):
    originals={'img/aleksey.jpg':'img/alexey_500x674.jpg','img/dershavnay.jpg':'img/derzhavnaya_416x551.jpg',
               'img/relics.jpg':'img/relics_456x550.jpg','img/derzhavnaya02_small.jpg':'img/derzhavnaya02.jpg'}
    a=soup.new_tag('a',href=media(originals.get(path,path)));a['data-gallery-photo']='';img.wrap(a)
   a=img.find_parent('a');a.wrap(soup.new_tag('figure'))
  # Legacy tables only arranged prose and images; preserve their reading order.
  for t in list(body.find_all(['table','tbody','tr','td','center'])):
   if t.name=='td' and t.get('colspan')=='2' and t.find(['strong','b']) and name=='svytany.html':
    h=soup.new_tag('h2');h.string=t.get_text(' ',strip=True);t.clear();t.append(h)
   t.unwrap()
  for t in body.find_all(True):
   if t.name not in ('a','img'):t.attrs={}
  for n in list(body.find_all(string=True)):n.replace_with(re.sub(r'\s+',' ',str(n)))
  assert Counter(tokens(' '.join(audit.parts)))==Counter(tokens(' '.join(removed)+' '+body.get_text(' '))),name
  # Empty paragraphs and spacer breaks carry no source words.
  for p in list(body.find_all('p')):
   if not p.get_text(strip=True) and not p.find(['img','a']):p.decompose()
  content=body.decode_contents().strip()
  if name=='svytany.html':
   heading=body.find_all('h2')[-1];a=soup.new_tag('a',href='/relics/diveyevo')
   a.string=heading.get_text();heading.clear();heading.append(a)
   groups=[]
   for heading,figure,listing in zip(body.find_all('h2'),body.find_all('figure'),body.find_all('ul')):
    group=soup.new_tag('div')
    for node in (heading,figure,listing):group.append(node.extract())
    groups.append(group)
   assert not tokens(body.get_text(' '))
   body.clear()
   for group in groups:body.append(group)
   assert Counter(tokens(' '.join(audit.parts)))==Counter(tokens(' '.join(removed)+' '+body.get_text(' ')))
   content=body.decode_contents().strip()
  if name=='svytany_derzhavnaya-.html':
   content='<p>Большая храмовая икона Божией Матери «Державная» была написана к престольному празднику 2005 года и освящена перед Всенощным бдением. Об этом рассказывает <a href="/history">история храма</a>. Изображения Державной иконы собраны в <a href="/gallery/sovereign-iconography">фотогалерее</a>.</p><h2>Раннее описание, до 2005 года</h2><p>Ниже сохранён ранний текст, написанный до появления храмовой иконы.</p>'+content
  pages.append(dict(path=route,section='relics',source_path=name,source_sha256=f['sha256'],title=TITLES[SLUGS[name]],body=content))
  audits.append(dict(source_path=name,words=len(tokens(' '.join(audit.parts))),removed_controls=removed))
 return {'pages':pages,'assets':list(assets.values()),'aliases':{k:ROUTES[v] for k,v in ALIASES.items()},
         'audit':{'text_preserved':audits,'duplicate_sources':['svytany2.html','svytany4-.html'],'source_files':len(files)}}

if __name__=='__main__':
 data=prepare(json.loads((ROOT/'source.json').read_text(encoding='utf8')))
 (ROOT/'catalogue.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Prepared',len(data['pages']),'pages and',len(data['assets']),'image files')
