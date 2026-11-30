"""Read public news from PostgreSQL through app-00. Never reads or exports credentials."""
import argparse
import json
import subprocess
from pathlib import Path

REMOTE = '''import json,subprocess
cluster=json.loads(subprocess.check_output(['kubectl','-n','infrastructure','get','cluster','athathoth-pg','-o','json'],text=True))
query="SELECT coalesce(json_agg(t ORDER BY id),'[]'::json) FROM public.hram_news t"
raw=subprocess.check_output(['kubectl','-n','infrastructure','exec',cluster['status']['currentPrimary'],'--','psql','-X','-A','-t','-U','postgres','-d','derzhavnaya','-c',query],text=True)
print(json.dumps({'version':1,'news':json.loads(raw)}))
'''

if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--ssh', default='root@app-00')
    args = parser.parse_args()
    result = subprocess.run(['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=15', args.ssh, 'python3', '-'], input=REMOTE, capture_output=True, text=True, encoding='utf-8', timeout=60, check=True)
    data = json.loads(result.stdout)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(data, ensure_ascii=False, indent=2)+'\n', encoding='utf-8')
    print(f'Exported {len(data["news"])} news records to {args.output}')
