"""Read the old thoughts page, including its omitted </li> and </dt> tags."""
import re
from html import escape
from html.parser import HTMLParser


class ThoughtsParser(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.topics = []
        self.mode, self.parts, self.author = '', [], ''
        self.group = 0

    def finish(self):
        value = ''.join(self.parts).strip()
        if self.mode == 'topic' and value:
            self.topics.append({'title': re.sub(r'\s+', ' ', value), 'quotes': []})
        elif self.mode == 'author':
            self.author = re.sub(r'\s+', ' ', value).rstrip(':').strip()
        elif self.mode == 'quote' and value:
            if not self.topics or not self.author:
                raise ValueError('quote without topic/author')
            self.topics[-1]['quotes'].append({'author': self.author, 'html': value, 'group': self.group})
        self.mode, self.parts = '', []

    def handle_starttag(self, tag, attrs):
        if tag in ('h2', 'dt', 'li', 'dl'):
            self.finish()
            self.mode = {'h2': 'topic', 'dt': 'author', 'li': 'quote'}.get(tag, '')
            if tag == 'dt':
                self.group += 1
        elif self.mode == 'quote' and tag in ('b', 'i', 'strong', 'em', 'br'):
            self.parts.append('<' + tag + '>')

    def handle_endtag(self, tag):
        if tag in ('h2', 'dt', 'li', 'dl'):
            self.finish()
        elif self.mode == 'quote' and tag in ('b', 'i', 'strong', 'em'):
            self.parts.append('</' + tag + '>')

    def handle_data(self, value):
        if self.mode:
            self.parts.append(escape(value) if self.mode == 'quote' else value)


def extract(source):
    parser = ThoughtsParser()
    parser.feed(source)
    parser.finish()
    # Every list item is a quotation on this source page. Fail on silent loss.
    if sum(len(t['quotes']) for t in parser.topics) != len(re.findall(r'<li(?:\s|>)', source, re.I)):
        raise ValueError('thoughts quote count mismatch')
    for i, topic in enumerate(parser.topics, 1):
        topic['anchor'] = 'topic-' + str(i)
        body = []
        author = None
        group = None
        for quote in topic['quotes']:
            if group != quote['group']:
                if author is not None:
                    body.append('</ul>')
                author = quote['author']
                group = quote['group']
                body.append('<p><strong>' + escape(author) + '</strong></p><ul>')
            body.append('<li>' + quote['html'] + '</li>')
        if author is not None:
            body.append('</ul>')
        topic['body'] = ''.join(body)
    return parser.topics


def article(topics):
    return '<h1>МУДРЫЕ МЫСЛИ</h1><p>Изречения Святых Отцов, подвижников благочестия и веры, мыслителей на разные темы.</p>' + ''.join(
        '<h2 id="' + t['anchor'] + '">' + escape(t['title']) + '</h2>' + t['body'] for t in topics)
