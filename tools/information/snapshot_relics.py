"""Read the public relics pages and their images, without changing the source."""
import base64,json,subprocess
from pathlib import Path
ROOT=Path('data/information/relics')
REMOTE="""from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urljoin,urlsplit
import base64,hashlib,json
root=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data')
files=[];paths=set()
class Images(HTMLParser):
 def handle_starttag(self,tag,attrs):
  a=dict(attrs);v=a.get('src' if tag=='img' else 'href','');u=urlsplit(urljoin('/svytany.html',v))
  if tag in ('img','a') and not u.netloc and Path(u.path).suffix.lower() in ('.jpg','.jpeg','.gif','.png'):paths.add(u.path.lstrip('/'))
for p in sorted(root.glob('svytany*.html')):
 raw=p.read_bytes();text=raw.decode('cp1251')
 files.append(dict(path=p.name,encoding='windows-1251',sha256=hashlib.sha256(raw).hexdigest(),text=text))
 Images().feed(text)
assets=[]
for path in sorted(paths):
 raw=(root/path).read_bytes();sha=hashlib.sha256(raw).hexdigest()
 assets.append(dict(source_path=path,sha256=sha,size=len(raw),object_key='library/'+sha+Path(path).suffix.lower(),data=base64.b64encode(raw).decode()))
print(json.dumps(dict(files=files,assets=assets),ensure_ascii=False))
"""
if __name__=='__main__':
 bootstrap='import base64;exec(base64.b64decode("'+base64.b64encode(REMOTE.encode()).decode()+'"))'
 result=subprocess.run(['ssh','-o','BatchMode=yes','root@app-00',"python3 -c '"+bootstrap+"'"],capture_output=True,text=True,encoding='utf8',check=True)
 data=json.loads(result.stdout);cache=Path('.temp/relics/assets');cache.mkdir(parents=True,exist_ok=True)
 for a in data['assets']:(cache/a['sha256']).write_bytes(base64.b64decode(a.pop('data')))
 ROOT.mkdir(parents=True,exist_ok=True)
 (ROOT/'source.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Read',len(data['files']),'pages and',len(data['assets']),'images')
