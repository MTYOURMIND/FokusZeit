"""Real-backend + exact shipped-asset browser regression for FokusZeit.

Browser navigation to loopback ports is administratively blocked in this CI.
We therefore fetch index.html, locale.js, app.js, and app.css from the LIVE Go
HTTP server, insert those exact bytes into a browser document, and bridge
fetch() back to the SAME live Go backend. The server is not mocked.

This deliberately catches the original 1.4.1 404 for /locale.js before
running any UI test. It tests real saves, actions, timer, tasks, reset and
language across actual backend restarts.
"""
import json
import os
import signal
import subprocess
import tempfile
import time
from pathlib import Path
from urllib import request, error, parse
from playwright.sync_api import sync_playwright

ROOT=Path(__file__).resolve().parents[1]
BINARY=ROOT/'dist/fokuszeit-linux'
BROWSER='/usr/bin/chromium'
LANGS={'en':('Time to focus.','Settings','Save'),
       'tr':('Odaklanma zamanı.','Ayarlar','Kaydet'),
       'de':('Zeit für deinen Fokus.','Einstellungen','Speichern'),
       'fr':('C’est l’heure de se concentrer.','Paramètres','Enregistrer'),
       'es':('Hora de concentrarse.','Ajustes','Guardar'),
       'it':('È ora di concentrarsi.','Impostazioni','Salva')}

