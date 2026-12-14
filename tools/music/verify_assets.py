"""Read every public music object back and verify content SHA-256 and length."""
import hashlib,json
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.request import urlopen

def verify(path='data/music/assets.json'):
    data=json.loads(Path(path).read_text(encoding='utf8'))['assets'];objects={}
    for asset in data.values():
        for obj in [asset]+asset['pages']+asset['midi']:
            objects[obj['url']]=obj
    def one(pair):
        url,obj=pair;expected=url.rsplit('/',1)[1].split('.')[0]
        with urlopen(url,timeout=45) as r:
            raw=r.read();assert r.status==200 and len(raw)==obj['size'],url
            assert hashlib.sha256(raw).hexdigest()==expected,url
        return len(raw)
    with ThreadPoolExecutor(max_workers=6) as pool:total=sum(pool.map(one,objects.items()))
    return {'public_objects_verified':len(objects),'bytes':total,'sha256':'all matched'}

if __name__=='__main__':print(json.dumps(verify()))
