"""Merge translations written in Codex into the completed subset. No API calls."""
import argparse
import copy
import hashlib
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from tools.talks.validate import check


def source_hash(row):
    return hashlib.sha256(json.dumps(row, ensure_ascii=False, sort_keys=True,
                                    separators=(',', ':')).encode()).hexdigest()


def merge(source, completed, batches, exceptions):
    originals = {r['id']: r for r in source['talks']}
    ids = {r['id'] for r in completed['talks']}
    # Validate the existing subset before preserving or extending it.
    check({'talks': [r for r in source['talks'] if r['id'] in ids]}, completed, exceptions)
    results = {r['id']: copy.deepcopy(r) for r in completed['talks']}
    for batch in batches:
        record_ids = batch['record_ids']
        if len(record_ids) != len(set(record_ids)) or set(map(str, record_ids)) != set(batch['translations']):
            raise ValueError('Duplicate or missing batch records')
        for record_id in record_ids:
            row = originals[record_id]
            if batch['source_sha256'][str(record_id)] != source_hash(row):
                raise ValueError(f'Source changed: {record_id}')
            candidate = copy.deepcopy(row)
            candidate['translations'] = batch['translations'][str(record_id)]
            if record_id in results and candidate != results[record_id]:
                raise ValueError(f'Conflicting translation preserved: {record_id}')
            results[record_id] = candidate
    subset = {'talks': [results[r['id']] for r in source['talks'] if r['id'] in results]}
    report = check({'talks': [r for r in source['talks'] if r['id'] in results]}, subset, exceptions)
    report['new_records'] = len(results) - len(ids)
    return subset, report


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=Path)
    parser.add_argument('completed', type=Path)
    parser.add_argument('batch_directory', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    read = lambda p: json.loads(p.read_text(encoding='utf-8'))
    exceptions = {r['id']: r for r in read(Path('data/talks/validation-exceptions.json'))}
    result, report = merge(read(args.source), read(args.completed),
                           [read(p) for p in sorted(args.batch_directory.glob('batch-*.json'))], exceptions)
    temporary = args.output.with_suffix('.tmp')
    temporary.write_text(json.dumps(result, ensure_ascii=False, indent=2)+'\n', encoding='utf-8')
    temporary.replace(args.output)
    print(json.dumps(report))
