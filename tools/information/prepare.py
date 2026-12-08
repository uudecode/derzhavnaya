"""Prepare the five public archive pages. No network or database writes."""
import hashlib,json,re
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import urljoin
from bs4 import BeautifulSoup,Comment

ROUTES={
 'pelerinage.html':('/pilgrims','pilgrims',0),
 'lawyer/index.html':('/lawyer','lawyer',1),
 'lawyer/common/index.html':('/lawyer/common','lawyer',2),
 'lawyer/common/federal_law_125.html':('/lawyer/common/federal-law-125','lawyer',3),
 'lawyer/common/legal_positions.html':('/lawyer/common/legal-positions','lawyer',3),
}
TITLES={
 '/pilgrims':'Информация для паломников',
 '/lawyer':'Страница юриста',
 '/lawyer/common':'Общие вопросы организации деятельности религиозных организаций',
 '/lawyer/common/federal-law-125':'Вопросы, связанные с ФЗ «О свободе совести и религиозных объединениях» 26 сентября 1997г. № 125-ФЗ',
 '/lawyer/common/legal-positions':'Правовые позиции Конституционного Суда Российской Федерации по вопросам защиты прав и свобод человека и гражданина',
}
class SourceText(HTMLParser):
 """Independent streaming audit: never discard head; SSI leaves it unclosed."""
 def __init__(self):
  super().__init__(convert_charrefs=True);self.skip=0;self.parts=[]
 def handle_starttag(self,tag,attrs):
  if tag in ('title','script','style'):self.skip+=1
 def handle_endtag(self,tag):
  if tag in ('title','script','style'):self.skip-=1
 def handle_data(self,text):
  if not self.skip:self.parts.append(text)
def tokens(text):return re.findall(r'\w+',text,flags=re.UNICODE)
def prepare(source):
 assert {f['path'] for f in source['files']}==set(ROUTES)
 pages=[]
 for f in source['files']:
  assert hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest()==f['sha256']
  path,section,headers=ROUTES[f['path']]
  soup=BeautifulSoup(f['text'],'html5lib')
  body=soup.body
  removed=[]
  for comment in body.find_all(string=lambda x:isinstance(x,Comment)):comment.extract()
  if section=='lawyer':
   for heading in list(body.find_all(re.compile('^h[1-6]$')))[:headers]:
    removed.append(heading.get_text(' ',strip=True));heading.decompose()
   for tag in body.find_all(True):
    if tag.name=='a':
     old=urljoin('/'+f['path'],tag['href'])
     source_path=old.lstrip('/')
     if source_path.endswith('/'):source_path+='index.html'
     assert source_path in ROUTES,source_path
     tag.attrs={'href':ROUTES[source_path][0]}
    else:tag.attrs={}
   audit=SourceText();audit.feed(f['text'])
   assert tokens(' '.join(audit.parts))==tokens(' '.join(removed)+' '+body.get_text(' ')),f['path']
   # The root page used a spacer table to indent its constitutional quotation.
   if path=='/lawyer':
    table=body.find('table');quote=soup.new_tag('blockquote')
    for cell in table.find_all('td'):
     for child in list(cell.contents):quote.append(child.extract())
    table.replace_with(quote)
   for heading in body.find_all('h3'):heading.name='h2'
   assert tokens(' '.join(audit.parts))==tokens(' '.join(removed)+' '+body.get_text(' ')),f['path']
   content=body.decode_contents().strip()
  else:
   content='<p>Если Вы хотите посмотреть места наших паломничеств, то Вам <a href="/gallery/our-pilgrimages">сюда</a>.</p><p>Если Вы хотите предложить нам какой-либо паломнический маршрут, <a href="https://derzhavnaya.spb.ru/contact.html">свяжитесь с нами</a>.</p><h2>Расчёт расстояния между городами</h2><p>Чтобы узнать расстояние и населённые пункты по пути, откройте сервис ATI.SU и укажите начальный, конечный и промежуточные пункты маршрута. Удачного паломничества!</p><p><a href="https://trace.ati.su/">Рассчитать расстояние на ATI.SU ↗</a></p>'
  pages.append(dict(path=path,section=section,source_path=f['path'],source_sha256=f['sha256'],title=TITLES[path],body=content))
 return {'pages':pages,'audit':{'legal_pages_full_text_preserved':4,'source_files':5,'pilgrims_adaptation':'Legacy HTTP ATI form replaced by HTTPS link to trace.ati.su, instructions adapted. Gallery link migrated; contact page stays on old site. No live binary assets in the five pages; image occurs only in a commented-out draft.'}}
if __name__=='__main__':
 source=json.loads(Path('data/information/source.json').read_text(encoding='utf-8'))
 data=prepare(source)
 Path('data/information/catalogue.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
 print(json.dumps(data['audit']))
