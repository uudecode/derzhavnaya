"""Validate a gallery manifest and produce an atomic, repeatable PostgreSQL import.

Usage: python tools/gallery/build_import.py manifest.json import.sql
Apply schema migrations first. Existing translations are never overwritten.
"""
import json
import re
import sys
from pathlib import Path, PurePosixPath


def validate(m):
    if m['version'] != 1:
        raise ValueError('unsupported manifest version')
    codes = {c['code'] for c in m['categories']}
    if len(codes) != len(m['categories']):
        raise ValueError('duplicate album code')
    assets = {a['object_key']: a for a in m['assets']}
    if len(assets) != len(m['assets']):
        raise ValueError('duplicate asset key')
    for a in assets.values():
        path = PurePosixPath(a['source_path'])
        if path.is_absolute() or '..' in path.parts or '\\' in str(path):
            raise ValueError('unsafe source path')
        if not re.fullmatch(r'[a-f0-9]{64}', a['sha256']) or a['object_key'] != 'gallery/'+a['sha256']+path.suffix.lower():
            raise ValueError('asset key does not match digest')
        if a['size'] <= 0 or a['width'] <= 0 or a['height'] <= 0:
            raise ValueError('invalid image metadata')
    parents = {c['code']:c['parent_code'] for c in m['categories']}
    for c in m['categories']:
        if not re.fullmatch(r'[a-z0-9-]+', c['code']):
            raise ValueError('invalid album code')
        seen = {c['code']}
        parent = c['parent_code']
        while parent:
            if parent not in codes or parent in seen:
                raise ValueError('invalid album hierarchy')
            seen.add(parent)
            parent = parents[parent]
        if not c['translations']['ru']['title'].strip():
            raise ValueError('missing original title')
        indices = [p['source_index'] for p in c['photos']]
        if len(indices) != len(set(indices)) or any(i < 0 for i in indices):
            raise ValueError('invalid photo source indices')
        for p in c['photos']:
            if p['object_key'] not in assets or p['thumbnail_object_key'] not in assets:
                raise ValueError('unlisted photo asset')
            if 'ru' not in p['translations']:
                raise ValueError('missing original photo metadata')
        for translations in [c['translations']]+[p['translations'] for p in c['photos']]:
            if set(translations)-{'ru','en','fr'}:
                raise ValueError('unsupported language')


def quote(value):
    return 'NULL' if value is None else "'"+str(value).replace("'", "''")+"'"


def build_sql(m):
    validate(m)
    lines = ['BEGIN;', 'SET LOCAL standard_conforming_strings = on;',
             "SELECT pg_advisory_xact_lock(hashtext('derzhavnaya-gallery-import'));",
             'LOCK TABLE web.gallery_category, web.gallery_photo IN SHARE ROW EXCLUSIVE MODE;']
    for c in m['categories']:
        code, source = quote(c['code']), quote(c['source_path'])
        lines.append(f"DO $$ BEGIN IF EXISTS(SELECT 1 FROM web.gallery_category WHERE code={code} AND source_path IS NOT NULL AND source_path<>{source}) THEN RAISE EXCEPTION 'Gallery source conflict'; END IF; END $$;")
        lines.append(f"INSERT INTO web.gallery_category(code,source_path,sort_order) VALUES({code},{source},{c['sort_order']}) ON CONFLICT(code) DO UPDATE SET source_path=EXCLUDED.source_path,sort_order=EXCLUDED.sort_order;")
    for c in m['categories']:
        code = quote(c['code'])
        cid = f'(SELECT id FROM web.gallery_category WHERE code={code})'
        parent = f"(SELECT id FROM web.gallery_category WHERE code={quote(c['parent_code'])})" if c['parent_code'] else 'NULL'
        lines.append(f'UPDATE web.gallery_category SET parent_id={parent} WHERE id={cid};')
        for lang,t in c['translations'].items():
            lines.append(f"INSERT INTO web.gallery_category_translation(category_id,locale,title,slug,description) VALUES({cid},{quote(lang)},{quote(t['title'])},{quote(t['slug'])},{quote(t['description'])}) ON CONFLICT(category_id,locale) DO NOTHING;")
        for order,p in enumerate(c['photos']):
            lines.append(f"INSERT INTO web.gallery_photo(category_id,source_index,object_key,thumbnail_object_key,width,height,sort_order) VALUES({cid},{p['source_index']},{quote(p['object_key'])},{quote(p['thumbnail_object_key'])},{p['width']},{p['height']},{order}) ON CONFLICT(category_id,source_index) WHERE source_index IS NOT NULL DO UPDATE SET object_key=EXCLUDED.object_key,thumbnail_object_key=EXCLUDED.thumbnail_object_key,width=EXCLUDED.width,height=EXCLUDED.height,sort_order=EXCLUDED.sort_order;")
            pid = f"(SELECT id FROM web.gallery_photo WHERE category_id={cid} AND source_index={p['source_index']})"
            for lang,t in p['translations'].items():
                lines.append(f"INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES({pid},{quote(lang)},{quote(t['caption'])},{quote(t['alt'])}) ON CONFLICT(photo_id,locale) DO NOTHING;")
    lines.append('COMMIT;')
    return '\n'.join(lines)+'\n'


if __name__ == '__main__':
    m=json.loads(Path(sys.argv[1]).read_text(encoding='utf-8-sig'))
    Path(sys.argv[2]).write_text(build_sql(m),encoding='utf-8')
    print(f"Validated {len(m['categories'])} albums and {sum(len(c['photos']) for c in m['categories'])} photos.")
