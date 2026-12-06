"""Translate the public talks archive through the existing LiteLLM draft/review bridge.

Resumable, offline only: never modifies the database. Credentials remain on app-00.
"""
import argparse
import collections
import json
import re
import html
import sys
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from tools.gallery import translate as bridge

BASE_VALIDATE = bridge.validate


def validate_translations(items, rows, exceptions):
    findings = BASE_VALIDATE(items, rows)
    source = {item['id']: item for item in items}
    targets = {row['id']: row for row in rows}
    for finding in findings:
        rule = exceptions.get(finding['id'])
        item = source[finding['id']]
        if not rule or rule['source_hash'] != bridge.uid(item['source'], item['format']):
            continue
        text = html.unescape(' '.join(bridge.Markup(targets[finding['id']][finding['lang']]).text))
        words = set(re.findall(r'[А-Яа-яЁё]{2,}', text))
        allowed = set(rule.get('allowed_cyrillic', []))
        if words <= allowed and all(word in html.unescape(item['source']) for word in words):
            finding['issues'] = [issue for issue in finding['issues'] if issue != 'Russian text remains']
        if rule.get('localized_attributes'):
            expected_tags = []
            for tag in bridge.Markup(item['source']).tags:
                if len(tag) > 2:
                    attrs = [(key, rule['localized_attributes'][key][finding['lang']] if key in rule['localized_attributes'] else value)
                             for key, value in tag[2]]
                    tag = (tag[0], tag[1], attrs)
                expected_tags.append(tag)
            if expected_tags == bridge.Markup(targets[finding['id']][finding['lang']]).tags:
                finding['issues'] = [issue for issue in finding['issues'] if issue != 'HTML structure changed']
        if rule.get('ignored_source_digits'):
            source_text = html.unescape(' '.join(bridge.Markup(item['source']).text))
            digits = collections.Counter(re.findall(r'\d+', source_text))
            for digit in rule['ignored_source_digits']:
                if digits[digit] <= 0:
                    raise ValueError('Invalid numeric exception')
                digits[digit] -= 1
            if +digits == collections.Counter(re.findall(r'\d+', text)):
                finding['issues'] = [issue for issue in finding['issues'] if issue != 'numeric literals changed']
    return [finding for finding in findings if finding['issues']]



def process_batch(args, number, items, exceptions):
    # Keep request signatures stable when a manually reviewed validation
    # exception is added. Exceptions affect acceptance, never the API drafts.
    stem = args.cache / f'{number:03d}'
    draft = bridge.call(args, args.model, bridge.RULES, {'items': items}, stem.with_suffix('.draft.json'))
    draft_findings = BASE_VALIDATE(items, draft)
    review_prompt = bridge.RULES + "\nYou are the independent bilingual editor. Compare EVERY supplied draft against its Russian source. Repair omissions, added facts, wrong names or ranks, lost negations, date/number errors, awkward English/French and terminology. Return the complete corrected EN and FR translations for EVERY item, retaining correct drafts. Automated findings are hints to investigate, not instructions to blindly rewrite facts."
    review = bridge.call(args, args.reviewer, review_prompt, {'items': items, 'drafts': draft, 'automated_findings': draft_findings}, stem.with_suffix('.review.json'))
    findings = BASE_VALIDATE(items, review)
    if findings:
        review = bridge.call(args, args.reviewer, review_prompt, {'items': items, 'drafts': review, 'automated_findings': findings}, stem.with_suffix('.repair.json'))
    findings = validate_translations(items, review, exceptions)
    if findings:
        stem.with_suffix('.findings.json').write_text(json.dumps(findings, indent=2), encoding='utf-8')
        raise ValueError(f'batch {number}: unresolved validation findings; inspect cache')
    print(f'Batch {number}: {len(items)} source texts translated and reviewed', flush=True)
    return review


def units(catalogue):
    result = []
    for row in catalogue['talks']:
        for field in ('name', 'question', 'answer'):
            source = row[field]
            if not source.strip():
                continue
            kind = 'text' if field == 'name' else 'html'
            result.append({'id': f"{row['id']}:{field}", 'source': source, 'format': kind,
                'contexts': [f"Public parish correspondence, record {row['id']}, field {field}. "
                + ('Transliterate the correspondent name; do not replace it with an English/French equivalent.' if field == 'name' else
                   ('Priest answer for context only: ' + row['answer'] if field == 'question' else 'Question for context only: ' + row['question']))]})
    return result


