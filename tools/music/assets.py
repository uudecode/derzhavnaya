"""Create lossless browser previews; optionally upload immutable objects.

Run on app-00 with source.json on stdin. No source files are changed. ZIP
members are read in memory, never extracted onto the filesystem.
"""
import base64,hashlib,io,json,mimetypes,re,subprocess,sys,zipfile
from pathlib import Path
from urllib.parse import quote
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError
from PIL import Image,ImageOps,ImageSequence

ROOT=Path('/mnt/BIG/apps/derzhavnaya.spb.ru/data').resolve()
BASE='https://media.derzhavnaya.spb.ru/'
def natural(value):return [int(v) if v.isdigit() else v.lower() for v in re.split(r'(\d+)',value)]

def build(source,put):
    result={}
    # Check the whole input before the first write.
    for name,meta in source['assets'].items():
        p=(ROOT/name).resolve()
        assert p.is_relative_to(ROOT) and p.is_file(),name
        raw=p.read_bytes()
        assert len(raw)==meta['size'] and hashlib.sha256(raw).hexdigest()==meta['sha256'],name
    for name,meta in sorted(source['assets'].items()):
        raw=(ROOT/name).read_bytes();suffix=Path(name).suffix.lower()
        key='library/'+meta['sha256']+suffix
        content_type=mimetypes.guess_type(name)[0] or 'application/octet-stream'
        put(key,raw,content_type,Path(name).name)
        item={'source_path':name,'sha256':meta['sha256'],'size':len(raw),'url':BASE+key,'format':suffix[1:].upper(),'pages':[],'midi':[],'excluded_frames':[]}
        members=[]
        if suffix=='.zip':
            with zipfile.ZipFile(io.BytesIO(raw)) as archive:
                infos=[i for i in archive.infolist() if not i.is_dir()]
                assert len(infos)<=100 and sum(i.file_size for i in infos)<128*1024*1024,name
                for info in sorted(infos,key=lambda x:natural(x.filename)):
                    assert info.file_size<32*1024*1024
                    members.append((info.filename,archive.read(info)))
        elif suffix in ('.tif','.tiff','.jpg','.jpeg','.png','.gif'):
            members=[(Path(name).name,raw)]
        for member,data in members:
            ext=Path(member).suffix.lower()
            if ext in ('.mid','.midi'):
                digest=hashlib.sha256(data).hexdigest();key='library/'+digest+'.mid'
                put(key,data,'audio/midi',Path(member).name)
                item['midi'].append({'url':BASE+key,'size':len(data)})
                continue
            assert ext in ('.tif','.tiff','.jpg','.jpeg','.png','.gif'),(name,member)
            with Image.open(io.BytesIO(data)) as image:
                assert getattr(image,'n_frames',1)<=100
                for frame_number,frame in enumerate(ImageSequence.Iterator(image)):
                    tags=getattr(frame,'tag_v2',{})
                    # TIFF NewSubfileType bit 0 denotes a reduced-resolution
                    # image, bit 2 a transparency mask; neither is a score page.
                    if tags.get(254,0)&5 or tags.get(255,0)==2:
                        item['excluded_frames'].append({'member':member,'frame':frame_number,'reason':'TIFF reduced image or mask'})
                        continue
                    frame=ImageOps.exif_transpose(frame).copy()
                    if frame.mode not in ('1','L','RGB','RGBA'):frame=frame.convert('RGB')
                    output=io.BytesIO();frame.save(output,format='PNG',optimize=True)
                    encoded=output.getvalue();digest=hashlib.sha256(encoded).hexdigest();key='library/'+digest+'.png'
                    put(key,encoded,'image/png','score.png')
                    item['pages'].append({'url':BASE+key,'width':frame.width,'height':frame.height,'sha256':digest,'size':len(encoded),'member':member})
        result[name]=item
    return result

def main():
    source=json.load(sys.stdin);apply='--apply' in sys.argv
    def kube(kind,name):return json.loads(subprocess.check_output(['kubectl','-n','derzhavnaya','get',kind,name,'-o','json']))['data']
    secret=kube('secret','derzhavnaya-secret');config=kube('configmap','derzhavnaya-config')
    s3=boto3.client('s3',endpoint_url='https://s3.trak.spb.ru',region_name=config['AWS_REGION'],aws_access_key_id=base64.b64decode(secret['AWS_ACCESS_KEY_ID']).decode(),aws_secret_access_key=base64.b64decode(secret['AWS_SECRET_ACCESS_KEY']).decode(),config=Config(signature_version='s3v4',s3={'addressing_style':'path'}))
    counts={};seen=set()
    def put(key,raw,mime,name):
        if key in seen:return
        seen.add(key);digest=hashlib.sha256(raw).hexdigest()
        try:head=s3.head_object(Bucket=config['MEDIA_BUCKET'],Key=key)
        except ClientError as error:
            if error.response['Error']['Code'] not in ('404','NotFound','NoSuchKey'):raise
            head=None
        if head:
            assert head['ContentLength']==len(raw),key
            if head.get('Metadata',{}).get('sha256')!=digest:
                body=s3.get_object(Bucket=config['MEDIA_BUCKET'],Key=key)['Body']
                try:assert hashlib.sha256(body.read()).hexdigest()==digest,key
                finally:body.close()
            state='verified'
        elif not apply:state='missing'
        else:
            disposition='inline' if mime.startswith('image/') else "attachment; filename*=UTF-8''"+quote(name)
            s3.put_object(Bucket=config['MEDIA_BUCKET'],Key=key,Body=raw,ContentType=mime,ContentDisposition=disposition,CacheControl='public, max-age=31536000, immutable',Metadata={'sha256':digest},IfNoneMatch='*')
            body=s3.get_object(Bucket=config['MEDIA_BUCKET'],Key=key)['Body']
            try:assert hashlib.sha256(body.read()).hexdigest()==digest
            finally:body.close()
            state='uploaded'
        counts[state]=counts.get(state,0)+1
    assets=build(source,put)
    print(json.dumps({'assets':assets,'counts':counts,'source_sha256':hashlib.sha256(json.dumps(source,sort_keys=True).encode()).hexdigest()},ensure_ascii=False))

if __name__=='__main__':main()
