const {chromium}=require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const fs=require('fs'),assert=require('assert');
const base=require('path').join(__dirname,'..','web')+require('path').sep;
const qaDir=process.env.FOKUSZEIT_QA_OUTPUT || require('os').tmpdir();
const executablePath=process.env.CHROMIUM_EXECUTABLE || undefined;
async function exercise(supported){
 const browser=await chromium.launch({executablePath,headless:true,args:['--no-sandbox']});const page=await browser.newPage({viewport:{width:1200,height:780}});await page.addInitScript(()=>{window.close=()=>{};});
 let state={version:1,revision:1,timer:{id:'test',mode:'countdown',phase:'focus',durationMs:3000000,elapsedMs:600000,running:false,round:1,completedFocus:0,subject:'MATH255 · Differentialgleichungen',startedAt:new Date().toISOString(),completed:false},settings:{countdownMinutes:50,focusMinutes:25,shortBreakMinutes:5,longBreakMinutes:15,rounds:4,dailyGoalMinutes:120,sound:false,volume:60,theme:'light',autoStartBreaks:false,autoStartFocus:false},tasks:[],notes:'',history:[],daily:{},subjects:['Lernen']};
 const actions=[],windowCalls=[],allCalls=[],errors=[];let wm={supported,mode:'normal',alwaysOnTop:false};let eventSeq=0;
 const respond=(extra={})=>JSON.stringify({state,savedAt:new Date().toISOString(),now:new Date().toISOString(),eventSeq,...extra});
 page.on('pageerror',e=>errors.push(e.message));
 await page.route('http://fokus.local/**',async route=>{const req=route.request(),u=new URL(req.url()),path=u.pathname;
  if(path==='/api/state')return route.fulfill({contentType:'application/json',body:respond()});
  if(path==='/api/window'){
    if(req.method()==='POST'){const data=req.postDataJSON();windowCalls.push(data);allCalls.push('window');wm={supported,mode:data.mode,alwaysOnTop:supported&&data.alwaysOnTop};}
    return route.fulfill({contentType:'application/json',body:JSON.stringify(wm)});
  }
  if(path==='/api/quit'){allCalls.push('quit');state.timer.running=false;return route.fulfill({contentType:'application/json',body:JSON.stringify({ok:true,saved:true})});}
  if(path==='/api/action'){const data=req.postDataJSON();actions.push(data.action);allCalls.push(data.action);state.revision++;let extra={};if(data.action==='start')state.timer.running=true;if(data.action==='pause')state.timer.running=false;if(data.action==='reset_prepare'){state.timer.running=false;extra.resetChallenge='once';}if(data.action==='reset_confirm'){state.timer.elapsedMs=0;state.timer.running=false;state.timer.startedAt='';}if(data.action==='notes')state.notes=data.notes;return route.fulfill({contentType:'application/json',body:respond(extra)});}
  if(path==='/api/events')return route.fulfill({contentType:'text/event-stream',body:':ready\n\n'});
  if(path==='/api/heartbeat')return route.fulfill({contentType:'application/json',body:'{}'});
  const file=path==='/'?'index.html':path.slice(1);return fs.existsSync(base+file)?route.fulfill({contentType:file.endsWith('.css')?'text/css':file.endsWith('.js')?'application/javascript':'text/html',body:fs.readFileSync(base+file)}):route.fulfill({status:404,body:'missing'});
 });
 await page.goto('http://fokus.local/?token=test');await page.waitForFunction(()=>document.querySelector('#save-status').textContent.includes('Gespeichert'));
 await page.evaluate(()=>window.timerNodeBefore=document.querySelector('#timer-value'));
 await page.locator('#toggle-timer').click();await page.waitForFunction(()=>document.querySelector('#toggle-timer span').textContent==='Pausieren');
 const before=actions.slice();await page.locator('#mini-toggle').click();await page.waitForFunction(()=>document.body.classList.contains('mini-mode')&&!document.querySelector('#mini-enlarge').disabled);await page.setViewportSize({width:380,height:290});
 assert.deepStrictEqual(actions,before,'mini entry sends timer action');assert.equal(state.timer.running,true);assert.equal(state.timer.elapsedMs,600000);assert.equal(await page.evaluate(()=>window.timerNodeBefore===document.querySelector('#timer-value')),true);
 const geometry=await page.evaluate(()=>Object.fromEntries(['#toggle-timer','#reset-timer','#mini-enlarge','#pin-toggle','#mini-save-status'].map(s=>{const r=document.querySelector(s).getBoundingClientRect();return[s,{x:r.x,y:r.y,width:r.width,height:r.height,bottom:r.bottom}]})));
 for(const [key,r]of Object.entries(geometry)){assert(r.bottom<=291,`${key} bottom ${r.bottom}`);assert(r.x>=0&&r.x+r.width<=381,`${key} width`);}
 await page.screenshot({path:`${qaDir}/fokus-mini-${supported?'native':'fallback'}-380.png`});
 if(supported){await page.locator('#pin-toggle').click();await page.waitForFunction(()=>document.querySelector('#pin-toggle').getAttribute('aria-pressed')==='true');assert.equal(wm.alwaysOnTop,true);}else{assert.equal(await page.locator('#pin-toggle').isDisabled(),true);assert.equal(await page.locator('#pin-toggle').getAttribute('aria-pressed'),'false');assert((await page.locator('#toast').textContent()).includes('manuell anpassen'));}
 await page.setViewportSize({width:320,height:230});await page.screenshot({path:`${qaDir}/fokus-mini-${supported?'native':'fallback'}-320.png`});
 const tiny=await page.evaluate(()=>({scrollH:document.documentElement.scrollHeight,innerH:innerHeight,scrollW:document.documentElement.scrollWidth,innerW:innerWidth,bottom:document.querySelector('#toggle-timer').getBoundingClientRect().bottom}));assert(tiny.scrollH<=tiny.innerH,JSON.stringify(tiny));assert(tiny.scrollW<=tiny.innerW,JSON.stringify(tiny));assert(tiny.bottom<230);
 if(supported){
  await page.locator('#reset-timer').click();let resetCount=actions.filter(x=>x==='reset_prepare').length;assert.equal(resetCount,0);await page.screenshot({path:qaDir+'/fokus-mini-confirm-1.png'});
  let box=await page.locator('#confirm-cancel').boundingBox();assert(box.y+box.height<=230,'first cancel clipped');
  await page.locator('#confirm-accept').click();await page.waitForFunction(()=>document.querySelector('#confirm-step').textContent.includes('2 VON 2'));assert(!actions.includes('reset_confirm'));
  await page.screenshot({path:qaDir+'/fokus-mini-confirm-2.png'});box=await page.locator('#confirm-accept').boundingBox();assert(box.y+box.height<=230,'second confirm clipped');
  await page.keyboard.press('Escape');assert.equal(await page.evaluate(()=>document.body.classList.contains('mini-mode')),true,'Esc inside modal exited mini');assert.equal(state.timer.elapsedMs,600000);
 }
 const beforeExit=actions.slice();await page.keyboard.press('Escape');await page.waitForFunction(()=>!document.body.classList.contains('mini-mode')&&!document.querySelector('#mini-toggle').disabled);assert.deepStrictEqual(actions,beforeExit,'mini exit sends timer action');assert.equal(wm.alwaysOnTop,false,'normal window remains pinned');
 await page.setViewportSize({width:800,height:400});await page.screenshot({path:`${qaDir}/fokus-normal-${supported?'native':'fallback'}-800.png`});const normalbox=await page.locator('#toggle-timer').boundingBox();assert(normalbox.y+normalbox.height<=400,'normal800x400 start clipped');assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false);
 await page.keyboard.press('m');await page.waitForFunction(()=>document.body.classList.contains('mini-mode')&&!document.querySelector('#mini-enlarge').disabled);const clientBefore=windowCalls.at(-1).clientId;const postCount=windowCalls.length;await page.reload();await page.waitForFunction(()=>document.body.classList.contains('mini-mode'));assert.equal(windowCalls.length,postCount,'reload resized nativewindow');assert.equal(await page.evaluate(()=>sessionStorage.getItem('fokuszeit-client-id')),clientBefore);
 await page.keyboard.press('m');await page.waitForFunction(()=>!document.body.classList.contains('mini-mode')&&!document.querySelector('#mini-toggle').disabled);
 await page.locator('.settings-trigger').first().click();await page.locator('#quit-app').click();await page.locator('#closed-panel').waitFor({state:'visible'});assert.equal(await page.title(),'Geschlossen – Fokuszeit');assert.equal(allCalls.at(-1),'quit');if(supported)assert.equal(allCalls.at(-2),'window','quit did not register normal native window');
 assert.deepStrictEqual(errors,[]);console.log(JSON.stringify({supported,geometry,tiny,windowCalls:windowCalls.length,actions,errors}));await browser.close();
}
(async()=>{await exercise(true);await exercise(false)})();
