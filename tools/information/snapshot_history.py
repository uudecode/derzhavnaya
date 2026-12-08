"""Read the original public history page; no changes on the old host."""
import base64,json,subprocess
from pathlib import Path

if __name__=='__main__':
 code="""import hashlib,json
from pathlib import Path
raw=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data/history.html').read_bytes()
print(json.dumps({'files':[dict(path='history.html',encoding='windows-1251',sha256=hashlib.sha256(raw).hexdigest(),text=raw.decode('cp1251'))]},ensure_ascii=False))
"""
 bootstrap='import base64;exec(base64.b64decode("'+base64.b64encode(code.encode()).decode()+'"))'
 result=subprocess.run(['ssh','-o','BatchMode=yes','root@app-00',"python3 -c '"+bootstrap+"'"],capture_output=True,text=True,encoding='utf8',check=True)
 root=Path('data/information/history');root.mkdir(parents=True,exist_ok=True)
 (root/'source.json').write_text(json.dumps(json.loads(result.stdout),ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 print('Read history.html')
