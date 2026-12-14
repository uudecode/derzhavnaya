"""Read-only snapshot of the public legacy music catalogue; run on app-00."""
import hashlib,json,re,subprocess,zipfile
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urljoin,urlsplit,unquote

ROOT=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data').resolve()

def decode(raw):
    try:return raw.decode('utf-8-sig')
    except UnicodeDecodeError:return raw.decode('cp1251')

class Links(HTMLParser):
    def __init__(self,text):
        super().__init__();self.links=[];self.feed(text)
    def handle_starttag(self,tag,attrs):
        self.links.extend(v for k,v in attrs if k in ('href','src') and v)

def local(value,page='stan.html'):
    u=urlsplit(urljoin('https://derzhavnaya.spb.ru/'+page,value))
    if u.hostname not in ('derzhavnaya.spb.ru','www.derzhavnaya.spb.ru'):return None
    path=(ROOT/unquote(u.path).lstrip('/')).resolve()
    return path.relative_to(ROOT).as_posix() if path.is_relative_to(ROOT) else None

def main():
    container=json.loads(subprocess.check_output(['docker','inspect','derzhavnaya-mysql']))[0]
    env=dict(x.split('=',1) for x in container['Config']['Env'] if '=' in x)
    mysql=['docker','exec','-e','MYSQL_PWD='+env['MYSQL_ROOT_PASSWORD'],'derzhavnaya-mysql','mysql','--default-character-set=utf8mb4','-uroot','-N','-B','derzhavnaya']
    catalogue={}
    for key,table,fields in [('sections','hram_mus_section',['id','name','weight']),('subsections','hram_mus_subsection',['id','id_section','name','weight','header','footer']),('items','hram_mus',['id','id_subsection','name','filename','flag_new','weight'])]:
        expr=[f'HEX(CONVERT({f} USING utf8mb4))' if f in ('name','filename') else f'HEX({f})' if f in ('header','footer') else f for f in fields]
        result=subprocess.run(mysql+['-e','SELECT '+','.join(expr)+' FROM '+table+' ORDER BY id'],capture_output=True)
        if result.returncode:raise RuntimeError('Cannot read '+table)
        rows=[]
        for line in result.stdout.decode().splitlines():
            row={}
            for field,value in zip(fields,line.split('\t')):
                row[field]=None if value=='NULL' else decode(bytes.fromhex(value)) if field in ('header','footer','name','filename') else int(value)
            rows.append(row)
        catalogue[key]=rows
    queue=['stan.html','stan2.html']
    for section in catalogue['sections']:queue.extend(local(v) for v in Links(section['name']).links)
    for sub in catalogue['subsections']:
        for field in ('header','footer'):queue.extend(local(v) for v in Links(sub[field] or '').links)
    queue.extend(local(i['filename']) for i in catalogue['items'] if i['filename'])
    pages={};assets={};missing=[];seen=set()
    while queue:
        name=queue.pop()
        if not name or name in seen:continue
        seen.add(name)
        # Dynamic library links are mapped to the already migrated catalogue.
        if name in ('libary.html','libary2.html'):continue
        path=ROOT/name
        if not path.is_file():
            if path.suffix.lower() in ('.htm','.html'):
                alternate=path.with_suffix('.html' if path.suffix.lower()=='.htm' else '.htm')
                if alternate.is_file():
                    missing.append(name);queue.append(alternate.relative_to(ROOT).as_posix());continue
            missing.append(name);continue
        raw=path.read_bytes();meta={'size':len(raw),'sha256':hashlib.sha256(raw).hexdigest()}
        if path.suffix.lower() in ('.html','.htm'):
            text=decode(raw);pages[name]=dict(meta,html=text)
            # Library articles have already been migrated, including their media.
            # Do not crawl their unrelated news/gallery links again.
            if not name.startswith('lib/'):
                for v in Links(text).links:
                    target=local(v,name)
                    if target and not target.startswith(('shablon/','cgi-bin/')):queue.append(target)
        else:
            if path.suffix.lower() not in ('.zip','.tif','.tiff','.jpg','.jpeg','.gif','.png','.mid','.pdf'):raise ValueError('Unexpected asset '+name)
            if path.suffix.lower()=='.zip':
                with zipfile.ZipFile(path) as z:
                    meta['members']=[{'name':i.filename,'size':i.file_size} for i in z.infolist() if not i.is_dir()]
            assets[name]=meta
    print(json.dumps({'catalogue':catalogue,'pages':pages,'assets':assets,'missing':sorted(missing)},ensure_ascii=False))

if __name__=='__main__':main()
