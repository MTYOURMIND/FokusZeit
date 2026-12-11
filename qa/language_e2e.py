"""FokusZeit localization regression: all six languages, preview, Cancel, Save and reload.
Run: python qa/language_e2e.py (Python Playwright + Chromium).
No account, network or private user data used.
"""
import asyncio, copy, json, os
from urllib.parse import urlparse
from http.server import ThreadingHTTPServer, SimpleHTTPRequestHandler
from functools import partial
from threading import Thread
from datetime import datetime, timezone
from pathlib import Path
from playwright.async_api import async_playwright

ROOT=Path(__file__).resolve().parents[1]
WEB=ROOT/'web'
OUT=ROOT/'qa/screenshots'
OUT.mkdir(parents=True,exist_ok=True)
DATE='2026-12-11T14:00:00.000Z'
STATE={
 'version':1,'revision':1,'deviceId':'FZ-TEST0000AABBCC',
 'timer':{'id':'test-timer','mode':'countdown','phase':'focus','durationMs':3000000,
          'elapsedMs':30000,'running':False,'round':1,'completedFocus':0,'subject':'Math test',
          'startedAt':DATE,'completed':False},
 'settings':{'countdownMinutes':50,'focusMinutes':25,'shortBreakMinutes':5,'longBreakMinutes':15,
  'rounds':4,'dailyGoalMinutes':120,'sound':False,'volume':55,'theme':'light',
  'autoStartBreaks':False,'autoStartFocus':False,'language':'en','autoLaunch':False},
 'tasks':[{'id':'a','title':'Calculus practice','done':False,'dueAt':'','createdAt':DATE,'note':'Remember derivatives','priority':'high'}],
 'notes':'Remember derivatives',
 'history':[{'id':'h','subject':'Mathematics','mode':'stopwatch','status':'finished','focusMs':3600000,'startedAt':DATE,'endedAt':DATE}],
 'daily':{'2026-12-11':1800000},'subjects':['Math test']
}
WORDS={
'en':{'heading':'Time to focus.','nav':'Tasks','settings':'Settings','sound':'Sound & appearance','stats':'Focus time that adds up.','notes':'Thoughts & notes','edit':'Edit','save':'Save','status':'Paused. Your progress is safe.','placeholder':'What would you like to accomplish?','light':'Light','mini':'Mini window','history':'Your sessions'},
'de':{'heading':'Zeit für deinen Fokus.','nav':'Lernplan','settings':'Einstellungen','sound':'Ton & Darstellung','stats':'Zeit, die sich sammelt.','notes':'Gedanken & Notizen','edit':'Bearbeiten','save':'Speichern','status':'Pausiert. Dein Stand bleibt.','placeholder':'Was möchtest du schaffen?','light':'Hell','mini':'Mini-Fenster','history':'Deine Einheiten'},
'tr':{'heading':'Odaklanma zamanı.','nav':'Görevler','settings':'Ayarlar','sound':'Ses ve görünüm','stats':'Biriken odaklanma süren.','notes':'Düşünceler ve notlar','edit':'Düzenle','save':'Kaydet','status':'Duraklatıldı. Süren güvende.','placeholder':'Neyi tamamlamak istersin?','light':'Açık','mini':'Mini pencere','history':'Oturumların'},
'fr':{'heading':'C’est l’heure de se concentrer.','nav':'Tâches','settings':'Paramètres','sound':'Son et apparence','stats':'Votre concentration progresse.','notes':'Idées et notes','edit':'Modifier','save':'Enregistrer','status':'En pause. Votre progression est conservée.','placeholder':'Que souhaitez-vous accomplir ?','light':'Clair','mini':'Mini-fenêtre','history':'Vos sessions'},
'es':{'heading':'Hora de concentrarse.','nav':'Tareas','settings':'Ajustes','sound':'Sonido y apariencia','stats':'Tu tiempo de concentración crece.','notes':'Ideas y notas','edit':'Editar','save':'Guardar','status':'En pausa. Tu progreso está a salvo.','placeholder':'¿Qué te gustaría lograr?','light':'Claro','mini':'Mini ventana','history':'Tus sesiones'},
'it':{'heading':'È ora di concentrarsi.','nav':'Attività','settings':'Impostazioni','sound':'Audio e aspetto','stats':'Il tempo di concentrazione cresce.','notes':'Pensieri e note','edit':'Modifica','save':'Salva','status':'In pausa. I tuoi progressi sono al sicuro.','placeholder':'Cosa vuoi portare a termine?','light':'Chiaro','mini':'Mini finestra','history':'Le tue sessioni'},
}

