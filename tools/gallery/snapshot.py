"""Read-only snapshot of gallery HTML and image metadata; run on app-00.

python snapshot.py /mnt/BIG/apps/derzhavnaya.spb.ru/data > snapshot.json
Requires Pillow. Only follows local gallery/news links from foto.html.
"""
import hashlib
import json
import sys
from collections import defaultdict, deque
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlsplit
from PIL import Image


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links=[]
    def handle_starttag(self,tag,attrs):
        a=dict(attrs)
        if tag=='a' and a.get('href'): self.links.append(a['href'])
        if tag=='img' and a.get('src'): self.links.append(a['src'])


def snapshot(root):
    byname=defaultdict(list)
    for p in root.rglob('*.html'): byname[p.name.lower()].append(p.relative_to(root))
    pages,assets,aliases,missing={},{},{},set()
    queue=deque([Path('foto.html')])
    while queue:
        rel=queue.popleft();name=rel.as_posix()
        if name in pages: continue
        p=root/rel
        if not p.is_file(): missing.add(name);continue
        raw=p.read_bytes()
        try: html=raw.decode('utf-8')
        except UnicodeDecodeError: html=raw.decode('cp1251',errors='replace')
        pages[name]=html;parser=Links();parser.feed(html)
        for link in parser.links:
            try: u=urlsplit(link)
            except ValueError: continue
            if u.scheme not in ('','http','https') or u.netloc not in ('','derzhavnaya.spb.ru','www.derzhavnaya.spb.ru'):continue
            path=unquote(u.path)
            if not path:continue
            target=(root/path.lstrip('/') if path.startswith('/') else root/rel.parent/path).resolve()
            if not target.is_relative_to(root):continue
            relative=target.relative_to(root)
            if relative.suffix.lower() in ('.html','.htm') and (relative.name.startswith('foto') or relative.parts[0]=='news'):
                if not target.is_file():
                    corrected=relative.name.removesuffix('.html') if relative.name.endswith('.html.html') else relative.name
                    matches=byname[corrected.lower()]
                    if len(matches)==1 and (matches[0].name.startswith('foto') or matches[0].parts[0]=='news'):
                        aliases[relative.as_posix()]=matches[0].as_posix();relative=matches[0]
                    else: missing.add(relative.as_posix());continue
                if relative.as_posix() not in pages:queue.append(relative)
            if relative.suffix.lower() in ('.jpg','.jpeg','.gif','.png','.webp') and relative.as_posix() not in assets:
                if not target.is_file():missing.add(relative.as_posix());continue
                data=target.read_bytes()
                try:
                    with Image.open(target) as im:width,height=im.size
                except Exception:width=height=0
                assets[relative.as_posix()]={'size':len(data),'sha256':hashlib.sha256(data).hexdigest(),'width':width,'height':height}
    return {'pages':pages,'assets':assets,'aliases':aliases,'missing':sorted(missing)}


if __name__=='__main__':
    print(json.dumps(snapshot(Path(sys.argv[1]).resolve()),ensure_ascii=True))
