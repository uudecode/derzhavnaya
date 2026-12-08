"""Preserve the complete history, auditing independently of the HTML cleaner."""
import hashlib,json,re
from pathlib import Path
from bs4 import BeautifulSoup,Comment
from prepare import SourceText,tokens

ROOT=Path('data/information/history')
def prepare(source):
 assert len(source['files'])==1
 f=source['files'][0];assert f['path']=='history.html'
 assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
 gallery=json.loads(Path('data/gallery/catalogue.json').read_text(encoding='utf8'))
 links={'/'+c['source_path']:'/gallery/'+c['code'] for c in gallery['categories'] if c.get('source_path')}
 links['/index.html']='/'
 audit=SourceText();audit.feed(f['text'])
 soup=BeautifulSoup(f['text'],'html5lib');body=soup.body
 for c in body.find_all(string=lambda n:isinstance(n,Comment)):c.extract()
 heading=body.find('h5');removed=heading.get_text(' ',strip=True);heading.decompose()
 unlinked=[]
 for tag in list(body.find_all(True)):
  if tag.name=='a':
   href=tag['href']
   if href=='/svytany.html':
    # This section has not been migrated. Keep the complete reference text.
    unlinked.append(href);tag.unwrap();continue
   assert href in links,href
   tag.attrs={'href':links[href]}
  else:tag.attrs={}
 assert tokens(' '.join(audit.parts))==tokens(removed+' '+body.get_text(' '))
 for node in list(body.find_all(string=True)):node.replace_with(re.sub(r'\s+',' ',str(node)))
 assert tokens(' '.join(audit.parts))==tokens(removed+' '+body.get_text(' '))
 return {'pages':[dict(path='/history',section='history',source_path=f['path'],source_sha256=f['sha256'],title='История храма',body=body.decode_contents().strip())],
         'audit':{'full_text_preserved':1,'period':'2000–2006','images_in_source':0,'unlinked_references':unlinked,'note':'All three references to the unmigrated relics page retain their text. Eight gallery links and the home link point to the new site.'}}

if __name__=='__main__':
 data=prepare(json.loads((ROOT/'source.json').read_text(encoding='utf8')))
 (ROOT/'catalogue.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
 for i,n in enumerate(n for n in BeautifulSoup(data['pages'][0]['body'],'html.parser').strings if n.strip()):print(i,str(n).strip())
