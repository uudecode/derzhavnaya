"""Produce a translation-only transaction, guarded against changed source text.

Usage: python tools/gallery/build_translations.py original.json translated.json output.sql
Existing translations and all album/photo metadata must be unchanged. Existing
database translations are preserved even if added after the original snapshot.
"""
import copy
import json
import sys
from pathlib import Path

from build_import import quote, validate


def guard(predicate, message):
    body=f"BEGIN IF NOT EXISTS({predicate}) THEN RAISE EXCEPTION {quote(message)}; END IF; END"
    tag='gallery_guard'
    while '$'+tag+'$' in body:
        tag+='_'
    delimiter='$'+tag+'$'
    return f'DO {delimiter} {body} {delimiter};'


def check_unchanged(original, translated):
    validate(original)
    validate(translated)
    stripped=copy.deepcopy(translated)
    if len(original['categories'])!=len(stripped['categories']):
        raise ValueError('category list changed')
    for before,after in zip(original['categories'],stripped['categories']):
        if len(before['photos'])!=len(after['photos']):raise ValueError('photo list changed')
        for old,new in [(before['translations'],after['translations'])]+[(p['translations'],q['translations']) for p,q in zip(before['photos'],after['photos'])]:
            if set(new)!={'ru','en','fr'}:raise ValueError('incomplete language coverage')
            for lang in old:
                if old[lang]!=new[lang]:raise ValueError('existing translation changed')
            for lang in set(new)-set(old):del new[lang]
    if original!=stripped:raise ValueError('non-translation catalogue data changed')


def build_sql(original,translated):
    check_unchanged(original,translated)
    lines=['BEGIN;','SET LOCAL standard_conforming_strings = on;',
           "SELECT pg_advisory_xact_lock(hashtext('derzhavnaya-gallery-import'));",
           'LOCK TABLE web.gallery_category, web.gallery_photo IN SHARE MODE;',
           'LOCK TABLE web.gallery_category_translation, web.gallery_photo_translation IN SHARE ROW EXCLUSIVE MODE;']
    for before,c in zip(original['categories'],translated['categories']):
        cid=f"(SELECT id FROM web.gallery_category WHERE code={quote(c['code'])})"
        ru=before['translations']['ru']
        predicate=f"SELECT 1 FROM web.gallery_category c JOIN web.gallery_category_translation t ON t.category_id=c.id AND t.locale='ru' WHERE c.id={cid} AND c.source_path={quote(c['source_path'])} AND t.title={quote(ru['title'])} AND t.description={quote(ru['description'])}"
        lines.append(guard(predicate,'Gallery category source changed'))
        for lang in ('en','fr'):
            if lang in before['translations']:continue
            t=c['translations'][lang]
            lines.append(f"INSERT INTO web.gallery_category_translation(category_id,locale,title,slug,description) VALUES({cid},{quote(lang)},{quote(t['title'])},{quote(t['slug'])},{quote(t['description'])}) ON CONFLICT(category_id,locale) DO NOTHING;")
        for old,p in zip(before['photos'],c['photos']):
            pid=f"(SELECT id FROM web.gallery_photo WHERE category_id={cid} AND source_index={p['source_index']})"
            ru=old['translations']['ru']
            predicate=f"SELECT 1 FROM web.gallery_photo p JOIN web.gallery_photo_translation t ON t.photo_id=p.id AND t.locale='ru' WHERE p.id={pid} AND p.object_key={quote(p['object_key'])} AND t.caption IS NOT DISTINCT FROM {quote(ru['caption'])} AND t.alt={quote(ru['alt'])}"
            lines.append(guard(predicate,'Gallery photo source changed'))
            for lang in ('en','fr'):
                if lang in old['translations']:continue
                t=p['translations'][lang]
                lines.append(f"INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES({pid},{quote(lang)},{quote(t['caption'])},{quote(t['alt'])}) ON CONFLICT(photo_id,locale) DO NOTHING;")
    lines.append('COMMIT;')
    return '\n'.join(lines)+'\n'


if __name__=='__main__':
    original,translated=[json.loads(Path(p).read_text(encoding='utf-8-sig')) for p in sys.argv[1:3]]
    Path(sys.argv[3]).write_text(build_sql(original,translated),encoding='utf-8')
    print('Validated complete translations; guarded translation-only SQL written.')
