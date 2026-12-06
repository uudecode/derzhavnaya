"""Build a translations-only import, guarded by the complete public source snapshot."""
import argparse
import json
from pathlib import Path


def literal(value):
    if value is None:
        return 'NULL'
    return "E'" + str(value).replace('\\', '\\\\').replace("'", "''").replace('\r', '\\r').replace('\n', '\\n') + "'"


def validate(source, catalogue):
    original = source['talks']
    translated = catalogue['talks']
    if not original or len({r['id'] for r in original}) != len(original):
        raise ValueError('Empty source or duplicate IDs')
    # Independent of any translation/cleanup logic: every original field must
    # remain byte-for-byte identical, and no record may disappear or be added.
    if [{k: v for k, v in r.items() if k != 'translations'} for r in translated] != original:
        raise ValueError('Source text, metadata or record coverage changed')
    for row in translated:
        if type(row['id']) is not int or row['id'] <= 0:
            raise ValueError('Invalid ID')
        if set(row['translations']) != {'en', 'fr'}:
            raise ValueError('Missing or unexpected language')
        for lang, fields in row['translations'].items():
            if set(fields) != {'name', 'question', 'answer'}:
                raise ValueError('Incomplete translated record')
            for field, text in fields.items():
                if not isinstance(text, str) or bool(text.strip()) != bool(row[field].strip()):
                    raise ValueError(f'Empty or invented text: {row["id"]}:{lang}:{field}')


def build(source, catalogue, *, partial=False):
    if partial:
        original = source['talks']
        if not original or len({r['id'] for r in original}) != len(original):
            raise ValueError('Empty source or duplicate IDs')
        selected = {r['id'] for r in catalogue['talks']}
        validate({'talks': [r for r in original if r['id'] in selected]}, catalogue)
    else:
        validate(source, catalogue)
    sources, translations = [], []
    # Even a partial import checks the entire public source snapshot in the DB.
    for row in source['talks']:
        sources.append('(' + ','.join(literal(row[k]) for k in ('id', 'data_q', 'data_a', 'name', 'question', 'answer')) + ')')
    for row in catalogue['talks']:
        for lang in ('en', 'fr'):
            translations.append('(' + ','.join(literal(v) for v in (
                row['id'], lang, row['name'], row['question'], row['answer'],
                row['translations'][lang]['name'], row['translations'][lang]['question'], row['translations'][lang]['answer'])) + ')')
    return """BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '120s';
SET LOCAL standard_conforming_strings = on;
LOCK TABLE public.hram_talk IN SHARE MODE;
LOCK TABLE web.talk_translation IN SHARE ROW EXCLUSIVE MODE;
CREATE TEMP TABLE expected_talk (id integer PRIMARY KEY,data_q date,data_a date,name text,question text,answer text) ON COMMIT DROP;
INSERT INTO expected_talk VALUES
""" + ',\n'.join(sources) + """;
DO $source_guard$ BEGIN
IF EXISTS (
 SELECT 1 FROM expected_talk e FULL JOIN (SELECT * FROM public.hram_talk WHERE flag=1) q ON q.id=e.id
 WHERE e.id IS NULL OR q.id IS NULL OR
 ROW(e.data_q,e.data_a,e.name,e.question,e.answer) IS DISTINCT FROM ROW(q.data_q,q.data_a,q.name,q.question,q.answer)
) THEN RAISE EXCEPTION 'Public talk source changed; export and review again'; END IF;
END $source_guard$;
CREATE TEMP TABLE expected_translation (LIKE web.talk_translation INCLUDING ALL) ON COMMIT DROP;
INSERT INTO expected_translation VALUES
""" + ',\n'.join(translations) + """;
INSERT INTO web.talk_translation SELECT * FROM expected_translation ON CONFLICT (talk_id,locale) DO NOTHING;
DO $translation_guard$ BEGIN
IF EXISTS (
 SELECT 1 FROM expected_translation e JOIN web.talk_translation t USING(talk_id,locale)
 WHERE ROW(e.source_name,e.source_question,e.source_answer,e.name,e.question,e.answer)
 IS DISTINCT FROM ROW(t.source_name,t.source_question,t.source_answer,t.name,t.question,t.answer)
) THEN RAISE EXCEPTION 'Talk translation conflict; existing edit preserved'; END IF;
END $translation_guard$;
COMMIT;
"""


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=Path)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('output', type=Path)
    parser.add_argument('--partial', action='store_true', help='Import only completed records, while checking the full public source snapshot')
    args = parser.parse_args()
    args.output.write_text(build(json.loads(args.source.read_text(encoding='utf-8')),
                                 json.loads(args.catalogue.read_text(encoding='utf-8')), partial=args.partial), encoding='utf-8', newline='\n')
