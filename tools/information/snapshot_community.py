"""Read the two public source pages and their images from the old host."""
import base64, json, subprocess
from pathlib import Path

ROOT = Path('data/information/community')
REMOTE = """from pathlib import Path
import base64,hashlib,json
root=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data')
files=[];assets=[]
for path in ['contact.html','road.html']:
 raw=(root/path).read_bytes()
 files.append(dict(path=path,encoding='windows-1251',sha256=hashlib.sha256(raw).hexdigest(),text=raw.decode('cp1251')))
for path in ['img/valentina.jpg','img/gelios.jpg','img/img25.jpg']:
 raw=(root/path).read_bytes();sha=hashlib.sha256(raw).hexdigest()
 assets.append(dict(source_path=path,sha256=sha,size=len(raw),object_key='library/'+sha+'.jpg',data=base64.b64encode(raw).decode()))
print(json.dumps(dict(files=files,assets=assets),ensure_ascii=False))
"""
if __name__ == '__main__':
 bootstrap='import base64;exec(base64.b64decode("'+base64.b64encode(REMOTE.encode()).decode()+'"))'
 result=subprocess.run(['ssh','-o','BatchMode=yes','root@app-00',"python3 -c '"+bootstrap+"'"],capture_output=True,text=True,encoding='utf8',check=True)
 data=json.loads(result.stdout)
 cache=Path('.temp/information/community');cache.mkdir(parents=True,exist_ok=True)
 for asset in data['assets']:
  (cache/Path(asset['source_path']).name).write_bytes(base64.b64decode(asset.pop('data')))
 ROOT.mkdir(parents=True,exist_ok=True)
 (ROOT/'source.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Read 2 source pages and 3 images; no remote changes')
