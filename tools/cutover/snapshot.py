"""Read public legacy pages absent from the existing registry, without credentials."""
import base64,hashlib,json,re,sys
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urljoin,urlsplit,unquote

ROOT=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data').resolve()
EXCLUDE={'kalendar.html','novosti.html','urist.html','stan.html','stan2.html','timetable.html','timetable-.html','missing.html','search.html','talk.html','talk/index.html','relics/index.html','img/index.html','note/znam/derzhavnaya-kondak.html','fr/yandex_search.html','eng/yandex_search.html','fr/timetable.html'}
VERIFY={'googlef4bfe30ecf1e214c.html','yandex_1278feb2e6175845.html','yandex_4c5f778db28206a2.txt'}
MEDIA={'.jpg','.jpeg','.png','.gif','.webp','.pdf','.doc','.zip','.mp3','.mp4','.wma','.mid','.midi','.rtf'}
class Links(HTMLParser):
 def __init__(self,text):super().__init__();self.urls=[];self.feed(text)
 def handle_starttag(self,tag,attrs):
  for k,v in attrs:
   if k in ('src','href','data') and v:self.urls.append(v)
def main():
 request=json.load(sys.stdin)
 known=set(request['known'])-{'/'+p.lstrip('/') for p in request.get('include',[])};pages=[];assets={};missing=set()
 for path in sorted(ROOT.rglob('*')):
  name=path.relative_to(ROOT).as_posix()
  if path.suffix.lower() not in ('.html','.htm') or name in EXCLUDE|VERIFY or '/'+name in known:continue
  if any(x in name.split('/') for x in ('litchno','.idea','cgi-bin','shablon')):continue
  raw=path.read_bytes()
  try:text=raw.decode('utf-8-sig');encoding='utf-8-sig'
  except UnicodeDecodeError:text=raw.decode('cp1251');encoding='cp1251'
  if not text.strip():continue
  pages.append(dict(source_path=name,sha256=hashlib.sha256(raw).hexdigest(),raw=base64.b64encode(raw).decode(),text=text,encoding=encoding))
  for url in Links(text).urls:
   u=urlsplit(urljoin('https://derzhavnaya.spb.ru/'+name,url))
   if u.hostname not in ('derzhavnaya.spb.ru','www.derzhavnaya.spb.ru'):continue
   p=(ROOT/unquote(u.path).lstrip('/')).resolve()
   if not p.is_relative_to(ROOT) or p.suffix.lower() not in MEDIA:continue
   if not p.is_file():missing.add(str(p.relative_to(ROOT)));continue
   b=p.read_bytes();h=hashlib.sha256(b).hexdigest();n=p.relative_to(ROOT).as_posix()
   assets[n]=dict(source_path=n,sha256=h,size=len(b),object_key='library/'+h+p.suffix.lower())
 # Preserve all standalone recordings, including those no longer linked by HTML.
 for p in list((ROOT/'video').glob('*.mp4'))+list((ROOT/'audio').glob('*.mp3')):
  b=p.read_bytes();h=hashlib.sha256(b).hexdigest();n=p.relative_to(ROOT).as_posix()
  assets[n]=dict(source_path=n,sha256=h,size=len(b),object_key='library/'+h+p.suffix.lower())
 print(json.dumps(dict(pages=pages,assets=list(assets.values()),missing=sorted(missing),verification={n:base64.b64encode((ROOT/n).read_bytes()).decode() for n in VERIFY}),ensure_ascii=False))
if __name__=='__main__':main()
