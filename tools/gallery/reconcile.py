"""Read-only image matching; run on the machine holding the legacy files.

Reads the extraction manifest on stdin; writes verified replacements and asset
metadata on stdout. Never changes source files or uploads anything.
"""
import hashlib
import json
import re
import sys
from pathlib import Path
from PIL import Image, ImageChops, ImageStat


def reconcile(manifest, root):
    corrections, assets = {}, {}
    for issue in manifest['issues']:
        if issue['kind'] not in ('original_missing_using_thumbnail', 'ambiguous_original_using_thumbnail'):
            continue
        thumb = root / issue['thumbnail']
        if not thumb.is_file():
            continue
        stem = re.sub(r'(?i)([_-](small|min|thumb))+$', '', thumb.stem.rstrip('.'))
        candidates = [thumb.with_name(stem+thumb.suffix), root / issue['original']]
        with Image.open(thumb) as image:
            ratio = image.width / image.height
            small = image.convert('RGB').resize((64, 64))
        matches = []
        for candidate in set(candidates):
            if candidate == thumb or not candidate.is_file() or not candidate.resolve().is_relative_to(root):
                continue
            with Image.open(candidate) as image:
                if abs(image.width/image.height-ratio)/ratio > .04:
                    continue
                diff = sum(ImageStat.Stat(ImageChops.difference(small, image.convert('RGB').resize((64,64)))).mean)/3
                if diff < 7.5:
                    matches.append((diff, candidate, image.size))
        if matches:
            diff, path, (width,height) = min(matches)
            rel = path.relative_to(root).as_posix()
            raw = path.read_bytes()
            assets[rel] = {'sha256':hashlib.sha256(raw).hexdigest(),'size':len(raw),'width':width,'height':height}
            corrections[issue['page']+':'+str(issue['index'])] = {'original':rel,'pixel_error':round(diff,3)}
    return {'corrections':corrections,'assets':assets}


if __name__ == '__main__':
    print(json.dumps(reconcile(json.load(sys.stdin),Path(sys.argv[1]).resolve()),ensure_ascii=False))
