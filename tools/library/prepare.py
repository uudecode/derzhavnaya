"""Build a portable Russian library catalogue from a read-only snapshot.

Requires beautifulsoup4 and html5lib. Does not execute legacy HTML or fetch external content.
"""
import argparse
import hashlib
import json
import posixpath
import re
from pathlib import Path
from urllib.parse import quote, unquote, urljoin, urlsplit, urlunsplit

from bs4 import BeautifulSoup, Comment
import thoughts

HOSTS = {'derzhavnaya.spb.ru', 'www.derzhavnaya.spb.ru'}
MEDIA_BASE = 'https://media.derzhavnaya.spb.ru/'
ALLOWED = {'p', 'br', 'div', 'span', 'b', 'strong', 'i', 'em', 'u', 's', 'sup', 'sub', 'blockquote', 'pre', 'code', 'ul', 'ol', 'li', 'dl', 'dt', 'dd', 'hr', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'table', 'thead', 'tbody', 'tfoot', 'tr', 'td', 'th', 'caption', 'a', 'img'}
# Adobe Symbol letters, using the Greek alternatives where the glyph is shared.
# https://www.unicode.org/Public/MAPPINGS/VENDORS/ADOBE/symbol.txt
SYMBOL_LETTERS = str.maketrans('ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz',
                            'ΑΒΧΔΕΦΓΗΙϑΚΛΜΝΟΠΘΡΣΤΥςΩΞΨΖαβχδεφγηιϕκλμνοπθρστυϖωξψζ')


def restore_symbol_letters(soup):
    for node in list(soup.find_all(string=True)):
        if isinstance(node, Comment):
            continue
        for parent in node.parents:
            family = re.search(r'font-family\s*:\s*([^;]+)', parent.get('style', ''), re.I)
            family = family[1] if family else parent.get('face', '')
            if family:
                if family.strip(' \"\'').lower() == 'symbol':
                    node.replace_with(str(node).translate(SYMBOL_LETTERS))
                break


def plain(value):
    return re.sub(r'\s+', ' ', BeautifulSoup(value or '', 'html.parser').get_text(' ', strip=True)).strip()


def code_for(path):
    return 'text-' + hashlib.sha256(path.encode()).hexdigest()[:16]


def local_path(page, value):
    try:
        u = urlsplit(urljoin('https://derzhavnaya.spb.ru/' + page, value.strip()))
    except ValueError:
        return None
    if u.scheme not in ('http', 'https') or u.hostname not in HOSTS or u.username:
        return None
    return posixpath.normpath(unquote(u.path)).lstrip('/')


