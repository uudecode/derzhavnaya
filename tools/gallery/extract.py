"""Build a deterministic gallery manifest from a read-only legacy HTML snapshot.

Usage: python tools/gallery/extract.py snapshot.json manifest.json
Requires beautifulsoup4. No network or database writes.
"""
import hashlib
import html as html_module
import json
import posixpath
import re
import sys
from collections import deque
from pathlib import Path
from urllib.parse import unquote, urlsplit

from bs4 import BeautifulSoup, Comment, NavigableString, Tag

ROOTS = {
    'foto-derzhavnaya.html': (-100, 'sovereign-iconography'),
    'foto2.html': (-101, 'our-church'),
    'foto6.html': (-102, 'church-shrines'),
    'foto-prazdniki.html': (-103, 'our-feast-days'),
    'foto-visites.html': (-104, 'our-visits'),
    'foto-pelerinage.html': (-105, 'our-pilgrimages'),
    'foto-enfants.html': (-106, 'church-and-children'),
    'foto-rozhd-tcheniya.html': (-107, 'christmas-educational-readings-moscow'),
    'foto-different.html': (-108, 'misc'),
    'news/2004/10/foto-leuchino091004.html': (-10400, 'leushino-2004-10-09'),
}


def clean(text):
    return re.sub(r'\s+', ' ', text).strip()


def local_path(page, link):
    try:
        u = urlsplit(link)
    except ValueError:
        return None
    if u.scheme not in ('', 'http', 'https') or u.netloc not in ('', 'derzhavnaya.spb.ru', 'www.derzhavnaya.spb.ru'):
        return None
    path = unquote(u.path)
    if not path:
        return None
    path = posixpath.normpath(path.lstrip('/') if path.startswith('/') else posixpath.join(posixpath.dirname(page), path))
    return None if path.startswith('../') else path


def code_for(page):
    return ROOTS[page][1] if page in ROOTS else 'album-' + hashlib.sha256(page.encode()).hexdigest()[:16]


