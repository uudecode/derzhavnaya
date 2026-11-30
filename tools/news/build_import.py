"""Build an atomic, repeatable EN/FR news import guarded by the full source snapshot."""
import argparse
import json
from pathlib import Path


def literal(value):
    if value is None:
        return 'NULL'
    # Explicit escapes survive text-mode CRLF normalization in import clients.
    escaped = str(value).replace('\\', '\\\\').replace("'", "''").replace('\r', '\\r').replace('\n', '\\n')
    return "E'" + escaped + "'"


def build(catalogue):
    rows = catalogue['news']
    if not rows or len({r['id'] for r in rows}) != len(rows):
        raise ValueError('empty archive or duplicate news IDs')
    sources = []
    translations = []
    for row in rows:
        if not isinstance(row['id'], int) or row['id'] <= 0:
            raise ValueError('invalid news ID')
        sources.append('(' + ','.join(literal(row[k]) for k in ('id', 'data', 'news', 'url', 'chapter')) + ')')
        for lang in ('en', 'fr'):
            body = row['translations'][lang]
            if row['news'].strip() and not body.strip():
                raise ValueError('empty translation')
            translations.append('(' + ','.join(literal(v) for v in (row['id'], lang, row['news'], body)) + ')')
    return """BEGIN;
SET LOCAL standard_conforming_strings = on;
LOCK TABLE public.hram_news IN SHARE MODE;
CREATE TEMP TABLE expected_news (id integer PRIMARY KEY, data date, news text, url text, chapter text) ON COMMIT DROP;
INSERT INTO expected_news VALUES
""" + ',\n'.join(sources) + """;
DO $news_guard$ BEGIN
IF EXISTS (
 SELECT 1 FROM expected_news e FULL JOIN public.hram_news n ON n.id=e.id
 WHERE e.id IS NULL OR n.id IS NULL OR
 ROW(e.data,e.news,e.url,e.chapter) IS DISTINCT FROM ROW(n.data,n.news,n.url,n.chapter)
) THEN RAISE EXCEPTION 'News source changed; export and review the archive again'; END IF;
END $news_guard$;
INSERT INTO web.news_translation(news_id, locale, source_news, body) VALUES
""" + ',\n'.join(translations) + """
ON CONFLICT (news_id, locale) DO NOTHING;
COMMIT;
"""


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    # Preserve text-node newlines inside SQL literals on Windows as well as Unix.
    args.output.write_text(build(json.loads(args.catalogue.read_text(encoding='utf-8'))), encoding='utf-8', newline='\n')