# A restricted CI browser blocks URL navigation. Use an in-memory document and
# a deterministic fetch shim to test the real UI code without a local server.
MOCK_CODE = r'''
window.__mockState=__STATE__;
window.__actionLog=[];
window.__failNextSettings=false;
window.__storageResponse=(other={})=>({state:JSON.parse(JSON.stringify(window.__mockState)),savedAt:'2026-12-11T14:00:00Z',eventSeq:0,timerSampleAgeMs:0,...other});
window.fetch=async(path, options={})=>{
 const url=String(path);
 let status=200,result={};
 if(url.startsWith('/api/state'))result=window.__storageResponse();
 else if(url.startsWith('/api/window'))result={supported:false,mode:'normal',alwaysOnTop:false};
 else if(url.startsWith('/api/heartbeat'))result={ok:true};
 else if(url.startsWith('/api/quit'))result={ok:true,saved:true};
 else if(url.startsWith('/api/action')) {
  const payload=JSON.parse(options.body||'{}');window.__actionLog.push(payload);
  if(payload.action==='settings') {
    if(window.__failNextSettings){window.__failNextSettings=false;status=400;result=window.__storageResponse({error:'Ungültige Sprache.'});}
    else {window.__mockState.settings=payload.settings;}
  }
  if(!result.error) {window.__mockState.revision++;result=window.__storageResponse();}
 }
 else result={ok:true};
 return new Response(JSON.stringify(result),{status,headers:{'content-type':'application/json'}});
};
window.EventSource=class {constructor(path){this.url=path} addEventListener(name,cb){} close(){}};
navigator.sendBeacon=()=>true;
'''

def markup(storage):
 html=(WEB/'index.html').read_text()
 html=html.replace('<link rel="stylesheet" href="/app.css">','<style>'+ (WEB/'app.css').read_text()+'</style>')
 html=html.replace('<script src="/locale.js" defer></script>','').replace('<script src="/app.js" defer></script>','')
 footer='<script>'+MOCK_CODE.replace('__STATE__',json.dumps(storage,ensure_ascii=False))+'</script>\n'
 footer+='<script>'+(WEB/'locale.js').read_text()+'</script>\n'
 footer+='<script>'+(WEB/'app.js').read_text()+'</script>\n'
 return html.replace('</body>',footer+'</body>')

