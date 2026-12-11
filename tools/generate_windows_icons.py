"""Generate every taskbar icon from the EXACT existing 256px desktop icon.

Never substitute hand-drawn/pixel-grid mini artwork. The 256px desktop image
is the single source of truth. Lanczos filtering preserves the same geometry
at 16, 20, 24, 32 and 40px, including the stopwatch crown and diagonal tick.

The checked-in COFF icon resources keep their original byte lengths so the
resource sections and relocations remain valid. The padding is a standards-
compliant PNG ancillary chunk, not visible pixels.
"""
from pathlib import Path
from io import BytesIO
import struct
import zlib
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
ICO = ROOT / 'assets' / 'app.ico'
WEB = ROOT / 'web'
SIZES = (16, 20, 24, 32, 40, 48, 64, 128, 256)


def unpack_ico(raw):
    assert raw[:6] == b'\x00\x00\x01\x00\x09\x00'
    result = {}
    for index, size in enumerate(SIZES):
        w, h, _, _, _, _, length, offset = struct.unpack_from('<BBBBHHII', raw, 6 + 16 * index)
        assert (w or 256, h or 256) == (size, size)
        data = raw[offset:offset + length]
        assert Image.open(BytesIO(data)).size == (size, size)
        result[size] = data
    return result


def png_bytes(image, colors):
    buf = BytesIO()
    if colors:
        # Native alpha and smooth diagonal remain, while the palette fits the
        # original resource size without rebuilding Win32 COFF relocations.
        image = image.quantize(colors=colors, method=Image.Quantize.FASTOCTREE,
                               dither=Image.Dither.NONE)
    image.save(buf, format='PNG', optimize=True, compress_level=9)
    return buf.getvalue()


def pad_png(data, original_length):
    pad = original_length - len(data) - 12
    if pad < 0:
        raise ValueError(f'Icon PNG is too large for fixed Windows resource: {len(data)} > {original_length - 12}')
    pos = data.rfind(b'IEND') - 4
    assert pos >= 8 and data[pos:pos + 8] == b'\x00\x00\x00\x00IEND'
    chunk = b'npAd'  # Unrecognized ancillary PNG chunk; ignored by decoders.
    payload = bytes(pad)
    injected = struct.pack('>I', pad) + chunk + payload + struct.pack('>I', zlib.crc32(chunk + payload) & 0xffffffff)
    result = data[:pos] + injected + data[pos:]
    assert len(result) == original_length
    return result


def regenerate():
    original = ICO.read_bytes()
    originals = unpack_ico(original)
    desktop = Image.open(BytesIO(originals[256])).convert('RGBA')
    new = {}
    for size in SIZES:
        if size >= 48:
            # Retain EXACT desktop artwork and the old hi-res layers.
            new[size] = originals[size]
        else:
            exact_desktop_downscale = desktop.resize((size, size), Image.Resampling.LANCZOS)
            for colors in (256, 192, 160, 128, 96, 64, 48, 32):
                png = png_bytes(exact_desktop_downscale, colors)
                if len(png) + 12 <= len(originals[size]):
                    new[size] = pad_png(png, len(originals[size]))
                    break
            else:
                raise ValueError(f'Cannot fit {size}px desktop image into Win32 resource')
        image = Image.open(BytesIO(new[size])).convert('RGBA')
        image.load()
        assert image.size == (size, size)

    header = bytearray(struct.pack('<HHH', 0, 1, len(SIZES)))
    offset = 6 + 16 * len(SIZES)
    for size in SIZES:
        data = new[size]
        value = size if size != 256 else 0
        header.extend(struct.pack('<BBBBHHII', value, value, 0, 0, 1, 32, len(data), offset))
        offset += len(data)
    combined = bytes(header) + b''.join(new[size] for size in SIZES)
    assert len(combined) == len(original)
    ICO.write_bytes(combined)
    for path in (ROOT / 'resource_windows_amd64.syso',
                 ROOT / 'cmd/fokuszeit-setup/resource_windows_amd64.syso'):
        source = path.read_bytes()
        original_length = len(source)
        for size in SIZES:
            old, updated = originals[size], new[size]
            assert source.count(old) == 1, f'{path}: resource {size} not unique'
            source = source.replace(old, updated, 1)
        assert len(source) == original_length
        path.write_bytes(source)

    (WEB / 'favicon-v146.ico').write_bytes(combined)
    for size in (16, 20, 24, 32, 40, 48, 256):
        image = Image.open(BytesIO(new[size])).convert('RGBA')
        # Use the same pixels in Chromium favicon and Win32 ICO resources.
        (WEB / f'icon-v146-{size}.png').write_bytes(png_bytes(image, 0))
    print('Taskbar icon layers now use resized original desktop artwork (not custom pixel art).')


if __name__ == '__main__':
    regenerate()
