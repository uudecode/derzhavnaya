import base64,json,subprocess
from pathlib import Path
code=r'''
import hashlib,json
from pathlib import Path
from urllib.request import urlopen
root=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data')
paths=['pelerinage.html','lawyer/index.html','lawyer/common/index.html','lawyer/common/legal_positions.html','lawyer/common/federal_law_125.html']
files=[]
for path in paths:
 raw=(root/path).read_bytes()
 try:text=raw.decode('utf-8');encoding='utf-8'
 except UnicodeDecodeError:text=raw.decode('cp1251');encoding='windows-1251'
 files.append(dict(path=path,sha256=hashlib.sha256(raw).hexdigest(),encoding=encoding,text=text))
print(json.dumps(dict(files=files),ensure_ascii=False))
'''
bootstrap='import base64;exec(base64.b64decode("'+base64.b64encode(code.encode()).decode()+'"))'
p=subprocess.run(['ssh','-o','BatchMode=yes','root@app-00',"python3 -c '"+bootstrap+"'"],capture_output=True,text=True,encoding='utf-8',timeout=90)
if p.returncode:raise RuntimeError(p.stderr)
out=Path('data/information/source.json');out.parent.mkdir(parents=True,exist_ok=True)
data=json.loads(p.stdout);out.write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
print([(f['path'],len(f['text'])) for f in data['files']])