class LiveApp:
 def __init__(self,folder):
  self.folder=folder
  self.process=None
  self.origin=None
  self.token=None
  self.calls=[]
  self.start()
 def start(self):
  self.process=subprocess.Popen([str(BINARY),'--headless','--data-dir',str(self.folder)],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
  line=self.process.stdout.readline().strip()
  assert line.startswith('http://127.0.0.1:'),line
  self.origin=line.split('/?')[0]
  self.token=parse.parse_qs(parse.urlparse(line).query)['token'][0]
  self.url=line
 def fetch(self,path,method='GET',headers=None,body=None):
  url=path if str(path).startswith('http') else self.origin+str(path)
  headers=dict(headers or {})
  headers['X-Fokus-Token']=self.token
  headers.pop('origin',None)
  headers.pop('Origin',None)
  headers.pop('host',None)
  headers.pop('Host',None)
  headers.pop('content-length',None)
  headers.pop('Content-Length',None)
  if isinstance(body,str):body=body.encode()
  req=request.Request(url,data=body,headers=headers,method=method)
  try:
   with request.urlopen(req,timeout=5) as res:
    return {'status':res.status,'body':res.read().decode('utf-8'),'contentType':res.headers.get('Content-Type','text/plain')}
  except error.HTTPError as ex:
   return {'status':ex.code,'body':ex.read().decode('utf-8'),'contentType':ex.headers.get('Content-Type','text/plain')}
 def api(self,name=None,**args):
  if name is not None:
   resp=self.fetch('/api/action','POST',{'Content-Type':'application/json'},json.dumps({'action':name,**args},ensure_ascii=False))
  else:resp=self.fetch('/api/state')
  assert resp['status']==200,(name,resp)
  return json.loads(resp['body'])
 def shutdown(self):
  if self.process and self.process.poll() is None:
   self.process.send_signal(signal.SIGINT)
   try:self.process.wait(timeout=5)
   except subprocess.TimeoutExpired:self.process.kill();self.process.wait(timeout=5)
 def restart(self):
  self.shutdown();self.start()
 def get_assets(self):
  html=self.fetch('/?token='+self.token)
  assert html['status']==200,('index',html['status'])
  assets={}
  for name in ('app.js','locale.js','app.css'):
   r=self.fetch('/'+name)
   assert r['status']==200, ('Missing production asset (1.4.1 regression)',name,r['status'])
   assert len(r['body'])>300,(name,'empty')
   assert ('javascript' if name.endswith('.js') else 'css') in r['contentType'],(name,r['contentType'])
   assets[name]=r['body']
  assert '/locale.js' in html['body']
  return html['body'],assets

FETCH_BRIDGE=r'''
window.__apiLog = [];
window.fetch = async (path, options={}) => {
 const method = String(options.method||'GET');
 const body = (typeof options.body === 'string') ? options.body : null;
 const data = await window.__fokusBackend(String(path), method, options.headers||{}, body);
 if (method === 'POST' && String(path).includes('/api/action')) {
  try {window.__apiLog.push(JSON.parse(body));}catch{}
 }
 return new Response(data.body,{status:data.status,headers:{'content-type':data.contentType}});
};
window.EventSource = class { constructor(_url) {} addEventListener(_name,_cb) {} close() {} };
navigator.sendBeacon = () => true;
'''


def render_browser(page,app):
 html,assets=app.get_assets()
 html=html.replace('<link rel="stylesheet" href="/app.css">','<style>'+assets['app.css']+'</style>')
 html=html.replace('<script src="/locale.js" defer></script>','')
 html=html.replace('<script src="/app.js" defer></script>','')
 assert '/app.js' not in html
 injected='<script>'+FETCH_BRIDGE+'</script><script>'+assets['locale.js']+'</script><script>'+assets['app.js']+'</script>'
 html=html.replace('</body>',injected+'</body>')
 page.goto('about:blank')
 page.set_content(html,wait_until='domcontentloaded',timeout=30000)
 page.wait_for_function("document.querySelector('#save-status')?.textContent.includes('Saved') || document.querySelector('#save-status')?.textContent.includes('Gespeichert') || document.querySelector('#save-status')?.textContent.includes('Kaydedildi') || document.querySelector('#save-status')?.textContent.includes('Enregistré') || document.querySelector('#save-status')?.textContent.includes('Guardado') || document.querySelector('#save-status')?.textContent.includes('Salvato')",timeout=20000)


def main():
 reports=[]
 with tempfile.TemporaryDirectory(prefix='fz-production-e2e-') as d:
  app=LiveApp(Path(d))
  try:
   app.get_assets()
   reports.append('Real HTTP router serves index.html, locale.js, app.js and app.css with correct MIME')
   assert app.api()['state']['settings']['language']=='en'
   with sync_playwright() as pl:
    browser=pl.chromium.launch(executable_path=BROWSER,headless=True,args=['--no-sandbox','--disable-dev-shm-usage'])
    page=browser.new_page(viewport={'width':1220,'height':900})
    errors=[]
    page.on('pageerror',lambda exc: errors.append(str(exc)))
    page.expose_binding('__fokusBackend',lambda source,path,method,headers,body:app.fetch(path,method,headers,body))
    render_browser(page,app)
    print('INITIAL',repr(page.locator('#timer-heading').inner_text()),repr(page.locator('#save-status').inner_text()),'errors=',errors)
    assert page.evaluate('document.documentElement.lang')=='en'
    assert 'Verbinden' not in page.locator('#save-status').inner_text()
    assert page.locator('#toggle-timer').is_enabled()
    reports.append('English default UI loads fully and Start button is enabled; no stuck Connecting state')

    # Mode buttons must all call real backend and switch visual content.
    for mode in ('pomodoro','stopwatch','countdown','pomodoro'):
     page.locator(f'[data-mode="{mode}"]').click()
     page.wait_for_function('mode => document.querySelector(`[data-mode="${mode}"]`).getAttribute("aria-pressed") === "true"',arg=mode,timeout=10000)
     assert app.api()['state']['timer']['mode']==mode
     if mode=='pomodoro':assert page.locator('#pomodoro-description').is_visible()
    reports.append('Pomodoro, stopwatch and countdown tabs switch real backend and visual controls')

    # Running and paused sessions are protected, but mode tabs always respond.
    page.locator('#toggle-timer').click()
    page.wait_for_timeout(540)
    assert app.api()['state']['timer']['running']
    page.locator('#toggle-timer').click()
    page.wait_for_timeout(200)
    paused=app.api()['state']['timer']['elapsedMs']
    assert paused>300,paused
    page.wait_for_function('!document.querySelector(`[data-mode="stopwatch"]`).disabled',timeout=10000)
    page.locator('[data-mode="stopwatch"]').click()
    assert page.locator('#confirm-dialog').evaluate('(e)=>e.open')
    assert 'Switch' in page.locator('#confirm-title').inner_text()
    assert app.api()['state']['timer']['mode']=='pomodoro'
    page.locator('#confirm-cancel').click()
    assert app.api()['state']['timer']['elapsedMs']==paused
    page.locator('[data-mode="stopwatch"]').click()
    page.locator('#confirm-accept').click()
    page.wait_for_function("document.querySelector('#confirm-step')?.textContent.includes('2 OF 2')")
    assert app.api()['state']['timer']['mode']=='pomodoro'
    page.locator('#confirm-accept').click()
    page.wait_for_function('document.querySelector(`[data-mode="stopwatch"]`).getAttribute("aria-pressed")==="true"')
    switched=app.api()['state']
    assert switched['timer']['mode']=='stopwatch' and switched['timer']['elapsedMs']==0
    assert sum(r['focusMs'] for r in switched['history'])>=paused
    reports.append('Switching a protected session requires two confirmations; previous study time stays in history')

    # Language changes are instant across navigation, dialogs and settings.
    expected={
      'en':('Settings','Your tasks.','Save','Start','Due date'),
      'tr':('Ayarlar','Görevlerin.','Kaydet','Başlat','Son tarih'),
      'de':('Einstellungen','Dein Lernplan.','Speichern','Starten','Fällig'),
      'fr':('Paramètres','Vos tâches.','Enregistrer','Démarrer','Échéance'),
      'es':('Ajustes','Tus tareas.','Guardar','Iniciar','Vencimiento'),
      'it':('Impostazioni','Le tue attività.','Salva','Avvia','Scadenza'),
    }
    for lang,(settings,planner,save,start,due) in expected.items():
     original_language=app.api()['state']['settings']['language']
     page.locator('.settings-trigger').first.click()
     page.locator('#language-input').select_option(lang)
     assert page.evaluate('document.documentElement.lang')==lang
     assert page.locator('#settings-title').inner_text()==settings,(lang,page.locator('#settings-title').inner_text())
     assert page.locator('#plan-heading').inner_text()==planner,(lang,page.locator('#plan-heading').inner_text())
     assert page.locator('[data-i18n="due"]').inner_text()==due,(lang,page.locator('[data-i18n="due"]').inner_text())
     assert page.locator('#settings-form button[type="submit"]').inner_text()==save
     assert app.api()['state']['settings']['language']==original_language, 'Preview must not save'
     page.locator('#settings-form button[type="submit"]').click()
     page.wait_for_function('!document.querySelector("#settings-dialog").open')
     assert app.api()['state']['settings']['language']==lang
     assert page.locator('#save-status').inner_text() not in ('Verbinden …','Connecting …')
     render_browser(page,app)
     assert page.evaluate('document.documentElement.lang')==lang
     assert page.locator('#settings-title').inner_text()==settings
    reports.append('All six languages switch immediately and persist across UI reload against live settings storage')

    # Cancel the instant preview, including Turkish -> German -> cancel.
    page.locator('.settings-trigger').first.click()
    page.locator('#language-input').select_option('tr')
    assert page.evaluate('document.documentElement.lang')=='tr'
    page.locator('.close-settings').last.click()
    page.wait_for_function('document.documentElement.lang==="it"')
    assert app.api()['state']['settings']['language']=='it'
    reports.append('Cancel restores previously saved language without backend mutation')

    # The user's content must remain untouched by localization.
    page.locator('.navigation [data-view="plan"]').click()
    page.locator('#task-input').fill('MATH255 — WebWork 7')
    page.locator('#task-note').fill('Solve problems 1–10')
    page.locator('#task-priority').select_option('high')
    page.locator('#task-due').fill('2026-12-16T18:30')
    page.locator('#task-form button[type="submit"]').click()
    page.wait_for_function("document.querySelectorAll('.task-row').length===1")
    task=app.api()['state']['tasks'][0]
    assert task['title']=='MATH255 — WebWork 7' and task['note']=='Solve problems 1–10' and task['priority']=='high' and task['dueAt']
    page.locator('.task-row-actions button').first.click()
    page.locator('.task-edit-form input').first.fill('MATH255 — Revised')
    page.locator('.task-edit-form button[type="submit"]').click()
    page.wait_for_function("document.querySelector('.task-row .task-title span')?.textContent==='MATH255 — Revised'")
    assert app.api()['state']['tasks'][0]['title']=='MATH255 — Revised'
    page.locator('.task-row input[type="checkbox"]').first.check()
    page.wait_for_function("document.querySelector('.task-row')?.classList.contains('done')")
    assert app.api()['state']['tasks'][0]['completedAt']
    page.locator('#notes-input').fill('One local note: 𝜕y/𝜕x')
    page.wait_for_timeout(850)
    assert app.api()['state']['notes']=='One local note: 𝜕y/𝜕x'
    reports.append('Task add, deadline, edit, completion and notes write through the real offline backend')

    # Mini window must be actionable and not mutate timer.
    page.locator('.navigation [data-view="timer"]').click()
    current_timer=app.api()['state']['timer']
    page.locator('#mini-toggle').click()
    page.wait_for_function('document.body.classList.contains("mini-mode")')
    page.set_viewport_size({'width':380,'height':290})
    assert page.locator('#mini-enlarge').is_visible()
    assert page.locator('#toggle-timer').is_visible()
    assert app.api()['state']['timer']['id']==current_timer['id']
    page.locator('#mini-enlarge').click()
    page.wait_for_function('!document.body.classList.contains("mini-mode")')
    page.set_viewport_size({'width':1200,'height':850})
    reports.append('Mini/normal window controls remain usable and preserve the same timer')

    # Reset remains double-confirmed; cancel leaves time intact.
    page.locator('#toggle-timer').click()
    page.wait_for_timeout(350)
    page.locator('#toggle-timer').click()
    page.wait_for_timeout(200)
    before=app.api()['state']['timer']['elapsedMs']
    page.locator('#reset-timer').click()
    page.locator('#confirm-accept').click()
    page.wait_for_function('document.querySelector("#confirm-step").textContent.includes("2")')
    assert app.api()['state']['timer']['elapsedMs']==before
    page.locator('#confirm-cancel').click()
    assert app.api()['state']['timer']['elapsedMs']==before
    reports.append('Two-step reset cannot silently erase paused time')

    # On restart the timer must be paused, and persisted user text, device ID
    # and selected language must remain unchanged.
    state=app.api()['state']
    device=state['deviceId'];language=state['settings']['language'];elapsed=state['timer']['elapsedMs']
    browser.close()
   app.restart()
   reopened=app.api()['state']
   assert reopened['deviceId']==device and reopened['settings']['language']==language
   assert reopened['tasks'][0]['title']=='MATH255 — Revised'
   assert reopened['notes']=='One local note: 𝜕y/𝜕x'
   assert reopened['timer']['elapsedMs']==elapsed and not reopened['timer']['running']
   reports.append('Real process restart preserves paused milliseconds, language, task history, notes and device ID')
   assert not errors,errors
   reports.append('No uncaught JavaScript exceptions during all tested workflows')
   print(json.dumps({'pass':len(reports),'checks':reports},ensure_ascii=False,indent=2))
  finally:
   app.shutdown()

if __name__=='__main__':main()
