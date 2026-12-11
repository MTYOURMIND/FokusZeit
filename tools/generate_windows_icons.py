"""Rebuild the matching .ico and precompiled Windows .syso icon resources.

Visual source is assets/app.svg. Production code and GitHub Actions build without
Python image libraries because the generated resources are checked into Git.
For design updates to icon assets, install Pillow and CairoSVG and run this.
The icon blobs are length-preserving replacements in the known-good COFF .syso
resource table, so the original resource identifiers and relocations stay intact.
"""
from __future__ import annotations
from io import BytesIO
from pathlib import Path
import struct
import zlib
import cairosvg
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT/'assets'
SIZES = (16, 20, 24, 32, 40, 48, 64, 128, 256)
OLD_ICO = (ASSETS/'app.ico').read_bytes()


def old_entries(ico: bytes):
    assert ico[:4] == b'\x00\x00\x01\x00'
    count, = struct.unpack_from('<H', ico, 4)
    assert count == len(SIZES)
    for i, size in enumerate(SIZES):
        w,h,_,_,_,_,length,offset = struct.unpack_from('<BBBBHHII', ico, 6 + i*16)
        assert (w or 256, h or 256) == (size,size)
        yield length, ico[offset:offset+length]


def optimized_svg(size:int) -> str:
    # Boldened lines at 16-32px remain legible in the Windows taskbar.
    small = size <= 32
    circle_width = 18 if small else 14
    hand_width = 18 if small else 14
    tick = '' if small else '<path d="M185 80l14-14" stroke="#ffffff" stroke-width="14" stroke-linecap="round"/>'
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256">
      <rect x="8" y="8" width="240" height="240" rx="53" fill="#246b55"/>
      <circle cx="128" cy="144" r="68" fill="none" stroke="#ffffff" stroke-width="{circle_width}"/>
      <path d="M128 144v-43m0 43h38" stroke="#ffffff" stroke-width="{hand_width}" stroke-linecap="round" stroke-linejoin="round" fill="none"/>
      <path d="M128 76V54" stroke="#ffffff" stroke-width="15" stroke-linecap="round"/>
      <path d="M110 45h36" stroke="#ffffff" stroke-width="16" stroke-linecap="round"/>
      {tick}
    </svg>'''


def render_png(size:int) -> bytes:
    raw = cairosvg.svg2png(bytestring=optimized_svg(size).encode(), output_width=size, output_height=size)
    im = Image.open(BytesIO(raw)).convert('RGBA')
    result=BytesIO()
    im.save(result, format='PNG', optimize=True, compress_level=9)
    return result.getvalue()


def padded_png(png:bytes,target:int) -> bytes:
    # PNG optional private ancillary chunk (reserved character uppercase) preserves
    # the length and relocations of the existing Windows resource section.
    if len(png)+12 > target:
        raise ValueError(f'Icon grew beyond Windows resource capacity: {len(png)} vs {target}')
    last=png.rfind(b'IEND')-4
    assert last>=0 and png[last:last+8]==b'\x00\x00\x00\x00IEND'
    pad=target-len(png)-12
    ctype=b'npAd'
    data=b'\x00'*pad
    chunk=struct.pack('>I',pad)+ctype+data+struct.pack('>I',zlib.crc32(ctype+data)&0xffffffff)
    final=png[:last]+chunk+png[last:]
    assert len(final)==target
    return final


def rebuild():
    old=list(old_entries(OLD_ICO))
    new=[]
    for size,(length,previous) in zip(SIZES,old):
        data=padded_png(render_png(size),length)
        # Check decoder accepts PNG metadata and resulting small icons are valid.
        check=Image.open(BytesIO(data));check.load()
        assert check.size==(size,size)
        new.append(data)
    header=bytearray(struct.pack('<HHH',0,1,len(SIZES)))
    offset=6+len(SIZES)*16
    for size,data in zip(SIZES,new):
        header.extend(struct.pack('<BBBBHHII', size if size!=256 else 0, size if size!=256 else 0, 0, 0, 1, 32, len(data),offset))
        offset+=len(data)
    out=bytes(header)+b''.join(new)
    (ASSETS/'app.ico').write_bytes(out)
    (ASSETS/'app.svg').write_text(optimized_svg(256),encoding='utf-8')
    for syso in (ROOT/'resource_windows_amd64.syso',ROOT/'cmd/fokuszeit-setup/resource_windows_amd64.syso'):
        source=syso.read_bytes()
        updated=source
        for (_,before),after in zip(old,new):
            assert updated.count(before)==1, (syso, 'icon blob missing or duplicated')
            updated=updated.replace(before,after,1)
        assert len(updated)==len(source)
        syso.write_bytes(updated)
    print('Generated icon sizes:',SIZES,'preserving Windows COFF resources.')

if __name__=='__main__': rebuild()
