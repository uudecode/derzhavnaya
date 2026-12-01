"""Prepare the public prayer lists, preserving every nonblank source line.

Usage: python tools/prayers/build_import.py source.json translations.json output.sql
The source files are Windows-1251 text from the old site's pray_for directory.
Repeated names and multiple names on one line are intentionally preserved.
"""
import argparse
import hashlib
import json
import re
from pathlib import Path


def literal(value):
    return "E'" + str(value).replace('\\', '\\\\').replace("'", "''").replace('\r', '\\r').replace('\n', '\\n') + "'"


def prepare(source, translations):
    rows = {'prayer_list': [], 'prayer_entry': [], 'prayer_entry_translation': []}
    used = set()
    for kind, filename in [('living', 'o_zdravii.txt'), ('departed', 'o_upokoenii.txt')]:
        path = 'pray_for/' + filename
        files = [f for f in source['files'] if f['path'] == path]
        if len(files) != 1:
            raise ValueError('Missing or duplicate source: ' + path)
        f = files[0]
        if hashlib.sha256(f['text'].encode(f['encoding'])).hexdigest() != f['sha256']:
            raise ValueError('Source digest mismatch: ' + path)
        rows['prayer_list'].append({'kind': kind, 'source_path': path, 'source_sha256': f['sha256']})
        for line, original in enumerate(f['text'].splitlines(), 1):
            text = original.strip()
            if not text:
                continue
            if text not in translations:
                raise ValueError('Missing translation: ' + text)
            used.add(text)
            entry_type = 'heading' if text == 'почивших прихожан нашего храма:' else 'name'
            code = f'{kind}-{line:03}'
            rows['prayer_entry'].append({'code': code, 'list_kind': kind, 'source_line': line, 'entry_type': entry_type, 'original_text': text})
            if set(translations[text]) != {'en', 'fr'}:
                raise ValueError('Missing language: ' + text)
            for lang, translated in translations[text].items():
                if not isinstance(translated, str) or not translated.strip() or re.search(r'[<>А-Яа-яЁё]', translated):
                    raise ValueError('Empty or invalid translation: ' + text)
                if re.findall(r'\d+', text) != re.findall(r'\d+', translated):
                    raise ValueError('Date changed: ' + text)
                rows['prayer_entry_translation'].append({'entry_code': code, 'locale': lang, 'text': translated})
    if used != set(translations):
        raise ValueError('Unused translations')
    return rows


def build(source, translations):
    rows = prepare(source, translations)
    sql = ['BEGIN;', 'SET LOCAL standard_conforming_strings=on;',
           'LOCK TABLE web.prayer_list,web.prayer_entry,web.prayer_entry_translation IN SHARE ROW EXCLUSIVE MODE;']
    for table, records in rows.items():
        for row in records:
            keys = ['entry_code', 'locale'] if table.endswith('_translation') else [next(iter(row))]
            match = ' AND '.join(k + '=' + literal(row[k]) for k in keys)
            expected = literal(json.dumps(row, ensure_ascii=False)) + '::jsonb'
            sql.append(f"DO $prayers_guard$ BEGIN IF EXISTS(SELECT 1 FROM web.{table} t WHERE {match} AND to_jsonb(t)<>{expected}) THEN RAISE EXCEPTION 'Prayer import conflict: {table}'; END IF; END $prayers_guard$;")
            sql.append(f"INSERT INTO web.{table}({','.join(row)}) VALUES({','.join(literal(v) for v in row.values())}) ON CONFLICT DO NOTHING;")
    return '\n'.join(sql) + '\nCOMMIT;\n'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=Path)
    parser.add_argument('translations', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    source, translations = [json.loads(p.read_text(encoding='utf-8')) for p in (args.source, args.translations)]
    args.output.write_text(build(source, translations), encoding='utf-8', newline='\n')
    print('Source hashes, dates and language coverage checked; guarded prayer import written.')