def extract(snapshot):
    pages = snapshot['pages']
    assets = {p:a for p,a in snapshot['assets'].items() if a['size']>0 and a['width']>0 and a['height']>0}
    repairs = snapshot.get('repairs', {})
    aliases = snapshot.get('aliases', {})
    soups = {p: BeautifulSoup(html, 'html.parser') for p, html in pages.items()}
    queue = deque([('foto.html', None, 'Фотогалерея')])
    visited, categories, used = set(), [], {}
    issues = [{'kind': 'missing_legacy_link', 'path': p} for p in snapshot.get('missing', [])]
    issues += [{'kind':'invalid_image','path':p} for p in snapshot['assets'] if p not in assets]

    def object_key(path):
        item = assets[path]
        key = 'gallery/' + item['sha256'] + Path(path).suffix.lower()
        used.setdefault(key, dict(item, source_path=path, object_key=key))
        return key

    while queue:
        page, parent, link_title = queue.popleft()
        if page in visited:
            continue
        visited.add(page)
        soup = soups[page]
        code = None if page == 'foto.html' else code_for(page)
        for a in soup.find_all('a', href=True):
            target = local_path(page, a['href'])
            target = aliases.get(target,target)
            if target in soups and target not in visited:
                queue.append((target, code, clean(a.get_text(' ', strip=True))))
        if code is None:
            continue

        # Incoming gallery links are more reliable than malformed legacy headings
        # that sometimes swallow the entire page due to a missing closing tag.
        title = link_title
        headings = [clean(h.get_text(' ', strip=True)) for h in soup.find_all(['h1', 'h2']) if not h.find('img')]
        headings = [h for h in headings if 12 < len(h) < 600 and h.lower() not in ('фотогалерея', 'наши праздники', 'наши визиты', 'наши паломничества')]
        if headings:
            title = headings[-1]
        if not title or len(title) < 12 or title.lower().startswith(('здесь', 'на отдельной', 'фотоотчет', 'фотоотчёт')):
            title_tag = soup.find('title')
            title = clean(title_tag.get_text(' ', strip=True)).split('::')[-1].strip() if title_tag else link_title
        title = title.rstrip('.')
        candidates = []
        for im in soup.find_all('img'):
            path = local_path(page, im.get('src', ''))
            if not path:
                continue
            meta = assets.get(path)
            is_photo = 'gallery' in im.get('class', []) or (meta and max(meta['width'], meta['height']) >= 150 and min(meta['width'], meta['height']) >= 80)
            if is_photo:
                candidates.append((im, path))
        image_ids = {id(im) for im, _ in candidates}
        intro = []
        if candidates:
            for node in soup.descendants:
                if id(node) in image_ids:
                    break
                if type(node) is not NavigableString:
                    continue
                if any(p.name in ('title','script','style','h1','h2','h5') for p in node.parents):
                    continue
                text = clean(str(node))
                if text and text.lower() not in ('фотогалерея','наши паломничества','наши визиты','наши праздники','храм и дети') and text != title:
                    intro.append(text)
        description = '<p>'+html_module.escape(clean(' '.join(intro)))+'</p>' if intro else ''
        photos = []
        for index, (im, thumb) in enumerate(candidates):
            original, texts = None, []
            parent_link = im.find_parent('a', href=True)
            if parent_link:
                linked = local_path(page, parent_link['href'])
                if linked and Path(linked).suffix.lower() in ('.jpg', '.jpeg', '.gif', '.png', '.webp'):
                    original = linked
            for node in im.next_elements:
                if id(node) in image_ids:
                    break
                if isinstance(node, Comment):
                    if 'bottom.html' in str(node):
                        break
                    continue
                if isinstance(node, Tag):
                    if node.name in ('h1', 'h2', 'h5', 'hr'):
                        break
                    if node.name == 'a' and node.get('href'):
                        target = local_path(page, node['href'])
                        if target in soups:
                            break
                        if target and Path(target).suffix.lower() in ('.jpg', '.jpeg', '.gif', '.png', '.webp') and original is None:
                            original = target
                    continue
                if isinstance(node, NavigableString) and node.parent.name not in ('script', 'style'):
                    text = clean(str(node))
                    if re.match(r'(?i)(на главную|вернуться|на предыдущую|назад)', text):
                        break
                    if text:
                        texts.append(text)
                        a = node.find_parent('a', href=True)
                        if a and a['href'].startswith(('http://', 'https://')):
                            texts.append('(' + a['href'] + ')')
            caption = clean(' '.join(texts))
            alt = clean(im.get('alt', ''))
            repair = repairs.get(page+':'+str(index))
            if repair:
                issues.append({'kind':'original_link_repaired','page':page,'index':index,'old_original':original,**repair})
                original = repair['original']
            if thumb not in assets and original not in assets:
                issues.append({'kind': 'unavailable_photo', 'page': page, 'index': index, 'thumbnail': thumb, 'original': original})
                continue
            if original not in assets:
                if original:
                    issues.append({'kind': 'original_missing_using_thumbnail', 'page': page, 'index': index, 'original': original, 'thumbnail': thumb})
                original = thumb
            if thumb not in assets:
                thumb = original
            # Explicitly report mismatched stems. Do not guess a different file.
            normalized = lambda p: re.sub(r'(?i)([_-](small|min|thumb))+$', '', Path(p).stem.rstrip('.'))
            if not repair and normalized(thumb) != normalized(original):
                issues.append({'kind': 'ambiguous_original_using_thumbnail', 'page': page, 'index': index, 'original': original, 'thumbnail': thumb})
                original = thumb
            meta = assets[original]
            photos.append({'source_index': index, 'source_path': original, 'object_key': object_key(original),
                           'thumbnail_object_key': object_key(thumb), 'width': meta['width'], 'height': meta['height'],
                           'translations': {'ru': {'caption': caption, 'alt': alt}}})
        categories.append({'code': code, 'existing_id': ROOTS.get(page, (None,))[0], 'parent_code': parent,
                           'source_path': page, 'sort_order': len(categories),
                           'translations': {'ru': {'title': title, 'slug': code, 'description': description}}, 'photos': photos})
    # Navigation can lead to prose-only pages unrelated to the photo archive.
    # Keep all roots and any node with photos or a nonempty descendant.
    keep = {c['code'] for c in categories if c['photos'] or c['source_path'] in ROOTS}
    by_code = {c['code']: c for c in categories}
    for code in list(keep):
        parent = by_code[code]['parent_code']
        while parent and parent not in keep:
            keep.add(parent)
            parent = by_code[parent]['parent_code']
    categories = [c for c in categories if c['code'] in keep]
    return {'version': 1, 'categories': categories, 'assets': list(used.values()), 'issues': issues}


if __name__ == '__main__':
    snapshot = json.loads(Path(sys.argv[1]).read_text(encoding='utf-8-sig'))
    manifest = extract(snapshot)
    Path(sys.argv[2]).write_text(json.dumps(manifest, ensure_ascii=False, indent=2)+'\n', encoding='utf-8')
    print(json.dumps({'albums': len(manifest['categories']), 'photos': sum(len(c['photos']) for c in manifest['categories']),
                      'assets': len(manifest['assets']), 'issues': len(manifest['issues'])}))
