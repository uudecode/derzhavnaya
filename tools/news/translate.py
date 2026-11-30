"""Translate the public news archive through the existing LiteLLM draft/review bridge.

Resumable, offline only: never modifies the database. Credentials remain on app-00.
"""
import argparse
import json
import sys
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from tools.gallery import translate as bridge


def units(catalogue):
    unique = {}
    for row in catalogue['news']:
        source = row['news']
        if not source.strip():
            continue
        key = bridge.uid(source, 'html')
        item = unique.setdefault(key, {'id': key, 'source': source, 'format': 'html', 'contexts': []})
        if len(item['contexts']) < 3:
            item['contexts'].append(f"Published {row['data']}; section: {row['chapter']}")
    return list(unique.values())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('output', type=Path)
    parser.add_argument('--cache', type=Path, default=Path('.temp/news/translations'))
    parser.add_argument('--ssh', default='root@app-00')
    parser.add_argument('--url', default='https://litellm.homenet.trak.spb.ru')
    parser.add_argument('--namespace', default='ai-suite')
    parser.add_argument('--secret', default='ai-suite-secrets')
    parser.add_argument('--field', default='LITELLM_MASTER_KEY')
    parser.add_argument('--model', default='gpt-6.2-sol')
    parser.add_argument('--reviewer', default='gpt-6.2-astra')
    parser.add_argument('--workers', type=int, default=4)
    parser.add_argument('--limit', type=int)
    parser.add_argument('--plan', action='store_true')
    args = parser.parse_args()
    catalogue = json.loads(args.catalogue.read_text(encoding='utf-8-sig'))
    items = units(catalogue)
    groups = list(bridge.batches(items))
    print(f'{len(items)} unique news texts, {sum(len(i["source"]) for i in items)} characters, {len(groups)} batches', flush=True)
    if args.plan:
        return
    bridge.RULES = bridge.RULES.replace('historical photo archive', 'historical news archive') + '\nThese are dated announcements, not current events. Preserve their original temporal perspective, including "today", "tomorrow", anniversaries and historical claims. Do not update or fact-correct dates/ages. Publication date is context only; never insert it into the translation. Keep names of books, icons, saints and places accurate. Translate site maintenance notices as well as church announcements. Preserve even obsolete HTML tags and all attribute values; presentation cleanup happens separately.\n'
    args.cache.mkdir(parents=True, exist_ok=True)
    (args.cache / 'source-units.json').write_text(json.dumps(items, ensure_ascii=False, indent=2), encoding='utf-8')
    translated = {}
    failures = []
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = {pool.submit(bridge.process_batch, args, n, group): n for n, group in enumerate(groups[:args.limit])}
        for future in as_completed(futures):
            try:
                for row in future.result():
                    translated[row['id']] = row
            except Exception as error:
                failures.append((futures[future], str(error)))
                print(f'Batch {futures[future]} failed: {error}', flush=True)
    if failures:
        raise RuntimeError(f'Incomplete archive: {failures}')
    if args.limit and args.limit < len(groups):
        print('Preview complete; output not written.')
        return
    for row in catalogue['news']:
        row['translations'] = {lang: translated[bridge.uid(row['news'], 'html')][lang] if row['news'].strip() else '' for lang in ('en', 'fr')}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(catalogue, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
    calls = [json.loads(path.read_text(encoding='utf-8')) for path in args.cache.glob('*.json') if path.name != 'source-units.json' and 'signature' in json.loads(path.read_text(encoding='utf-8'))]
    report = {'news': len(catalogue['news']), 'unique_source_texts': len(items), 'batches': len(groups), 'api_responses': len(calls), 'reported_cost_usd': sum(float(c.get('cost') or 0) for c in calls), 'unresolved_automated_findings': 0, 'draft_model': args.model, 'review_model': args.reviewer}
    args.output.with_name('translation-report.json').write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
    print(json.dumps(report), flush=True)


if __name__ == '__main__':
    main()
