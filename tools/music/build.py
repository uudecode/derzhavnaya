"""Build the catalogue and migration; independently audit all imported prose."""
import collections,hashlib,json,re,sys
from pathlib import Path
from urllib.parse import urlsplit,unquote
from bs4 import BeautifulSoup,Comment
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'information'))
from prepare import SourceText,tokens

ROOT=Path('data/music')
def read(path):return json.loads(Path(path).read_text(encoding='utf-8-sig'))
def labels(values):
    assert len(values)==3 and all(isinstance(v,str) and v.strip() for v in values)
    return dict(zip(('ru','en','fr'),values))

def clean(text,assets):
    source=SourceText();source.feed(text)
    soup=BeautifulSoup(text,'html5lib');body=soup.body
    for c in body.find_all(string=lambda n:isinstance(n,Comment)):c.extract()
    for tag in list(body.find_all(True)):
        if tag.name in ('script','style'):raise ValueError('Unexpected executable markup')
        if tag.name=='img':
            name=unquote(urlsplit(tag['src']).path).lstrip('/')
            tag.attrs={'src':assets[name]['url'],'alt':tag.get('alt',''),'loading':'lazy'}
        elif tag.name=='a':
            name=unquote(urlsplit(tag['href']).path).lstrip('/')
            tag.attrs={'href':assets[name]['url']}
        elif tag.name in ('table','tbody','tr','td','font','center') or tag.name.startswith('face='):
            tag.unwrap()
        else:
            assert tag.name in ('p','div','br','b','i','strong','em','ol','ul','li','hr'),tag.name
            tag.attrs={}
    assert collections.Counter(tokens(' '.join(source.parts)))==collections.Counter(tokens(body.get_text(' '))), 'Source prose lost during HTML cleanup'
    for img in list(body.find_all('img')):
        if img.parent.name=='a':
            img.replace_with('MIDI')
        else:
            figure=soup.new_tag('figure');a=soup.new_tag('a',href=img['src']);a['data-gallery-photo']=''
            img.wrap(a);a.wrap(figure)
    for node in list(body.find_all(string=True)):node.replace_with(re.sub(r'\s+',' ',str(node)))
    return body.decode_contents().strip()

def build():
    source=read(ROOT/'source.json');assets=read(ROOT/'assets.json');titles=read(ROOT/'titles.json');cat=source['catalogue']
    assert assets['source_sha256']==hashlib.sha256(json.dumps(source,sort_keys=True).encode()).hexdigest()
    assets=assets['assets'];library=read('data/library/catalogue.json')
    documents={d['source_path']:'/lib/read/'+d['code'] for d in library['documents']}
    documents['lib/musique/gvozdetski-musique.htm']=documents['lib/musique/gvozdetski-musique.html']
    sections=[];subsections=[];items=[]
    for kind in titles:assert set(titles[kind])=={str(r['id']) for r in cat[kind]}
    for s in cat['sections']:
        sections.append({'id':s['id'],'position':s['weight'],'title':labels(titles['sections'][str(s['id'])]),'library_url':{13:'/lib/section/8?sub=12',16:'/lib/section/8?sub=33'}.get(s['id'],'')})
    for s in cat['subsections']:
        subsections.append({'id':s['id'],'section_id':s['id_section'],'position':s['weight'],'title':labels(titles['subsections'][str(s['id'])]),'body':clean((s['header'] or '')+(s['footer'] or ''),assets)})
    for item in cat['items']:
        name=unquote(urlsplit(item['filename']).path).lstrip('/')
        entry={'id':item['id'],'subsection_id':item['id_subsection'],'position':item['weight'],'title':labels(titles['items'][str(item['id'])]),'kind':'score','file_url':'','format':'','size':0,'pages':[],'midi':[],'description':{},'source_path':item['filename'],'source_sha256':''}
        if item['id']==79:
            name='note/znam/derzhavnaya-kondak.jpg'
            entry['description']=labels(['Нотирование погласицы сделано певчей нашего храма Еленой Прокопьевой.','The poglasitsa melody was notated by Elena Prokopyeva, a singer in our parish choir.','La mélodie poglasitsa a été notée par Elena Prokopieva, chantre de notre paroisse.'])
        if item['filename'].startswith(('http://','https://')):
            entry['kind']='external';entry['file_url']=item['filename']
        elif name in documents:
            entry['kind']='article';entry['file_url']=documents[name]
            page=source['pages'].get(name) or source['pages'].get(name.replace('.htm','.html'))
            assert page is not None,name
            entry['source_sha256']=page['sha256']
        else:
            a=assets[name];entry.update(file_url=a['url'],format=a['format'],size=a['size'],pages=a['pages'],midi=a['midi'],source_sha256=a['sha256'])
            assert entry['pages'],name
        if item['id']==79:entry['source_sha256']=source['pages']['note/znam/derzhavnaya-kondak.html']['sha256']
        items.append(entry)
    result={'sections':sections,'subsections':subsections,'items':items}
    for rows in result.values():rows.sort(key=lambda r:(-r['position'],r['id']))
    assert len(items)==46 and len(sections)==6 and len(subsections)==7
    return result

def literal(value):
    if isinstance(value,(dict,list)):value=json.dumps(value,ensure_ascii=False)
    return "E'"+str(value).replace('\\','\\\\').replace("'","''").replace('\n','\\n').replace('\r','\\r')+"'"
def insert(table,row):return f"INSERT INTO {table}({','.join(row)}) VALUES({','.join(literal(v) for v in row.values())});"

if __name__=='__main__':
    result=build();(ROOT/'catalogue.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
    sql=['-- Generated by tools/music/build.py.','-- +goose Up',Path('tools/music/schema.sql').read_text(encoding='utf8')]
    for kind,table in [('sections','section'),('subsections','subsection'),('items','item')]:sql.extend(insert('web.music_'+table,r) for r in result[kind])
    for key,values in read(ROOT/'ui.json').items():
        for lang,value in labels(values).items():sql.append(insert('web.translation',{'key':key,'lang':lang,'value':value}))
    sql+=['-- +goose Down','DROP TABLE web.music_item,web.music_subsection,web.music_section;',"DELETE FROM web.translation WHERE key LIKE 'music.%';"]
    Path('schema/migrations/00029_music_catalogue.sql').write_text('\n\n'.join(sql)+'\n',encoding='utf8')
    print('Built 6 collections, 7 subsections, 46 items; source prose audited independently.')
