"""Read-only library snapshot. Run on app-00; exports no credentials or emails."""
import base64
import hashlib
import json
import re
import subprocess
from collections import deque
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlsplit

ROOT = Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data').resolve()
HOSTS = ('derzhavnaya.spb.ru', 'www.derzhavnaya.spb.ru')
MEDIA = {'.jpg', '.jpeg', '.png', '.gif', '.webp', '.pdf', '.zip', '.doc', '.docx', '.rtf', '.mp3', '.wma', '.wav', '.ogg', '.mid', '.midi'}


def decode(raw):
    try:
        return raw.decode('utf-8-sig')
    except UnicodeDecodeError:
        charset = re.search(br'charset\s*=\s*["\x27]?(koi8-[ru])', raw[:5000], re.I)
        if charset:
            return raw.decode(charset[1].decode('ascii'))
        return raw.decode('cp1251')


def local(page, value):
    try:
        u = urlsplit(urljoin('https://derzhavnaya.spb.ru/' + page, value.strip()))
    except ValueError:
        return None
    if u.scheme not in ('http', 'https') or u.hostname not in HOSTS or u.username:
        return None
    p = (ROOT / unquote(u.path).lstrip('/')).resolve()
    return p.relative_to(ROOT).as_posix() if p.is_relative_to(ROOT) else None


class Links(HTMLParser):
    def __init__(self, text):
        super().__init__()
        self.links = []
        self.feed(text)

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        for attr in ('href', 'src'):
            if a.get(attr):
                self.links.append(a[attr])


def main():
    primary = json.loads(subprocess.check_output(['kubectl', '-n', 'infrastructure', 'get', 'cluster', 'athathoth-pg', '-o', 'json'], text=True))['status']['currentPrimary']
    def query(sql):
        return json.loads(subprocess.check_output(['kubectl', '-n', 'infrastructure', 'exec', primary, '--', 'psql', '-X', '-A', '-t', '-U', 'postgres', '-d', 'derzhavnaya', '-c', sql], text=True))
    catalogue = {
        'sections': query('SELECT json_agg(t ORDER BY id) FROM public.hram_lib_section t'),
        'subsections': query("SELECT json_agg(t ORDER BY id) FROM (SELECT id,id_section,name,weight,encode(header,'hex') AS header_hex,encode(footer,'hex') AS footer_hex FROM public.hram_lib_subsection) t"),
        'items': query('SELECT json_agg(t ORDER BY id) FROM public.hram_lib t'),
    }
    # Compare every catalogue field against the still-running legacy MySQL.
    container = json.loads(subprocess.check_output(['docker', 'inspect', 'derzhavnaya-mysql'], text=True))[0]
    env = dict(x.split('=', 1) for x in container['Config']['Env'] if '=' in x)
    mysql = ['docker', 'exec', '-e', 'MYSQL_PWD=' + env['MYSQL_ROOT_PASSWORD'], 'derzhavnaya-mysql', 'mysql', '--default-character-set=utf8mb4', '-uroot', '-N', '-B', 'derzhavnaya']
    specs = [('sections', 'hram_lib_section', ['id', 'name', 'weight']), ('subsections', 'hram_lib_subsection', ['id', 'id_section', 'name', 'weight', 'header_hex', 'footer_hex']), ('items', 'hram_lib', ['id', 'id_subsection', 'name', 'filename', 'flag_new', 'weight'])]
    for key, table, fields in specs:
        expressions = [f'HEX({f[:-4]})' if f.endswith('_hex') else f'HEX(CONVERT({f} USING utf8mb4))' if f in ('name', 'filename') else f for f in fields]
        raw = subprocess.check_output(mysql + ['-e', 'SELECT ' + ','.join(expressions) + ' FROM ' + table + ' ORDER BY id'], text=True)
        rows = []
        for line in raw.splitlines():
            row = {}
            for field, value in zip(fields, line.split('\t')):
                row[field] = None if value == 'NULL' else value.lower() if field.endswith('_hex') else bytes.fromhex(value).decode('utf-8') if field in ('name', 'filename') else int(value)
            rows.append(row)
        if rows != catalogue[key]:
            raise ValueError('MySQL/PostgreSQL catalogue mismatch: ' + table)
    pages, assets, aliases, missing, talks = {}, {}, {}, set(), set()
    # The catalogue's mysli.html was replaced by this working public page.
    aliases['mysli.html'] = 'thought/index.html'
    for suffix in ('.jpg', '_small.jpg'):
        aliases['img/putilo/2005-05-06_42' + suffix] = 'img/putilov/2005-05-06_42' + suffix
    queue = deque(p.relative_to(ROOT).as_posix() for p in (ROOT / 'lib').rglob('*') if p.suffix.lower() in ('.html', '.htm'))
    queue.append('thought/index.html')
    # This cover is inserted by document.writeln, not a literal HTML img tag.
    queue.append('lib/sv-ot/feozan-krest/design/Tit.jpg')
    for section in catalogue['sections']:
        queue.extend(filter(None, (local('libary.html', x) for x in Links(section['name']).links)))
    for item in catalogue['items']:
        if item['filename']:
            name = local('', item['filename'])
            answer = re.search(r'(?:\?|&)answer=(\d+)', item['filename'])
            if name == 'talk.html' and answer:
                talks.add(int(answer[1]))
            if name:
                queue.append(name)
    for subsection in catalogue['subsections']:
        for part in ('header', 'footer'):
            subsection[part] = decode(bytes.fromhex(subsection[part + '_hex'])) if subsection[part + '_hex'] else ''
            queue.extend(filter(None, (local('libary2.html', x) for x in Links(subsection[part]).links)))
    seen = set()
    while queue:
        name = queue.popleft()
        name = aliases.get(name, name)
        if name in seen:
            continue
        seen.add(name)
        match = re.fullmatch(r'talk/answer/(\d+)\.html', name)
        if match:
            talks.add(int(match[1]))
            continue
        path = ROOT / name
        if path.suffix.lower() not in MEDIA | {'.html', '.htm'}:
            continue
        if not path.is_file():
            alternatives = [path.with_suffix(ext) for ext in ('.html', '.htm') if path.with_suffix(ext).is_file()] if path.suffix.lower() in ('.html', '.htm') else []
            if len(alternatives) == 1:
                repaired = alternatives[0].relative_to(ROOT).as_posix()
                aliases[name] = repaired
                queue.append(repaired)
            else:
                missing.add(name)
            continue
        raw = path.read_bytes()
        meta = {'size': len(raw), 'sha256': hashlib.sha256(raw).hexdigest()}
        if path.suffix.lower() in MEDIA:
            assets[name] = meta
            continue
        text = decode(raw)
        pages[name] = dict(meta, html=text)
        for link in Links(text).links:
            target = local(name, link)
            answer = re.search(r'(?:\?|&)answer=(\d+)', link)
            if target == 'talk.html' and answer:
                talks.add(int(answer[1]))
            if target and (Path(target).suffix.lower() in MEDIA or target.startswith(('lib/', 'talk/answer/'))):
                queue.append(target)
    talk_rows = query("SELECT coalesce(json_agg(t),'[]'::json) FROM (SELECT id,data_q,question,answer FROM public.hram_talk WHERE flag=1 AND id IN (" + ','.join(map(str, sorted(talks or {0}))) + ')) t')
    print(json.dumps({'catalogue': catalogue, 'pages': pages, 'assets': assets, 'aliases': aliases, 'missing': sorted(missing), 'talks': talk_rows, 'mysql_matches_postgres': True}))


if __name__ == '__main__':
    main()
