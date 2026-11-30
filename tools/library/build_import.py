"""Generate an atomic, source-guarded library import. Never changes legacy tables."""
import argparse
import json
from pathlib import Path


def literal(value):
    if value is None:
        return 'NULL'
    return "E'" + str(value).replace('\\', '\\\\').replace("'", "''").replace('\r', '\\r').replace('\n', '\\n') + "'"


def build(catalogue, previous=None):
    sql = ['BEGIN;', 'SET LOCAL standard_conforming_strings=on;', 'LOCK TABLE public.hram_lib,public.hram_lib_section,public.hram_lib_subsection IN SHARE MODE;']
    for key, table, query in [
        ('sections', 'hram_lib_section', 'SELECT * FROM public.hram_lib_section'),
        ('subsections', 'hram_lib_subsection', "SELECT id,id_section,name,weight,encode(header,'hex') AS header_hex,encode(footer,'hex') AS footer_hex FROM public.hram_lib_subsection"),
        ('items', 'hram_lib', 'SELECT * FROM public.hram_lib'),
    ]:
        source = [{k: v for k, v in row.items() if k not in ('header', 'footer')} for row in catalogue['source_catalogue'][key]]
        expected = literal(json.dumps(sorted(source, key=lambda r: r['id']), ensure_ascii=False))
        sql.append(f"DO $library_guard$ BEGIN IF (SELECT jsonb_agg(t ORDER BY id) FROM ({query}) t) IS DISTINCT FROM {expected}::jsonb THEN RAISE EXCEPTION 'Legacy library changed: {table}'; END IF; END $library_guard$;")
    specs = [
        ('sections', 'library_section', ['id', 'title', 'sort_order', 'url']),
        ('subsections', 'library_subsection', ['id', 'section_id', 'title', 'sort_order', 'header', 'footer']),
        ('documents', 'library_document', ['code', 'source_path', 'source_sha256', 'title', 'body', 'search_text']),
        ('entries', 'library_entry', ['id', 'subsection_id', 'title', 'kind', 'url', 'document_code', 'search_text', 'format', 'size', 'source_url']),
    ]
    if previous is not None:
        # Serialize repairs against application/editor writes. Existing content
        # must be exactly the reviewed previous import or already repaired.
        sql.append('LOCK TABLE web.library_section,web.library_subsection,web.library_document,web.library_entry IN SHARE ROW EXCLUSIVE MODE;')
        for key, table, fields in specs:
            old = {r[fields[0]]: r for r in previous[key]}
            for row in catalogue[key]:
                before = old.get(row[fields[0]])
                if before is None or before == row:
                    continue
                normalized = lambda r: {f: None if f == 'document_code' and not r[f] else r[f] for f in fields}
                before_json = literal(json.dumps(normalized(before), ensure_ascii=False)) + '::jsonb'
                after_json = literal(json.dumps(normalized(row), ensure_ascii=False)) + '::jsonb'
                match = fields[0] + '=' + literal(row[fields[0]])
                sql.append(f"DO $library_repair$ BEGIN IF NOT EXISTS (SELECT 1 FROM web.{table} t WHERE {match} AND to_jsonb(t) IN ({before_json},{after_json})) THEN RAISE EXCEPTION 'Library repair conflict: {table} {row[fields[0]]}'; END IF; END $library_repair$;")
                assignments = ','.join(f + '=' + literal(normalized(row)[f]) for f in fields[1:])
                sql.append(f'UPDATE web.{table} t SET {assignments} WHERE {match} AND to_jsonb(t)={before_json};')
    for key, table, fields in specs:
        rows = catalogue[key]
        if not rows or len({r[fields[0]] for r in rows}) != len(rows):
            raise ValueError('empty or duplicate records: ' + key)
        if previous is not None:
            existing = {r[fields[0]] for r in previous[key]}
            rows = [r for r in rows if r[fields[0]] not in existing]
            if not rows:
                continue
        values = []
        for row in rows:
            values.append('(' + ','.join(literal(None if f == 'document_code' and not row[f] else row[f]) for f in fields) + ')')
        sql.append('INSERT INTO web.' + table + '(' + ','.join(fields) + ') VALUES\n' + ',\n'.join(values) + '\nON CONFLICT DO NOTHING;')
    return '\n'.join(sql) + '\nCOMMIT;\n'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('output', type=Path)
    parser.add_argument('--previous', type=Path, help='Repair existing rows only when they match this reviewed previous catalogue')
    args = parser.parse_args()
    previous = json.loads(args.previous.read_text(encoding='utf-8')) if args.previous else None
    args.output.write_text(build(json.loads(args.catalogue.read_text(encoding='utf-8')), previous), encoding='utf-8', newline='\n')
