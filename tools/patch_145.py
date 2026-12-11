"""One-time audited v1.4.5 source patch; the Windows resources remain checked in."""
from pathlib import Path
import struct
root=Path(__file__).resolve().parents[1]

def replace(name, old, new, at_least=1):
    p=root/name
    text=p.read_text(encoding='utf-8')
    count=text.count(old)
    assert count>=at_least,(name,old,count)
    p.write_text(text.replace(old,new),encoding='utf-8')

replace('window_windows.go', '''func nativeAppTitle(title string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(title)), " – fokuszeit")
}''', '''func nativeAppTitle(title string) bool {
	// The web UI uses the EM dash (U+2014) in the live caption, while
	// older versions used EN dash (U+2013). A mismatched dash prevented
	// nativeValidateWindow from recognizing its own Chromium app window,
	// silently disabling WM_SETICON and making the taskbar icon blurry.
	value := strings.ToLower(strings.TrimSpace(title))
	return strings.HasSuffix(value, " — fokuszeit") || strings.HasSuffix(value, " – fokuszeit")
}''')
replace('window_windows.go', '''	if err := nativeSetTopmost(foreground, alwaysOnTop); err != nil {
		rollback()
		return result, err
	}
	return WindowResult''','''	if err := nativeSetTopmost(foreground, alwaysOnTop); err != nil {
		rollback()
		return result, err
	}
	// Re-apply on a verified user window interaction: Chrome may replace its
	// window icon after startup when the favicon arrives. Do not fail the
	// timer/mini-window operation solely if Windows rejects the icon message.
	_ = nativeSetAppWindowIcon(foreground)
	return WindowResult''')
replace('taskbar_icon_windows.go', '''		if nativeBrandForegroundWindow() {
			// Chromium might set its default/favicon icon during page load.
			// Refresh the same validated window once after startup settles.
			time.Sleep(1200 * time.Millisecond)
			_ = nativeBrandForegroundWindow()
			return
		}''','''		if nativeBrandForegroundWindow() {
			// Chromium can change the HWND icon at different startup stages.
			// Reapply twice after the first successful validation (not forever).
			for _, pause := range []time.Duration{1200 * time.Millisecond, 2000 * time.Millisecond} {
				time.Sleep(pause)
				_ = nativeBrandForegroundWindow()
			}
			return
		}''')