def prepare(snapshot, gallery):
    pages = snapshot['pages']
    aliases = dict(snapshot['aliases'])
    # Same work and title; the old catalogue points into the wrong directory.
    aliases['lib/sluzhbi/trop_i_kondak_derzhavn.html'] = 'lib/tropari1.html'
    for bad in ('lib/eglise/lib/zhitiya/dimitri-pril.html', 'lib/sluzhbi/lib/zhitiya/dimitri-pril.html'):
        if 'lib/zhitiya/dimitri-pril.html' in pages:
            aliases[bad] = 'lib/zhitiya/dimitri-pril.html'
    talks = {t['id']: t for t in snapshot['talks']}
    mapped = {c['source_path']: '/gallery/' + c['code'] for c in gallery['categories']}
    mapped.update({'foto.html': '/gallery', 'news.html': '/news?section=church', 'cite_news.html': '/news?section=site', 'libary.html': '/lib', 'libary2.html': '/lib'})
    mapped['thought'] = '/lib/section/13'
    used, issues = {}, []
    for old, new in sorted(aliases.items()):
        issues.append({'kind': 'repaired_link', 'source': old, 'target': new})

    def asset(path):
        meta = snapshot['assets'][path]
        key = 'library/' + meta['sha256'] + Path(path).suffix.lower()
        used.setdefault(key, dict(meta, source_path=path, object_key=key))
        return MEDIA_BASE + key

    def link(page, value):
        value = value.strip()
        if not value or any(c in value for c in ('\\', '\x00', '\r', '\n')):
            return ''
        if value.startswith('#'):
            return value
        try:
            u = urlsplit(urljoin('https://derzhavnaya.spb.ru/' + page, value))
        except ValueError:
            return ''
        if u.scheme not in ('http', 'https', 'mailto') or u.username:
            return ''
        path = local_path(page, value)
        if path is None:
            return u.geturl()
        path = aliases.get(path, path)
        fragment = '#' + quote(unquote(u.fragment), safe='-._~:') if u.fragment else ''
        if path in pages:
            return '/lib/read/' + code_for(path) + fragment
        if path in snapshot['assets']:
            return asset(path) + fragment
        talk = re.fullmatch(r'talk/answer/(\d+)\.html', path)
        if path == 'talk.html':
            talk = re.search(r'(?:^|&)answer=(\d+)', u.query)
        if talk and int(talk[1]) in talks:
            return '/talks/' + talk[1] + fragment
        if path in mapped:
            if path in ('libary.html', 'libary2.html'):
                parent = re.search(r'(?:^|&)parent=(\d+)(?:&|$)', u.query)
                return '/lib/section/' + parent[1] if parent else '/lib'
            return mapped[path] + fragment
        return urlunsplit(('https', 'derzhavnaya.spb.ru', u.path, u.query, u.fragment))

    def body(page, source):
        soup = BeautifulSoup(source, 'html5lib')
        restore_symbol_letters(soup)
        # Word comment links have no comment bodies in these exported files.
        for a in soup.find_all('a', href=re.compile(r'^#_msocom_')):
            target = a['href'][1:]
            if not soup.find(id=target) and not soup.find(attrs={'name': target}):
                del a['href']
                issues.append({'kind': 'unavailable_word_comment', 'page': page, 'anchor': target})
        for tag in soup.find_all('s_up'):
            tag.name = 'sup'
        if page == 'lib/AntonySurozh-stupeny.html':
            heading = soup.find('h2')
            if heading and plain(str(heading)) == 'Митрополит Антоний Сурожский':
                heading['id'] = 'TOC_id2373630'
                issues.append({'kind': 'repaired_anchor', 'page': page, 'anchor': 'TOC_id2373630'})
        if page == 'lib/knigi/vlahos-raj-i-ad/H4-T.htm':
            for a in soup.find_all('a', href='#f23'):
                if soup.find('a', attrs={'name': 'fn23'}):
                    a['href'] = '#fn23'
            issues.append({'kind': 'repaired_anchor', 'page': page, 'anchor': 'fn23'})
        if page in ('lib/fl/arp_deform.html', 'lib/sv-ot/makar-opt-predoster.html') and soup.find('a', href='#top'):
            marker = soup.new_tag('span', id='top')
            soup.insert(0, marker)
            issues.append({'kind': 'repaired_anchor', 'page': page, 'anchor': 'top'})
        if page == 'lib/chmeman-evharistia.html':
            for a in soup.find_all('a', href=True):
                footnote = re.fullmatch(r'go shmem 3 14 (\d+)', unquote(a['href']))
                if footnote:
                    number = footnote[1]
                    back = soup.find('a', href='euchar.htm#' + number)
                    if back and soup.find('a', attrs={'name': number}):
                        a['href'] = '#note-' + number
                        back.parent['id'] = 'note-' + number
                        back['href'] = '#' + number
                elif unquote(a['href']).startswith('go russian '):
                    del a['href']  # Obsolete Bible-software command; retain citation text.
            issues.append({'kind': 'repaired_footnotes', 'page': page, 'count': 17})
        for tag in soup.find_all(['head', 'script', 'style', 'iframe', 'object', 'embed', 'form', 'input', 'button', 'noscript', 'svg']):
            tag.decompose()
        for comment in soup.find_all(string=lambda t: isinstance(t, Comment)):
            comment.extract()
        # Single-cell tables were used to position whole books on the old site.
        for table in list(soup.find_all('table')):
            if len(table.find_all('tr')) == 1 and len(table.find_all(['td', 'th'])) == 1:
                for wrapper in list(table.find_all(['thead', 'tbody', 'tfoot', 'tr', 'td', 'th'])):
                    wrapper.unwrap()
                table.unwrap()
        for tag in list(soup.find_all(True)):
            if tag.name is None:
                continue
            if tag.name not in ALLOWED:
                tag.unwrap()
                continue
            attrs = {}
            identifier = tag.get('id') or (tag.get('name') if tag.name == 'a' else '')
            if identifier and re.fullmatch(r'[\w.:-]+', identifier):
                attrs['id'] = identifier
            if tag.name == 'a':
                target = link(page, tag.get('href', ''))
                if target:
                    attrs['href'] = target
            if tag.name == 'img':
                path = local_path(page, tag.get('src', ''))
                path = aliases.get(path, path)
                if path not in snapshot['assets'] or not snapshot['assets'][path]['size']:
                    issues.append({'kind': 'unavailable_image', 'page': page, 'source': tag.get('src', '')})
                    alt = tag.get('alt', '').strip()
                    if alt:
                        tag.replace_with(soup.new_string('[' + alt + ']'))
                    else:
                        tag.decompose()
                    continue
                attrs.update(src=asset(path), alt=tag.get('alt', ''), loading='lazy')
            if tag.name in ('td', 'th'):
                for key in ('colspan', 'rowspan'):
                    if str(tag.get(key, '')).isdigit() and 0 < int(tag[key]) <= 100:
                        attrs[key] = tag[key]
            if tag.name in ('h1', 'h2', 'h3', 'h4', 'h5', 'h6') and len(tag.get_text(' ', strip=True)) > 400:
                tag.name = 'div'  # Unclosed legacy heading encloses the whole article.
                issues.append({'kind': 'unclosed_heading', 'page': page})
            tag.attrs = attrs
        return str(soup).strip()

    originals = snapshot['catalogue']
    incoming = {}
    for item in originals['items']:
        path = local_path('', item['filename'])
        path = aliases.get(path, path)
        title = plain(item['name'])
        if title:
            incoming.setdefault(path, title)
    documents = []
    thought_topics = thoughts.extract(pages['thought/index.html']['html']) if 'thought/index.html' in pages else []
    for path, raw in sorted(pages.items()):
        soup = BeautifulSoup(raw['html'], 'html.parser')
        title = incoming.get(path, '')
        if not title:
            headings = [plain(str(h)) for h in soup.find_all(['h1', 'h2'])]
            title = next((h for h in headings if 8 < len(h) < 300), '')
            if not title and soup.title:
                title = plain(str(soup.title)).split('::')[-1].strip()
            if not title or 'УКАЖИТЕ ЗДЕСЬ' in title:
                title = Path(path).stem
        if path in ('lib/knigi/vlahos-raj-i-ad/Main-Go.htm', 'lib/sv-ot/feozan-krest/Main-Go.htm'):
            title = 'Навигация по книге'
            content = body(path, '<h1>Навигация по книге</h1><ul><li><a href="Main1.htm">О книге</a></li><li><a href="Main-Con.htm">Оглавление</a></li><li><a href="Help.htm">Справка старого издания</a></li></ul>')
            issues.append({'kind': 'rebuilt_legacy_navigation', 'page': path})
        elif path == 'lib/sv-ot/feozan-krest/Main-Tit.htm':
            title = 'Несение Креста — обложка'
            content = body(path, '<h1>Несение Креста</h1><img src="design/Tit.jpg" alt="Несение Креста"><p><a href="Main1.htm">О книге</a></p>')
            issues.append({'kind': 'restored_script_cover', 'page': path})
        elif path == 'lib/knigi/vlahos-raj-i-ad/Main-Tit.htm':
            title = 'Рай и ад — обложка'
            content = body(path, '<h1>Рай и ад</h1><img src="design/cover.jpg" alt="Обложка книги Рай и ад"><p><a href="Main1.htm">О книге</a></p>')
        elif path == 'thought/index.html':
            title, content = 'Мудрые мысли', body(path, thoughts.article(thought_topics))
        else:
            content = body(path, raw['html'])
        documents.append({'code': code_for(path), 'source_path': path, 'source_sha256': raw['sha256'], 'title': title, 'body': content, 'search_text': plain(content)})
    by_code = {d['code']: d for d in documents}
    sections = [{'id': r['id'], 'title': plain(r['name']), 'sort_order': r['weight'], 'url': ''} for r in originals['sections']]
    for section in sections:
        source = next(r for r in originals['sections'] if r['id'] == section['id'])
        a = BeautifulSoup(source['name'], 'html.parser').find('a', href=True)
        if a:
            path = local_path('libary.html', a['href'])
            if aliases.get(path) == 'thought/index.html' and thought_topics:
                section['url'] = ''  # Show the topic catalogue within the library.
            elif path in snapshot['missing']:
                issues.append({'kind': 'missing_section_file', 'section': section['id'], 'source': path})
            else:
                section['url'] = link('libary.html', a['href'])
    subsections = [{'id': r['id'], 'section_id': r['id_section'], 'title': plain(r['name']) if plain(r['name']) not in ('.', '***') else ('Аудиоматериалы' if r['id'] == 34 else 'Разное'), 'sort_order': r['weight'], 'header': body('libary2.html', r['header']), 'footer': body('libary2.html', r['footer'])} for r in originals['subsections']]
    entries = []
    for r in originals['items']:
        target = link('', r['filename']) if r['filename'] else ''
        kind, code, size, format_name = 'external', '', 0, ''
        path = local_path('', r['filename']) if r['filename'] else None
        path = aliases.get(path, path)
        search = ''
        title = plain(r['name'])
        if target.startswith('/lib/read/'):
            kind, code = 'article', target.split('#', 1)[0].rsplit('/', 1)[1]
            search = by_code[code]['search_text']
            title = title or by_code[code]['title']
        elif target.startswith('/talks/'):
            kind = 'answer'
            t = talks[int(target.rsplit('/', 1)[1])]
            search = plain(t['question'] + ' ' + t['answer'])
            title = title or plain(t['question'])[:180]
        elif path in snapshot['assets']:
            kind = 'audio' if Path(path).suffix.lower() in ('.mp3', '.wma', '.wav', '.ogg') else 'file'
            size, format_name = snapshot['assets'][path]['size'], Path(path).suffix[1:].upper()
        elif not target:
            kind = 'note'
        elif path in snapshot['missing'] and path not in aliases:
            kind, target = 'missing', ''
            issues.append({'kind': 'missing_catalogue_file', 'entry': r['id'], 'source': r['filename']})
        entries.append({'id': r['id'], 'subsection_id': r['id_subsection'], 'title': title or 'Материал без названия', 'kind': kind, 'url': target, 'document_code': code, 'search_text': search, 'format': format_name, 'size': size, 'source_url': r['filename']})
    if thought_topics:
        # Negative IDs distinguish file-only records from legacy database IDs.
        subsections.append({'id': -13, 'section_id': 13, 'title': 'Цитаты по темам', 'sort_order': 0, 'header': '', 'footer': ''})
        code = code_for('thought/index.html')
        for i, topic in enumerate(thought_topics, 1):
            entries.append({'id': -13000-i, 'subsection_id': -13, 'title': topic['title'], 'kind': 'article', 'url': '/lib/read/' + code + '#' + topic['anchor'], 'document_code': code, 'search_text': plain(topic['body']), 'format': '', 'size': 0, 'source_url': '/thought/'})
    return {'version': 1, 'sections': sections, 'subsections': subsections, 'entries': entries, 'documents': documents, 'assets': sorted(used.values(), key=lambda a: a['object_key']), 'aliases': aliases, 'issues': issues, 'source_catalogue': originals, 'thoughts': thought_topics}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('snapshot', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    result = prepare(json.loads(args.snapshot.read_text(encoding='utf-8-sig')), json.loads(Path('data/gallery/catalogue.json').read_text(encoding='utf-8')))
    from validate import audit
    validation = audit(json.loads(args.snapshot.read_text(encoding='utf-8-sig')), result)
    if validation['failures']:
        raise ValueError('content preservation failed: ' + ', '.join(f['path'] for f in validation['failures']))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + '\n', encoding='utf-8', newline='\n')
    print(json.dumps({k: len(result[k]) for k in ('sections', 'subsections', 'entries', 'documents', 'assets', 'issues')}))
