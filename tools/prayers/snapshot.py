"""Read public prayer source files on app-00; never writes files or databases."""
import hashlib
import json
from pathlib import Path
from urllib.request import urlopen

ROOT = Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data/pray_for')


def decode(raw):
    try:
        return raw.decode('utf-8'), 'utf-8'
    except UnicodeDecodeError:
        return raw.decode('cp1251'), 'windows-1251'


def snapshot():
    files = []
    for name in ('index.html', 'o_zdravii.txt', 'o_upokoenii.txt'):
        raw = (ROOT / name).read_bytes()
        text, encoding = decode(raw)
        files.append({'path': 'pray_for/' + name, 'sha256': hashlib.sha256(raw).hexdigest(), 'encoding': encoding, 'text': text})
    url = 'https://derzhavnaya.spb.ru/pray_for/'
    with urlopen(url, timeout=30) as response:
        live, _ = decode(response.read())
    for f in files[1:]:
        if not all(line.strip() in live for line in f['text'].splitlines() if line.strip()):
            raise ValueError('Public page differs from source: ' + f['path'])
    return {'source_url': url, 'files': files}


if __name__ == '__main__':
    print(json.dumps(snapshot(), ensure_ascii=False, indent=2))
