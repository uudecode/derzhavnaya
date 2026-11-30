"""Independent content audit: tokenize the raw source stream, never discard <head>.

This intentionally does not import prepare.py or use its parser/cleanup helpers.
Only title/script/style payloads are non-content. Whitespace and markup layout
may change, but every source word and number must survive, with multiplicity.
"""
import argparse
import json
import re
from collections import Counter
from html.parser import HTMLParser
from pathlib import Path

SYMBOL = str.maketrans('ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz',
                      'ΑΒΧΔΕΦΓΗΙϑΚΛΜΝΟΠΘΡΣΤΥςΩΞΨΖαβχδεφγηιϕκλμνοπθρστυϖωξψζ')
# These exact source files contain only JS navigation buttons and a noscript
# "JavaScript disabled" label, no book prose. Replaced by plain chapter links.
NAVIGATION_SOURCES = {
    'lib/knigi/vlahos-raj-i-ad/Main-Go.htm': 'f74f0bc0312f32f35f646d05a8c536991f9d8561fb13baad92bafa716285d136',
    'lib/sv-ot/feozan-krest/Main-Go.htm': 'c49112204a5f20d9ecd04ef24509ea290f0acb889ee07e0f4cce0a5785d1c415',
}


class SourceText(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.parts, self.stack = [], []
        self.skip = None

    def handle_starttag(self, tag, attrs):
        if tag in ('script', 'style', 'title'):
            self.skip = tag
        attrs = dict(attrs)
        family = re.search(r'font-family\s*:\s*([^;]+)', attrs.get('style', ''), re.I)
        family = family[1] if family else attrs.get('face', '')
        symbol = family.strip(' \"\'').lower() == 'symbol' if family else (self.stack[-1][1] if self.stack else False)
        if tag not in ('br', 'hr', 'img', 'meta', 'link', 'input', 'wbr', 'area', 'base', 'embed', 'param', 'source'):
            self.stack.append((tag, symbol))
        if tag in ('p', 'div', 'li', 'dt', 'dd', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'br', 'td', 'th'):
            self.parts.append(' ')

    def handle_endtag(self, tag):
        if self.skip == tag:
            self.skip = None
        for i in range(len(self.stack)-1, -1, -1):
            if self.stack[i][0] == tag:
                del self.stack[i:]
                break
        if tag in ('p', 'div', 'li', 'dt', 'dd', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'td', 'th'):
            self.parts.append(' ')

    def handle_data(self, value):
        if not self.skip:
            self.parts.append(value.translate(SYMBOL) if self.stack and self.stack[-1][1] else value)


def tokens(html):
    scanner = SourceText()
    scanner.feed(html)
    scanner.close()
    return re.findall(r'\w+', ''.join(scanner.parts))


def words(html):
    return Counter(tokens(html))


def audit(snapshot, catalogue):
    docs = {d['source_path']: d for d in catalogue['documents']}
    if set(docs) != set(snapshot['pages']):
        raise ValueError('source/document set mismatch')
    failures, total, navigation = [], 0, []
    for path, source in snapshot['pages'].items():
        source_tokens = tokens(source['html'])
        imported_tokens = tokens(docs[path]['body'])
        expected, actual = Counter(source_tokens), Counter(imported_tokens)
        if path in NAVIGATION_SOURCES:
            if source['sha256'] != NAVIGATION_SOURCES[path]:
                raise ValueError('review changed navigation source: ' + path)
            navigation.append(path)
            expected = Counter()
            source_tokens = []
        missing, added = expected-actual, actual-expected
        remaining = iter(imported_tokens)
        ordered = all(any(word == candidate for candidate in remaining) for word in source_tokens)
        total += sum(expected.values())
        if missing or not actual or not ordered:
            failures.append({'path': path, 'source_words': sum(expected.values()), 'imported_words': sum(actual.values()), 'word_order_preserved': ordered, 'missing': dict(missing), 'added': dict(added)})
    return {'documents': len(docs), 'source_words': total, 'rebuilt_navigation': navigation, 'failures': failures}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('snapshot', type=Path)
    parser.add_argument('catalogue', type=Path)
    parser.add_argument('--report', type=Path)
    args = parser.parse_args()
    result = audit(json.loads(args.snapshot.read_text(encoding='utf-8-sig')), json.loads(args.catalogue.read_text(encoding='utf-8')))
    if args.report:
        args.report.write_text(json.dumps(result, ensure_ascii=False, indent=2), encoding='utf-8')
    print(json.dumps({'documents': result['documents'], 'source_words': result['source_words'], 'failed_documents': len(result['failures'])}))
    raise SystemExit(bool(result['failures']))
