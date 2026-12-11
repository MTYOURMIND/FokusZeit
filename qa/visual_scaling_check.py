"""Live Go backend + the EXACT embedded frontend in Chromium at desktop DPI scales.
The app is private to loopback, so existing QA bridge loads its actual assets.
"""
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright
from production_asset_ui_e2e import BINARY,BROWSER,LiveApp,render_browser

ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'dist/visual-1.4.3-desktop.png'
PREVIEW=ROOT/'docs/FokusZeit-v1.4.3.png'

def run():
    checks=[]
    with tempfile.TemporaryDirectory(prefix='fz-143-ui-') as folder:
        app=LiveApp(Path(folder))
        try:
            with sync_playwright() as p:
                browser=p.chromium.launch(executable_path=BROWSER,headless=True,args=['--no-sandbox','--disable-dev-shm-usage'])
                try:
                    for width,height,scale in [(1100,900,1),(1100,900,1.25),(1100,900,1.5),(1100,900,2),(1440,900,1),(1180,740,1.5),(410,810,2)]:
                        context=browser.new_context(viewport={'width':width,'height':height},device_scale_factor=scale)
                        page=context.new_page()
                        errors=[]
                        page.on('pageerror',lambda e:errors.append(str(e)))
                        page.expose_binding('__fokusBackend',lambda source,path,method,headers,body:app.fetch(path,method,headers,body))
                        render_browser(page,app)
                        footer=page.locator('.app-footer')
                        assert footer.is_visible(), (width,height,scale,'footer not visible')
                        data=footer.evaluate('''e=>{
                          const cs=getComputedStyle(e), child=[...e.children].map(x=>{
                            const r=x.getBoundingClientRect();return {left:r.left,right:r.right,top:r.top,bottom:r.bottom}
                          }); const rect=e.getBoundingClientRect();
                          return {size:parseFloat(cs.fontSize),line:parseFloat(cs.lineHeight),color:cs.color,rect:{left:rect.left,right:rect.right},child,
                            overflow:document.documentElement.scrollWidth>innerWidth, smoothing:getComputedStyle(document.body).webkitFontSmoothing};
                        }''')
                        assert data['size']>=12,(width,height,scale,data)
                        assert not data['overflow'],(width,height,scale,'page horizontal overflow')
                        visible=[c for c in data['child'] if c['right']>c['left']+1]
                        assert all(c['left']>=data['rect']['left']-2 and c['right']<=data['rect']['right']+2 for c in visible),data
                        if len(visible)==2 and abs(visible[0]['top']-visible[1]['top'])<3:
                            assert visible[0]['right']+3 < visible[1]['left'],('footer overlapping',data)
                        assert not errors,(width,height,errors)
                        if (width,height,scale)==(1100,900,1):
                            page.screenshot(path=str(OUT),full_page=True)
                        if (width,height,scale)==(1100,900,2):
                            page.screenshot(path=str(PREVIEW),full_page=True)
                        checks.append(f'{width}x{height} CSS px, DPR={scale}: font {data["size"]}px, no overlap or JavaScript errors')
                        context.close()
                finally:
                    browser.close()
        finally:
            app.shutdown()
    print('\n'.join('PASS '+x for x in checks))
    print('Preview:',OUT,PREVIEW)
    return checks

if __name__=='__main__':run()
