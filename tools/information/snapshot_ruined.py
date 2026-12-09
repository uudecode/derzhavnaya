"""Read the ruined churches page and its photographs from the old host."""
import base64, json, subprocess
from pathlib import Path

ROOT = Path('data/information/ruined')
REMOTE = """from pathlib import Path
import base64,hashlib,json
root=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data')
files=[];assets=[]
for path in ['rh.html']:
 raw=(root/path).read_bytes()
 files.append(dict(path=path,encoding='windows-1251',sha256=hashlib.sha256(raw).hexdigest(),text=raw.decode('cp1251')))
from html.parser import HTMLParser
class Assets(HTMLParser):
 def __init__(self):super().__init__();self.paths=set()
 def handle_starttag(self,tag,attrs):
  attrs=dict(attrs);url=attrs.get('src' if tag=='img' else 'href','')
  if tag in ('img','a') and url.startswith('/img/') and 'magnify' not in url:self.paths.add(url.lstrip('/'))
parser=Assets();parser.feed(files[0]['text'])
for path in sorted(parser.paths):
 raw=(root/path).read_bytes();sha=hashlib.sha256(raw).hexdigest()
 assets.append(dict(source_path=path,sha256=sha,size=len(raw),object_key='library/'+sha+Path(path).suffix.lower(),data=base64.b64encode(raw).decode()))
print(json.dumps(dict(files=files,assets=assets),ensure_ascii=False))
"""
if __name__ == '__main__':
 bootstrap='import base64;exec(base64.b64decode("'+base64.b64encode(REMOTE.encode()).decode()+'"))'
 result=subprocess.run(['ssh','-o','BatchMode=yes','root@app-00',"python3 -c '"+bootstrap+"'"],capture_output=True,text=True,encoding='utf8',check=True)
 data=json.loads(result.stdout)
 cache=Path('.temp/information/ruined');cache.mkdir(parents=True,exist_ok=True)
 for asset in data['assets']:
  (cache/asset['sha256']).write_bytes(base64.b64decode(asset.pop('data')))
 ROOT.mkdir(parents=True,exist_ok=True)
 (ROOT/'source.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Read',len(data['files']),'page and',len(data['assets']),'images; no remote changes')