async def main():
 async with async_playwright() as pl:
  browser=await pl.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox','--disable-dev-shm-usage'])
  page=await browser.new_page(viewport={'width':1280,'height':850}, device_scale_factor=1)
  errors=[];warnings=[]
  page.on('pageerror',lambda e: errors.append(str(e)))
  page.on('console',lambda e: warnings.append(e.text) if e.type in ('warning','error') else None)
  saved=copy.deepcopy(STATE)
  async def load():
   await page.goto('about:blank')
   await page.set_content(markup(saved),wait_until='domcontentloaded')
   await page.wait_for_function('document.querySelector("#save-status")?.textContent.includes("Saved") || document.querySelector("#save-status")?.textContent.includes("Kaydedildi") || document.querySelector("#save-status")?.textContent.includes("Enregistré") || document.querySelector("#save-status")?.textContent.includes("Guardado") || document.querySelector("#save-status")?.textContent.includes("Salvato") || document.querySelector("#save-status")?.textContent.includes("Gespeichert")')
  await load()
  async def check(lang):
   w=WORDS[lang]
   assert await page.evaluate('document.documentElement.lang')==lang,('html lang',lang)
   selectors={
    '.navigation [data-view="plan"]':w['nav'],
    '#timer-heading':w['heading'],
    '#timer-status':w['status'],
    '#plan-heading':{'en':'Your tasks.','de':'Dein Lernplan.','tr':'Görevlerin.','fr':'Vos tâches.','es':'Tus tareas.','it':'Le tue attività.'}[lang],
    '#stats-heading':w['stats'],
    '.notes-panel h2':w['notes'],
    '.history-panel h2':w['history'],
    '#settings-title':w['settings'],
    '#settings-form .settings-section:nth-of-type(2) h3':w['sound']
   }
   for sel,val in selectors.items():
    node=page.locator(sel)
    assert await node.count(),(lang,'missing',sel)
    found=(await node.first.text_content()).strip()
    assert found==val,(lang,sel,found,val)
   assert await page.locator('#task-input').get_attribute('placeholder') == w['placeholder'],('placeholder',lang)
   assert await page.locator('#mini-toggle span').text_content()==w['mini'],lang
   assert await page.locator('#theme-input option[value=light]').text_content()==w['light'],lang
   assert await page.locator('#timer-seconds').text_content()=='49:30',lang
   assert await page.evaluate('window.__mockState.timer.elapsedMs')==30000,'Language switch must not alter timer'
   assert await page.evaluate('window.__mockState.tasks[0].title')=='Calculus practice','User text must remain unchanged'
  await check('en')
  await page.locator('.settings-trigger').first.click()
  await page.locator('#language-input').select_option('tr')
  await check('tr')
  assert await page.evaluate('window.__mockState.settings.language')=='en','Language saved before clicking Save'
  await page.screenshot(path=str(OUT/'fokuszeit-tr-settings.png'),full_page=True)
  await page.locator('.close-settings').last.click()
  await page.wait_for_function('document.documentElement.lang === "en"')
  await check('en')
  for lang in ('tr','fr','es','it','de','en'):
   await page.locator('.settings-trigger').first.click()
   await page.locator('#language-input').select_option(lang)
   await check(lang)
   if lang=='fr':await page.screenshot(path=str(OUT/'fokuszeit-fr-settings.png'),full_page=True)
   await page.locator('#settings-form button[type=submit]').click()
   await page.wait_for_function('!document.querySelector("#settings-dialog").open')
   assert await page.evaluate('window.__mockState.settings.language')==lang,('save',lang)
   saved=await page.evaluate('JSON.parse(JSON.stringify(window.__mockState))')
   await load()
   await check(lang)
   await page.locator('.navigation [data-view=plan]').click()
   await page.locator('.task-row-actions button').first.click()
   assert await page.locator('.task-edit-form button[type=submit]').text_content()==WORDS[lang]['save']
   await page.locator('.task-edit-form button[type=button]').click()
   await page.locator('.navigation [data-view=timer]').click()
  # Failed Save keeps the preview but not persisted state.
  await page.locator('.settings-trigger').first.click()
  await page.locator('#language-input').select_option('tr')
  await page.evaluate('window.__failNextSettings=true')
  await page.locator('#settings-form button[type=submit]').click()
  await page.wait_for_timeout(400)
  assert await page.evaluate('document.documentElement.lang')=='tr'
  assert await page.evaluate('window.__mockState.settings.language')=='en'
  assert await page.locator('#settings-dialog').evaluate('(e)=>e.open')
  await page.keyboard.press('Escape')
  await page.wait_for_function('document.documentElement.lang === "en"')
  await check('en')
  # Reset confirmation and mini window must also be localized.
  await page.locator('.settings-trigger').first.click()
  await page.locator('#language-input').select_option('tr')
  await page.locator('#settings-form button[type=submit]').click()
  await page.locator('#reset-timer').click()
  assert await page.locator('#confirm-title').text_content()=='Zamanlayıcı sıfırlansın mı?'
  assert 'ONAY' in await page.locator('#confirm-step').text_content()
  assert await page.locator('#confirm-cancel').text_content()=='İptal'
  await page.locator('#confirm-cancel').click()
  await page.locator('#mini-toggle').click()
  assert await page.locator('#mini-enlarge').is_visible()
  assert await page.locator('#mini-save-status').is_visible()
  assert await page.locator('#pin-toggle span').text_content()=='Her zaman üstte'
  await page.set_viewport_size({'width':380,'height':290})
  dimensions=await page.evaluate("({scrollW:document.documentElement.scrollWidth,scrollH:document.documentElement.scrollHeight,viewportW:innerWidth,viewportH:innerHeight,button:document.querySelector('#toggle-timer').getBoundingClientRect().bottom})")
  assert dimensions['scrollW']<=dimensions['viewportW'],dimensions
  assert dimensions['scrollH']<=dimensions['viewportH'],dimensions
  assert dimensions['button']<=dimensions['viewportH'],dimensions
  await page.screenshot(path=str(OUT/'fokuszeit-tr-mini.png'),full_page=True)
  assert not errors,errors
  missing=[w for w in warnings if 'Missing translation' in w]
  assert not missing,missing
  print('PASS: en/de/tr/fr/es/it; instant switching; Cancel; Save persistence; reload; failed Save; mini; reset dialog; timer unchanged; no missing translations.')
  await browser.close()

if __name__=='__main__': asyncio.run(main())
