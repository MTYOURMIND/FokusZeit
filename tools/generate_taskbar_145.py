"""FokusZeit v1.4.5: pixel-aligned taskbar icons at 16-40px.

Windows desktop keeps the existing high-resolution 48/64/128/256px layers.
Small clock silhouettes are raster-drawn at native target resolution instead
of resizing a detailed 256px asset (the previously blurry taskbar result).

Resource blobs retain their previous lengths so the checked-in Go COFF syso
resource tables and relocations are unchanged. The additional PNG chunks are
valid PNG ancillary metadata; the actual rendered pixels are never padded.
"""
from pathlib import Path
from io import BytesIO
import struct
import zlib
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / 'assets'
WEB = ROOT / 'web'
SIZES = (16, 20, 24, 32, 40, 48, 64, 128, 256)
ICO = ASSETS / 'app.ico'


def layers(ico):
    assert ico[:6] == b'\0\0\1\0\x09\0'
    for i,size in enumerate(SIZES):
        w,h,_,_,_,_,n,off=struct.unpack_from('<BBBBHHII',ico,6+16*i)
        assert (w or 256,h or 256) == (size,size)
        yield n,ico[off:off+n]


def small_png(s):
    im=Image.new('RGBA',(s,s),(0,0,0,0))
    d=ImageDraw.Draw(im)
    bg='#246b55'
    d.rounded_rectangle((0,0,s-1,s-1),radius=max(3,int(round(s*.215))),fill=bg)
    x1,y1=int(round(s*.19)),int(round(s*.31))
    x2,y2=s-1-x1,int(round(s*.89))
    # Crisp, hand-tuned strokes sized in *physical* pixels, not scaled images.
    weight=max(2,int(round(s*.095)))
    d.ellipse((x1,y1,x2,y2),outline='white',width=weight)
    mid=(x1+x2)//2
    cy=(y1+y2)//2
    hand=max(1,int(round(s*.08)))
    d.line((mid,cy,mid,cy-max(2,int(round(s*.18)))),fill='white',width=hand)
    d.line((mid,cy,mid+max(2,int(round(s*.19))),cy),fill='white',width=hand)
    # One crisp crown and centered stem, no 1px secondary decorations.
    crown_w=max(4,int(round(s*.28)))
    crown_h=max(2,int(round(s*.10)))
    crown_top=max(1,int(round(s*.10)))
    d.rectangle((mid-crown_w//2,crown_top,mid+(crown_w-1)//2,crown_top+crown_h-1),fill='white')
    d.rectangle((mid-max(0,hand//2),crown_top+crown_h,mid+max(0,hand//2),y1),fill='white')
    buff=BytesIO()
    im.save(buff,format='PNG',optimize=True)
    return buff.getvalue()


def pad_png(png,target):
    # Unknown ancillary PNG chunk keeps legacy COFF object size intact.
    if len(png)+12>target:
        raise ValueError(f'Icon PNG too large for {target}B resource: {len(png)}')
    at=png.rfind(b'IEND')-4
    assert at>=0 and png[at:at+8]==b'\0\0\0\0IEND'
    length=target-len(png)-12
    k=b'npAd'; payload=b'\0'*length
    new_chunk=struct.pack('>I',length)+k+payload+struct.pack('>I',zlib.crc32(k+payload)&0xffffffff)
    result=png[:at]+new_chunk+png[at:]
    assert len(result)==target
    return result


def regenerate():
    before=ICO.read_bytes()
    old=list(layers(before))
    new=[]
    for s,(old_n,old_bytes) in zip(SIZES,old):
        if s<=40:
            next_bytes=pad_png(small_png(s),old_n)
        else:
            next_bytes=old_bytes # large desktop icon does not change
        im=Image.open(BytesIO(next_bytes)); im.load()
        assert im.size==(s,s)
        new.append(next_bytes)
    header=bytearray(struct.pack('<HHH',0,1,len(SIZES)))
    offset=6+len(SIZES)*16
    for s,data in zip(SIZES,new):
        header.extend(struct.pack('<BBBBHHII',s if s!=256 else 0,s if s!=256 else 0,0,0,1,32,len(data),offset))
        offset+=len(data)
    result=bytes(header)+b''.join(new)
    assert len(result)==len(before)
    ICO.write_bytes(result)
    for path in [ROOT/'resource_windows_amd64.syso',ROOT/'cmd/fokuszeit-setup/resource_windows_amd64.syso']:
        contents=path.read_bytes()
        initial_len=len(contents)
        for (_,prior),next_bytes in zip(old,new):
            assert contents.count(prior)==1,(path,'cannot safely update icon resource')
            contents=contents.replace(prior,next_bytes,1)
        assert len(contents)==initial_len
        path.write_bytes(contents)
    (WEB/'favicon-v145.ico').write_bytes(result)
    for size in (16,20,24,32,40,48,256):
        data=new[SIZES.index(size)]
        # Web PNGs are normal, compact PNGs without legacy COFF padding.
        im=Image.open(BytesIO(data));out=BytesIO()
        im.save(out,format='PNG',optimize=True)
        (WEB/f'icon-v145-{size}.png').write_bytes(out.getvalue())
    print('Generated native-pixel taskbar layers 16/20/24/32/40; desktop 48+ unchanged.')

if __name__=='__main__':
    regenerate()
