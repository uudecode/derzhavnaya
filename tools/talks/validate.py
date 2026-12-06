"""Offline archive coverage, original preservation, and translation structure checks."""
import argparse
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from tools.talks.build_import import validate
from tools.talks.translate import units, validate_translations


def check(source, catalogue, exceptions):
    validate(source, catalogue)
    items = units(source)
    rows = [{'id': f"{r['id']}:{field}", **{lang: r['translations'][lang][field] for lang in ('en', 'fr')}}
            for r in catalogue['talks'] for field in ('name', 'question', 'answer') if r[field].strip()]
    findings = validate_translations(items, rows, exceptions)
    if findings:
        raise ValueError(json.dumps(findings, ensure_ascii=False))
    return {'public_records': len(source['talks']), 'translated_records': len(catalogue['talks']) * 2,
            'translated_fields': len(rows) * 2, 'originals_identical': True, 'unresolved_findings': 0}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=Path)
    parser.add_argument('catalogue', type=Path)
    args = parser.parse_args()
    exceptions = {r['id']: r for r in json.loads(Path('data/talks/validation-exceptions.json').read_text(encoding='utf-8'))}
    print(json.dumps(check(json.loads(args.source.read_text(encoding='utf-8')),
                           json.loads(args.catalogue.read_text(encoding='utf-8')), exceptions)))
