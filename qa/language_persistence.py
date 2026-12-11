"""Integration test against the real Go state engine: saved language survives restart.
Run: python qa/language_persistence.py --binary dist/fokuszeit-linux
"""
import argparse,json,os,subprocess,tempfile,time,urllib.request,urllib.error
from pathlib import Path

def wait_runtime(dir):
 for _ in range(100):
  path=Path(dir,'runtime.json')
  if path.exists():
   try:
    d=json.loads(path.read_text())
    if d.get('url','').startswith('http://127.0.0.1:') and d.get('token'):return d
   except (ValueError,OSError):pass
  time.sleep(.1)
 raise RuntimeError('Runtime unavailable')

def call(runtime,path,action=None):
 data=None if action is None else json.dumps(action).encode()
 req=urllib.request.Request(runtime['url']+path,data=data,headers={'X-Fokus-Token':runtime['token'],'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=10) as response:return json.loads(response.read())

def main(binary):
 with tempfile.TemporaryDirectory(prefix='fokus-i18n-') as scratch:
  def run():
   process=subprocess.Popen([binary,'--headless','--data-dir',scratch],stdout=subprocess.DEVNULL,stderr=subprocess.PIPE)
   try:rt=wait_runtime(scratch)
   except:process.kill();raise
   return process,rt
  process,rt=run()
  try:
   s=call(rt,'/api/state')['state']
   assert s['settings']['language']=='en','new installations should start in English'
   initial_id=s['deviceId']; initial_timer=s['timer']['id']
   for language in ('tr','de','fr','es','it'):
    settings=s['settings'].copy();settings['language']=language
    result=call(rt,'/api/action',{'action':'settings','settings':settings,'clientId':'language-test'})
    s=result['state']
    assert s['settings']['language']==language
    assert s['timer']['id']==initial_timer
   # Actual on-disk persistence on shutdown and process restart.
   done=call(rt,'/api/quit',{'clientId':'language-test'})
   assert done.get('saved') is True,done
   process.wait(timeout=12)
   process,rt=run()
   s=call(rt,'/api/state')['state']
   assert s['settings']['language']=='it',s['settings']['language']
   assert s['deviceId']==initial_id
   assert s['timer']['id']==initial_timer
   assert s['timer']['running'] is False
   call(rt,'/api/quit',{'clientId':'language-test'})
   process.wait(timeout=12)
   print('PASS: real backend persists language across restart, preserves timer and device ID; default English.')
  finally:
   if process.poll() is None:
    process.terminate()
    try:process.wait(timeout=3)
    except subprocess.TimeoutExpired:process.kill()

if __name__=='__main__':
 parser=argparse.ArgumentParser();parser.add_argument('--binary',default='dist/fokuszeit-linux');args=parser.parse_args();main(str(Path(args.binary).resolve()))
