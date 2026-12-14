"""Upload immutable library objects from the legacy site to S3.

Runs on app-00, reads a validated manifest on stdin. Uses the site's existing
Kubernetes credentials in memory. Default is verification only; --apply uploads
missing objects. Existing objects must have the expected SHA-256 and size.
"""
import base64
import hashlib
import json
import mimetypes
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import quote

import boto3
from botocore.config import Config
from botocore.exceptions import ClientError


def upload(manifest, root, apply=False):
    def kubedata(kind,name):
        return json.loads(subprocess.check_output(['kubectl','-n','derzhavnaya','get',kind,name,'-o','json'],text=True))['data']
    secrets=kubedata('secret','derzhavnaya-secret')
    config=kubedata('configmap','derzhavnaya-config')
    s3=boto3.client('s3',endpoint_url='https://s3.trak.spb.ru',region_name=config['AWS_REGION'],
        aws_access_key_id=base64.b64decode(secrets['AWS_ACCESS_KEY_ID']).decode(),
        aws_secret_access_key=base64.b64decode(secrets['AWS_SECRET_ACCESS_KEY']).decode(),
        config=Config(signature_version='s3v4',s3={'addressing_style':'path'},max_pool_connections=8))
    bucket=config['MEDIA_BUCKET']
    root=root.resolve()
    # Validate every local file before the first upload.
    for a in manifest['assets']:
        path=(root/a['source_path']).resolve()
        if not path.is_relative_to(root) or not path.is_file():
            raise ValueError('source file missing or outside root')
        data=path.read_bytes()
        if len(data)!=a['size'] or hashlib.sha256(data).hexdigest()!=a['sha256']:
            raise ValueError('source file changed: '+a['source_path'])
        if a['object_key']!='library/'+a['sha256']+path.suffix.lower():
            raise ValueError('invalid immutable object key')
    def one(a):
        try:
            head=s3.head_object(Bucket=bucket,Key=a['object_key'])
        except ClientError as error:
            if error.response['Error']['Code'] not in ('404','NoSuchKey','NotFound'):
                raise
            head=None
        if head:
            metadata={k.lower():v for k,v in head.get('Metadata',{}).items()}
            if head['ContentLength']!=a['size'] or metadata.get('sha256')!=a['sha256']:
                raise ValueError('existing object conflict: '+a['object_key'])
            return 'verified'
        if not apply:
            return 'missing'
        data=(root/a['source_path']).read_bytes()
        if hashlib.sha256(data).hexdigest()!=a['sha256']:
            raise ValueError('source changed during upload')
        s3.put_object(Bucket=bucket,Key=a['object_key'],Body=data,
            ContentType=mimetypes.guess_type(a['source_path'])[0] or 'application/octet-stream',
            ContentDisposition=('inline' if (mimetypes.guess_type(a['source_path'])[0] or '').startswith(('image/', 'audio/', 'video/')) else "attachment; filename*=UTF-8''" + quote(Path(a['source_path']).name)),
            CacheControl='public, max-age=31536000, immutable',Metadata={'sha256':a['sha256']},
            IfNoneMatch='*')
        # Verify the stored bytes, not only metadata supplied in the PUT.
        response=s3.get_object(Bucket=bucket,Key=a['object_key'])
        body=response['Body']
        try: digest=hashlib.sha256(body.read()).hexdigest()
        finally: body.close()
        if digest!=a['sha256']:
            raise ValueError('uploaded object checksum mismatch')
        return 'uploaded'
    counts={}
    with ThreadPoolExecutor(max_workers=6) as pool:
        for status in pool.map(one,manifest['assets']):
            counts[status]=counts.get(status,0)+1
    return {'bucket':bucket,'counts':counts,'bytes':sum(a['size'] for a in manifest['assets'])}


if __name__=='__main__':
    print(json.dumps(upload(json.load(sys.stdin),Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data'),'--apply' in sys.argv)))
