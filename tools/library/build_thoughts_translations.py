"""Build reviewed EN/FR translations without changing Russian library records.

python tools/library/build_thoughts_translations.py catalogue.json thoughts-translations.json output.sql
Existing, different translations are conflicts, never silently overwritten.
"""
import argparse
import hashlib
import json
import re
from html import escape, unescape
from pathlib import Path

from build_import import literal


def plain(value):
    return ' '.join(unescape(re.sub(r'<[^>]+>', '', value)).split())


def checked_map(rows, key, expected):
    result = {r[key]: r for r in rows}
    if len(result) != len(rows) or set(result) != set(expected):
        raise ValueError('Missing, extra or duplicate translations: ' + key)
    for row in rows:
        for lang in ('en', 'fr'):
            value = row.get(lang)
            if not isinstance(value, str) or not value.strip() or re.search(r'[А-Яа-яЁё<>]', value):
                raise ValueError('Empty, untranslated or HTML translation: ' + str(row[key]))
    return result


def translated_rows(catalogue, translations):
    topics = catalogue['thoughts']
    doc = next(d for d in catalogue['documents'] if d['source_path'] == translations['source_path'])
    if doc['source_sha256'] != translations['source_sha256']:
        raise ValueError('Thoughts source changed')
    quotes = checked_map(translations['quotes'], 'ru', {plain(q['html']) for t in topics for q in t['quotes']})
    authors = checked_map(translations['authors'], 'ru', {q['author'] for t in topics for q in t['quotes']})
    titles = checked_map(translations['topics'], 'anchor', {t['anchor'] for t in topics})
    for source, row in quotes.items():
        if row['id'] != hashlib.sha256(source.encode()).hexdigest()[:16]:
            raise ValueError('Quotation identity changed')
    section = next(s for s in catalogue['sections'] if s['id'] == 13)
    subsection = next(s for s in catalogue['subsections'] if s['id'] == -13)
    for name, original in [('title', section['title']), ('subsection', subsection['title'])]:
        checked_map([translations[name]], 'ru', [original])
    checked_map([translations['intro']], 'ru', ['Изречения Святых Отцов, подвижников благочестия и веры, мыслителей на разные темы.'])
    for lang in ('en', 'fr'):
        if not translations['translation_note'].get(lang, '').strip():
            raise ValueError('Missing provenance note')
    rows = []
    for lang in ('en', 'fr'):
        rows.append(('section', section, {'section_id': section['id'], 'locale': lang, 'title': translations['title'][lang]}))
        rows.append(('subsection', subsection, {'subsection_id': subsection['id'], 'locale': lang, 'title': translations['subsection'][lang], 'header': '', 'footer': ''}))
        body = '<h1>' + escape(translations['title'][lang]) + '</h1><p>' + escape(translations['intro'][lang]) + '</p>'
        for topic in topics:
            if titles[topic['anchor']]['ru'] != topic['title']:
                raise ValueError('Topic source changed')
            title = titles[topic['anchor']][lang]
            fragment, group = [], None
            for quote in topic['quotes']:
                if group != quote['group']:
                    if group is not None:
                        fragment.append('</ul>')
                    fragment.append('<p><strong>' + escape(authors[quote['author']][lang]) + '</strong></p><ul>')
                    group = quote['group']
                fragment.append('<li>' + escape(quotes[plain(quote['html'])][lang]) + '</li>')
            fragment.append('</ul>')
            fragment = ''.join(fragment)
            body += '<h2 id="' + topic['anchor'] + '">' + escape(title) + '</h2>' + fragment
            entry = next(e for e in catalogue['entries'] if e['document_code'] == doc['code'] and e['url'].endswith('#' + topic['anchor']))
            if entry['title'] != topic['title'] or plain(topic['body']) != entry['search_text']:
                # Imported search text inserts spaces around inline elements.
                # It must at least contain precisely the same non-whitespace text.
                if entry['title'] != topic['title'] or re.sub(r'\s', '', plain(topic['body'])) != re.sub(r'\s', '', entry['search_text']):
                    raise ValueError('Entry source changed')
            rows.append(('entry', entry, {'entry_id': entry['id'], 'locale': lang, 'title': title, 'search_text': plain(fragment.replace('</li>', '</li> ').replace('</strong>', '</strong> '))}))
        rows.append(('document', doc, {'document_code': doc['code'], 'locale': lang, 'title': translations['title'][lang], 'body': body, 'search_text': plain(re.sub(r'</(?:h[12]|p|li)>', ' ', body)), 'note': translations['translation_note'][lang]}))
    return rows


def build(catalogue, translations):
    rows = translated_rows(catalogue, translations)
    tables = ['web.library_' + kind for kind in ('section', 'subsection', 'entry', 'document')]
    sql = ['BEGIN;', 'SET LOCAL standard_conforming_strings=on;',
           'LOCK TABLE ' + ','.join(tables) + ' IN SHARE MODE;',
           'LOCK TABLE ' + ','.join(t + '_translation' for t in tables) + ' IN SHARE ROW EXCLUSIVE MODE;']
    for kind, source, row in rows:
        pk = 'code' if kind == 'document' else 'id'
        table = 'web.library_' + kind
        source = dict(source)
        if kind == 'entry' and not source['document_code']:
            source['document_code'] = None
        expected = literal(json.dumps(source, ensure_ascii=False)) + '::jsonb'
        predicate = f"SELECT 1 FROM {table} t WHERE {pk}={literal(source[pk])} AND to_jsonb(t)={expected}"
        sql.append(f"DO $thoughts_guard$ BEGIN IF NOT EXISTS({predicate}) THEN RAISE EXCEPTION 'Thoughts source conflict: {kind} {source[pk]}'; END IF; END $thoughts_guard$;")
        fk = next(iter(row))
        match = f"{fk}={literal(row[fk])} AND locale={literal(row['locale'])}"
        expected = literal(json.dumps(row, ensure_ascii=False)) + '::jsonb'
        sql.append(f"DO $thoughts_guard$ BEGIN IF EXISTS(SELECT 1 FROM {table}_translation t WHERE {match} AND to_jsonb(t)<>{expected}) THEN RAISE EXCEPTION 'Thoughts translation conflict'; END IF; END $thoughts_guard$;")
        sql.append(f"INSERT INTO {table}_translation({','.join(row)}) VALUES({','.join(literal(v) for v in row.values())}) ON CONFLICT DO NOTHING;")
    return '\n'.join(sql) + '\nCOMMIT;\n'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('translations', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    args.output.write_text(build(json.loads(args.catalogue.read_text(encoding='utf-8')), json.loads(args.translations.read_text(encoding='utf-8'))), encoding='utf-8', newline='\n')
    print('Validated EN/FR thoughts; guarded translation-only transaction written.')
