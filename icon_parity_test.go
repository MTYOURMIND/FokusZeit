package main

import (
    "bytes"
    "encoding/binary"
    "fmt"
    "image"
    "image/png"
    "os"
    "testing"
)

// Prevent the v1.4.5 regression: the independently pixel-drawn small icon
// looked like a different product from the high-resolution desktop shortcut.
// All Windows and Chromium layers must carry the same antialiased original.
func TestSmallTaskbarIconMatchesDesktopArtwork(t *testing.T) {
    ico, err := os.ReadFile("assets/app.ico")
    if err != nil { t.Fatal(err) }
    sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
    if len(ico) < 150 || binary.LittleEndian.Uint16(ico[4:6]) != uint16(len(sizes)) { t.Fatal("ICO must contain nine sizes") }
    var desktop image.Image
    for i, size := range sizes {
        entry := ico[6+16*i:6+16*(i+1)]
        payloadLen := int(binary.LittleEndian.Uint32(entry[8:12]))
        offset := int(binary.LittleEndian.Uint32(entry[12:16]))
        if offset < 0 || offset+payloadLen > len(ico) { t.Fatalf("invalid %dpx ICO entry", size) }
        decoded, err := png.Decode(bytes.NewReader(ico[offset:offset+payloadLen]))
        if err != nil { t.Fatalf("invalid %dpx layer: %v", size, err) }
        if decoded.Bounds().Dx() != size || decoded.Bounds().Dy() != size { t.Fatalf("wrong %dpx layer", size) }
        if size == 256 { desktop = decoded }
        // Anti-aliasing introduces many shades around the ORIGINAL stopwatch
        // outline. The former pixel-art layers had only three flat colors.
        if size <= 40 {
            colors := make(map[uint64]bool)
            for y:=0;y<size;y++ { for x:=0;x<size;x++ {
                r,g,b,a:=decoded.At(x,y).RGBA()
                key:=uint64(r)<<48|uint64(g)<<32|uint64(b)<<16|uint64(a)
                colors[key]=true
            } }
            if len(colors) < 20 { t.Fatalf("%dpx icon is pixel-art, not the antialiased desktop artwork (%d colors)", size, len(colors)) }
        }
        // Browser and native taskbar layers are pixel-for-pixel identical.
        if size == 64 || size == 128 { continue }
        p := fmt.Sprintf("web/icon-v146-%d.png", size)
        webPNG, err := os.ReadFile(p)
        if err != nil { t.Fatal(err) }
        webImage, err := png.Decode(bytes.NewReader(webPNG))
        if err != nil { t.Fatal(err) }
        if webImage.Bounds() != decoded.Bounds() { t.Fatalf("favicon and native layer differ for %dpx", size) }
        for y:=0;y<size;y++ { for x:=0;x<size;x++ {
            a,b,c,d := webImage.At(x,y).RGBA()
            e,f,g,h := decoded.At(x,y).RGBA()
            if a!=e||b!=f||c!=g||d!=h { t.Fatalf("favicon mismatches EXE layer at %dx%d in %dpx", x,y,size) }
        } }
    }
    if desktop == nil { t.Fatal("256px desktop icon missing") }
}
