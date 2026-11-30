"""Merge verified image repairs and existing translations into a gallery manifest.

python tools/gallery/prepare.py snapshot.json corrections.json existing.json catalogue.json
existing.json contains categories/translations exported from the database.
"""
import json
import sys
from pathlib import Path
from extract import extract
from build_import import validate


def prepare(snapshot, corrections, existing):
    snapshot['assets'].update(corrections['assets'])
    snapshot['repairs']=corrections['corrections']
    result=extract(snapshot)
    for c in result['categories']:
        for t in existing['translations']:
            if t['category_id']==c['existing_id']:
                c['translations'][t['locale']]={k:t[k] for k in ('title','slug','description')}
                c['translations'][t['locale']]['description']=t['description'].replace('href="/svytany_derzhavnaya_history.html"','href="https://derzhavnaya.spb.ru/svytany_derzhavnaya_history.html"')
    result['issues'] += [{'kind':'navigation_link_repaired','old_path':a,'path':b} for a,b in snapshot.get('aliases',{}).items()]
    validate(result)
    return result


if __name__=='__main__':
    inputs=[json.loads(Path(p).read_text(encoding='utf-8-sig')) for p in sys.argv[1:4]]
    result=prepare(*inputs)
    Path(sys.argv[4]).write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
    print(f"{len(result['categories'])} albums, {sum(len(c['photos']) for c in result['categories'])} photos, {len(result['assets'])} files")