replace('main.go','const appVersion = "1.4.4"','const appVersion = "1.4.5"')
replace('cmd/fokuszeit-setup/main_windows.go','const version = "1.4.4"','const version = "1.4.5"')
replace('build_windows.ps1','# FokusZeit 1.4.4','# FokusZeit 1.4.5')
replace('main.go', '''if name != "app.css" && name != "app.js" && name != "locale.js" && name != "favicon-v144.ico" && name != "icon-v144-32.png" && name != "icon-v144-48.png" && name != "icon-v144-256.png" {''', '''if name != "app.css" && name != "app.js" && name != "locale.js" && name != "favicon-v145.ico" && name != "icon-v145-16.png" && name != "icon-v145-20.png" && name != "icon-v145-24.png" && name != "icon-v145-32.png" && name != "icon-v145-40.png" && name != "icon-v145-48.png" && name != "icon-v145-256.png" {''')
index=root/'web/index.html'
s=index.read_text(encoding='utf-8')
start=s.index('  <!-- Chromium app-mode uses')
end=s.index('  <link rel="stylesheet"',start)
s=s[:start]+'''  <!-- Exact native-size icons prevent Chrome from upscaling the 16px favicon
       into the 24/32px Windows taskbar. The verified Windows HWND also
       receives the embedded 16–256px icon at its current monitor DPI. -->
  <link rel="icon" type="image/x-icon" sizes="any" href="/favicon-v145.ico">
  <link rel="icon" type="image/png" sizes="16x16" href="/icon-v145-16.png">
  <link rel="icon" type="image/png" sizes="20x20" href="/icon-v145-20.png">
  <link rel="icon" type="image/png" sizes="24x24" href="/icon-v145-24.png">
  <link rel="icon" type="image/png" sizes="32x32" href="/icon-v145-32.png">
  <link rel="icon" type="image/png" sizes="40x40" href="/icon-v145-40.png">
  <link rel="icon" type="image/png" sizes="48x48" href="/icon-v145-48.png">
  <link rel="icon" type="image/png" sizes="256x256" href="/icon-v145-256.png">
'''+s[end:]
assert s.count('FokusZeit 1.4.4')==2
s=s.replace('FokusZeit 1.4.4','FokusZeit 1.4.5')
index.write_text(s,encoding='utf-8')
replace('frontend_assets_test.go','/favicon-v144.ico','/favicon-v145.ico')
replace('frontend_assets_test.go','"icon-v144-%d.png"','"icon-v145-%d.png"')
replace('frontend_assets_test.go','for _, size := range []int{32, 48, 256} {','for _, size := range []int{16, 20, 24, 32, 40, 48, 256} {')
replace('frontend_assets_test.go','"/favicon-v143.ico"','"/favicon-v144.ico"')
replace('visual_quality_test.go','"1.4.4.0"','"1.4.5.0"',2)
replace('visual_quality_test.go',"version := []byte{'1', 0, '.', 0, '4', 0, '.', 0, '4', 0}","version := []byte{'1', 0, '.', 0, '4', 0, '.', 0, '5', 0}")
replace('assets/app.rc','1,4,4,0','1,4,5,0',2)
replace('assets/app.rc','"1.4.4\\0"','"1.4.5\\0"',2)
replace('assets/app.manifest','1.4.4.0','1.4.5.0')
replace('translations.tsv','FokusZeit 1.4.4|FokusZeit 1.4.4|FokusZeit 1.4.4|FokusZeit 1.4.4|FokusZeit 1.4.4','FokusZeit 1.4.5|FokusZeit 1.4.5|FokusZeit 1.4.5|FokusZeit 1.4.5|FokusZeit 1.4.5')
replace('tools/build_translations.py',"'FokusZeit 1.4.4':'FokusZeit 1.4.4'", "'FokusZeit 1.4.4':'FokusZeit 1.4.5','FokusZeit 1.4.5':'FokusZeit 1.4.5'")
replace('tools/build_translations.py',"'FokusZeit 1.4':'FokusZeit 1.4.4'", "'FokusZeit 1.4':'FokusZeit 1.4.5'")
replace('tools/build_translations.py',"'FokusZeit 1.4.3':'FokusZeit 1.4.4'", "'FokusZeit 1.4.3':'FokusZeit 1.4.5'")
replace('README.md','**Current version:** 1.4.4','**Current version:** 1.4.5')
replace('build_windows.ps1','1.4.4','1.4.5') if '1.4.4' in (root/'build_windows.ps1').read_text() else None
# Keep v1.4.4 screenshot documentation for historical comparison; v1.4.5
# is a Windows-specific taskbar fix and cannot be screenshot verified on Linux.
for path in [root/'resource_windows_amd64.syso',root/'cmd/fokuszeit-setup/resource_windows_amd64.syso']:
    b=path.read_bytes();before=len(b)
    assert b.count(b'1.4.4.0')==1
    b=b.replace(b'1.4.4.0',b'1.4.5.0')
    old='1.4.4'.encode('utf-16le');new='1.4.5'.encode('utf-16le')
    assert b.count(old)==2
    b=b.replace(old,new)
    data=bytearray(b); off=data.find(struct.pack('<I',0xFEEF04BD));assert off>0
    for delta in (12,20):
        assert struct.unpack_from('<I',data,off+delta)[0]==0x30000
        struct.pack_into('<I',data,off+delta,0x50000)
    assert len(data)==before
    path.write_bytes(data)
print('Patched 1.4.5 source, server allowlist, translations, icon references, Windows resources.')
