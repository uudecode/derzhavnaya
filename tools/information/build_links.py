"""Build the public legacy URL registry from the committed migration catalogues."""
import json
from pathlib import Path

def build():
 library=json.loads(Path('data/library/catalogue.json').read_text(encoding='utf8'))
 gallery=json.loads(Path('data/gallery/catalogue.json').read_text(encoding='utf8'))
 information=json.loads(Path('data/information/catalogue.json').read_text(encoding='utf8'))
 community=json.loads(Path('data/information/community/catalogue.json').read_text(encoding='utf8'))
 links={'/':'/','/index.html':'/','/eng/index.html':'/','/fr/index.html':'/','/foto.html':'/gallery','/news.html':'/news?section=church',
        '/cite_news.html':'/news?section=site','/pray_for/':'/prayers','/pray_for/index.html':'/prayers',
        '/thought/':'/thoughts','/thought/index.html':'/thoughts','/mysli.html':'/thoughts',
        '/libary.html':'/lib','/libary.htm':'/lib','/libary2.html':'/lib','/eng/library.html':'/lib',
        '/contact.html':'/contacts'}
 for p in library['documents']:links['/'+p['source_path']]='/lib/read/'+p['code']
 for p in library['assets']:links['/'+p['source_path']]='https://media.derzhavnaya.spb.ru/'+p['object_key']
 for p in gallery['assets']:links['/'+p['source_path']]='https://media.derzhavnaya.spb.ru/'+p['object_key']
 for p in gallery['categories']:
  if p.get('source_path'):links['/'+p['source_path']]='/gallery/'+p['code']
 for p in information['pages']:links['/'+p['source_path']]=p['path']
 history=json.loads(Path('data/information/history/catalogue.json').read_text(encoding='utf8'))
 ruined=json.loads(Path('data/information/ruined/catalogue.json').read_text(encoding='utf8'))
 for p in ruined['pages']:links['/'+p['source_path']]=p['path']
 for p in ruined['assets']:
  links.setdefault('/'+p['source_path'],'https://media.derzhavnaya.spb.ru/'+p['object_key'])
 links['/news/2006/09/foto-rh-kotly.html']=links['/news/2006/10/foto-rh-kotly.html']
 for p in history['pages']:links['/'+p['source_path']]=p['path']
 for p in community['pages']:links['/'+p['source_path']]=p['path']
 for p in community['assets']:links['/'+p['source_path']]='https://media.derzhavnaya.spb.ru/'+p['object_key']
 relics=json.loads(Path('data/information/relics/catalogue.json').read_text(encoding='utf8'))
 for p in relics['pages']:links['/'+p['source_path']]=p['path']
 for old,new in relics['aliases'].items():links['/'+old]=new
 for p in relics['assets']:links.setdefault('/'+p['source_path'],'https://media.derzhavnaya.spb.ru/'+p['object_key'])
 archive=json.loads(Path('data/cutover/catalogue.json').read_text(encoding='utf8'))
 for p in archive['pages']:links['/'+p['source_path']]=p['path']
 for p in archive['assets']:links.setdefault('/'+p['source_path'],'https://media.derzhavnaya.spb.ru/'+p['object_key'])
 music=json.loads(Path('data/music/assets.json').read_text(encoding='utf8'))
 for name,p in music['assets'].items():links.setdefault('/'+name,p['url'])
 links.update({'/talk.html':'/talks','/talk/':'/talks','/talk/index.html':'/talks',
  '/urist.html':'/lawyer','/relics/index.html':'/relics','/timetable.html':'/schedule','/timetable-.html':'/schedule',
  '/fr/timetable.html':'/schedule','/search.html':'/search','/eng/yandex_search.html':'/search','/fr/yandex_search.html':'/search',
  '/novosti.html':'https://pravoslavie.ru/'})
 links['/news/07/gatchina-droit.html']=links['/news/2006/07/gatchina-droit.html']
 for old,new in [('putilov-premiere.html','putilov-premier.html'),('putilov-view.html','putilov-vie.html')]:links['/news/2005/5/'+old]=links['/news/2005/5/'+new]
 for old,new in library['aliases'].items():
  if '/'+new in links:links['/'+old]=links['/'+new]
 # Known directory indexes also accept their directory spelling.
 for path,target in list(links.items()):
  if path.endswith('/index.html'):links[path[:-10]]=target
 # Thoughts are a section, not the old document wrapper.
 for path in ('/thought','/thought/','/thought/index.html','/mysli.html'):links[path]='/thoughts'
 return {'paths':dict(sorted(links.items())),
         'sections':[s['id'] for s in library['sections']],
         'subsections':{str(s['id']):s['section_id'] for s in library['subsections']}}

if __name__=='__main__':
 data=build();Path('internal/web/legacy/links.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Generated',len(data['paths']),'legacy targets')