def batches(items):
    # Keep each question, answer and correspondent together, even at a boundary.
    group, size, record = [], 0, None
    for item in items:
        current = item['id'].split(':')[0]
        if group and current != record and size >= 5000:
            yield group
            group, size = [], 0
        group.append(item)
        size += len(item['source'])
        record = current
    if group:
        yield group


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('output', type=Path)
    parser.add_argument('--cache', type=Path, default=Path('.temp/talks/translations'))
    parser.add_argument('--ssh', default='root@app-00')
    parser.add_argument('--url', default='https://litellm.homenet.trak.spb.ru')
    parser.add_argument('--namespace', default='ai-suite')
    parser.add_argument('--secret', default='ai-suite-secrets')
    parser.add_argument('--field', default='LITELLM_MASTER_KEY')
    parser.add_argument('--model', default='gpt-6.2-sol')
    parser.add_argument('--reviewer', default='gpt-6.2-astra')
    parser.add_argument('--workers', type=int, default=4)
    parser.add_argument('--limit', type=int)
    parser.add_argument('--start-batch', type=int, default=0)
    parser.add_argument('--end-batch', type=int)
    parser.add_argument('--plan', action='store_true')
    args = parser.parse_args()
    catalogue = json.loads(args.catalogue.read_text(encoding='utf-8-sig'))
    items = units(catalogue)
    groups = list(batches(items))
    print(f'{len(items)} nonempty source fields, {sum(len(i["source"]) for i in items)} characters, {len(groups)} batches', flush=True)
    if args.plan:
        return
    bridge.RULES = bridge.RULES.replace('historical photo archive', 'archive of questions to an Orthodox priest and his replies') + """
Translate both the parishioner's question and the priest's answer in full. Preserve who says what, negations, uncertainty, pastoral tone, distinctions between advice and obligation, and the scope of each claim. Never improve, correct, censor, expand or medically/theologically reinterpret the advice. A translation is not your own advice. Do not add disclaimers or commentary. Preserve quoted Scripture and references, prayer names and doctrinal terminology accurately. Keep historical and personal circumstances as stated. Retain informal tone where present, while making misspellings readable. The companion question/answer is CONTEXT ONLY; never append it to the field being translated. Names should be consistently transliterated in Latin letters, with no invented surnames or expansion of initials. For French use Orthodox terminology (confession, communion, père spirituel, etc.) rather than assuming Roman Catholic practice.
"""
    exceptions = {row['id']: row for row in json.loads(Path('data/talks/validation-exceptions.json').read_text(encoding='utf-8'))}

    args.cache.mkdir(parents=True, exist_ok=True)
    (args.cache / 'source-units.json').write_text(json.dumps(items, ensure_ascii=False, indent=2), encoding='utf-8')
    translated = {}
    failures = []
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = {pool.submit(process_batch, args, n, group, exceptions): n for n, group in enumerate(groups[:args.limit]) if n >= args.start_batch and (args.end_batch is None or n < args.end_batch)}
        for future in as_completed(futures):
            if future.cancelled():
                continue
            try:
                for row in future.result():
                    translated[row['id']] = row
            except Exception as error:
                failures.append((futures[future], str(error)))
                print(f'Batch {futures[future]} failed: {error}', flush=True)
                if any(term in str(error).lower() for term in ('no credits remaining', 'insufficient_quota')):
                    for pending in futures:
                        pending.cancel()
                    print('Provider credits exhausted; queued requests cancelled. Completed work remains cached.', flush=True)
    if failures:
        raise RuntimeError(f'Incomplete archive: {failures}')
    if (args.limit and args.limit < len(groups)) or args.start_batch or (args.end_batch is not None and args.end_batch < len(groups)):
        print('Preview complete; output not written.')
        return
    for row in catalogue['talks']:
        row['translations'] = {lang: {field: translated[f"{row['id']}:{field}"][lang] if row[field].strip() else ''
            for field in ('name', 'question', 'answer')} for lang in ('en', 'fr')}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(catalogue, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
    calls = [json.loads(path.read_text(encoding='utf-8')) for path in args.cache.glob('*.json') if path.name != 'source-units.json' and 'signature' in json.loads(path.read_text(encoding='utf-8'))]
    report = {'talks': len(catalogue['talks']), 'source_fields': len(items), 'reviewed_exceptions': len(exceptions), 'languages': ['en', 'fr'], 'batches': len(groups), 'api_responses': len(calls), 'reported_cost_usd': sum(float(c.get('cost') or 0) for c in calls), 'unresolved_automated_findings': 0, 'draft_model': args.model, 'review_model': args.reviewer}
    args.output.with_name('translation-report.json').write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
    print(json.dumps(report), flush=True)


if __name__ == '__main__':
    main()
