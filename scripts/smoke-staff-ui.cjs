// Runs against smoke-staff.py's real API/database; no account or auth responses are mocked.
const assert=require('node:assert/strict');
const fs=require('node:fs/promises');
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const puppeteer=require('puppeteer');
const web='http://localhost:18302',api='http://127.0.0.1:18083';
const maildir=process.env.WOLLY_SMOKE_EMAIL_DIR,dsn=process.env.WOLLY_TEST_DATABASE_URL,rootEmail=process.env.WOLLY_STAFF_ROOT_EMAIL;
const pause=ms=>new Promise(resolve=>setTimeout(resolve,ms));
async function mail(email,subject,exclude=new Set()){
 for(let n=0;n<120;n++){
  const files=(await fs.readdir(maildir,{recursive:true}).catch(()=>[])).filter(name=>name.endsWith('.eml'));
  for(const name of files.reverse()){
   if(exclude.has(name))continue;
   const body=await fs.readFile(path.join(maildir,name),'utf8');
   if(body.startsWith('To: '+email+'\n')&&body.includes('\nSubject: '+subject+'\n'))return {name,body};
  }
  await pause(100);
 }
 throw Error('Timed out waiting for private development email '+subject);
}
async function request(route,body,token){
 const response=await fetch(api+'/api/v1/'+route,{method:body===undefined?'GET':'POST',headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:body===undefined?undefined:JSON.stringify(body)});
 return {status:response.status,value:await response.json()};
}
function adjustChallenge(id){
 assert.match(id,/^[a-f0-9]{64}$/);
 execFileSync('psql',[dsn,'-v','ON_ERROR_STOP=1','-c',`UPDATE accounts.staff_challenges SET expires_at=now()-interval '1 second',created_at=now()-interval '2 minutes' WHERE id='${id}'`],{stdio:'ignore'});
}
(async()=>{
 assert.ok(maildir&&dsn&&rootEmail,'Run through smoke-staff.py with a disposable database');
 const browser=await puppeteer.launch({headless:true});const errors=[];
 function watch(p){p.on('pageerror',e=>errors.push(e.message));p.on('console',m=>{if(m.type()==='error'&&/hydrat|server.rendered/i.test(m.text()))errors.push(m.text())})}
 try{
  const page=await browser.newPage();watch(page);
  let challenge='';page.on('response',async r=>{if(/\/staff\/auth\/email-(challenges|resends)$/.test(r.url())&&r.status()===202){const v=await r.json();challenge=v.data.challengeId}});
  await page.goto(web);await page.waitForSelector('input[name=email]:enabled');assert.equal(new URL(page.url()).pathname,'/sign-in');
  const invitation=await mail(rootEmail,'Invitation to Wolly Back Office');const setupURL=invitation.body.match(/http:\/\/[^\s]+#token=[a-f0-9]{64}/)[0];
  async function setup(p,url){
   await p.goto(url);await p.waitForSelector('input[name=firstName]');assert.equal(new URL(p.url()).hash,'');
   for(const [name,value] of Object.entries({firstName:'Ama',lastName:'Mensah',phoneCountryCode:'+233',phoneNumber:'241234567'}))await p.type(`input[name=${name}]`,value);
   await p.click('form button');await p.waitForSelector('input[name=email]:enabled');assert.equal(new URL(p.url()).pathname,'/sign-in');
   assert.ok(!(await p.browserContext().cookies()).some(c=>c.name==='wolly_staff_session'),'Setup must not sign the user in');
  }
  await setup(page,setupURL);
  await page.type('input[name=email]',rootEmail);await page.click('form button');await page.waitForSelector('input[autocomplete=one-time-code]');
  const firstMail=await mail(rootEmail,'Your Wolly Back Office sign-in code');const firstCode=firstMail.body.match(/\b[0-9]{6}\b/)[0];assert.ok(firstMail.body.includes('15 minutes'));
  async function code(p,value){await p.$eval('input[autocomplete=one-time-code]',(el,value)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}))},value);await p.click('form button')}
  await code(page,firstCode==='000000'?'111111':'000000');await page.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('incorrect'));
  assert.match(challenge,/^[a-f0-9]{64}$/);const oldChallenge=challenge;adjustChallenge(challenge);
  await code(page,firstCode);await page.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('expired'));
  await page.evaluate(()=>{const original=Date.now;Date.now=()=>original()+61000});
  await page.waitForFunction(()=>{const b=[...document.querySelectorAll('button')].find(b=>b.textContent==='Resend code');return b&&!b.disabled});
  await page.evaluate(()=>[...document.querySelectorAll('button')].find(b=>b.textContent==='Resend code').click());
  const secondMail=await mail(rootEmail,'Your Wolly Back Office sign-in code',new Set([firstMail.name]));const secondCode=secondMail.body.match(/\b[0-9]{6}\b/)[0];
  assert.notEqual(challenge,oldChallenge);
  assert.equal((await request('staff/auth/email-verifications',{challengeId:oldChallenge,code:firstCode})).status,422);
  await code(page,secondCode);await page.waitForFunction(()=>document.querySelector('h1')?.textContent.includes('Welcome, Ama'));
  await page.reload();await page.waitForSelector('input[name=email]:enabled'); // invitation form on the protected home
  assert.equal(new URL(page.url()).pathname,'/');
  const staffCookie=(await page.browserContext().cookies()).find(c=>c.name==='wolly_staff_session');assert.ok(staffCookie.httpOnly);assert.ok(!(await page.evaluate(()=>document.cookie)).includes('wolly_staff_session'));
  // The same email has an independent reader account before being invited as staff.
  const colleagueEmail='staff-reader-'+Date.now()+'@example.com';
  const reader=await request('auth/registrations',{firstName:'Reader',lastName:'User',dateOfBirth:'1995-04-12',email:colleagueEmail});assert.equal(reader.status,202);
  const readerMail=await mail(colleagueEmail,'Your Wolly verification code');const readerLogin=await request('auth/email-verifications',{challengeId:reader.value.data.challengeId,code:readerMail.body.match(/\b[0-9]{6}\b/)[0],client:'mobile'});assert.equal(readerLogin.status,200);let readerToken=readerLogin.value.data.sessionToken;
  await page.type('input[name=email]',colleagueEmail);await page.click('form button');await page.waitForFunction(()=>document.querySelector('[role=status]')?.textContent.includes('Invitation queued'));
  await page.type('input[name=email]',colleagueEmail);await page.click('form button');await page.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('pending invitation'));
  const colleagueInvite=await mail(colleagueEmail,'Invitation to Wolly Back Office');const colleagueURL=colleagueInvite.body.match(/http:\/\/[^\s]+#token=[a-f0-9]{64}/)[0];
  const context=await browser.createBrowserContext();const colleague=await context.newPage();watch(colleague);await setup(colleague,colleagueURL);
  await colleague.type('input[name=email]',colleagueEmail);await colleague.click('form button');await colleague.waitForSelector('input[autocomplete=one-time-code]');
  const colleagueMail=await mail(colleagueEmail,'Your Wolly Back Office sign-in code');await code(colleague,colleagueMail.body.match(/\b[0-9]{6}\b/)[0]);await colleague.waitForFunction(()=>document.querySelector('h1')?.textContent.includes('Welcome, Ama'));
  assert.equal(await colleague.$('input[name=email]'),null,'Unprivileged staff must not see the invitation form');
  const customerID=readerLogin.value.data.account.id;
  async function openUsers(p,email){
   await p.goto(web+'/users');await p.waitForSelector('input[name=q]:enabled');await p.type('input[name=q]',email);await p.waitForFunction(()=>!document.querySelector('.user-search button')?.disabled);await p.click('.user-search button');
  }
  await openUsers(page,rootEmail);await page.waitForFunction(()=>[...document.querySelectorAll('[role=status]')].some(el=>el.textContent.includes('No users match')));
  await page.$eval('input[name=q]',(el,value)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}))},colleagueEmail);await page.click('.user-search button');await page.waitForSelector(`button[data-user-id="${customerID}"]`);await page.click(`button[data-user-id="${customerID}"]`);await page.waitForSelector('[aria-label="User profile"]');
  assert.ok(await page.$eval('[aria-label="User profile"]',el=>el.textContent.includes('1995-04-12')&&el.textContent.includes('Reader')));
  async function clickText(p,text){await p.waitForFunction(text=>{const b=[...document.querySelectorAll('button')].find(el=>el.textContent===text);return b&&!b.disabled},{},text);await p.evaluate(text=>[...document.querySelectorAll('button')].find(el=>el.textContent===text).click(),text)}
  async function change(p,action,notice){await clickText(p,action);await p.waitForSelector('[aria-label="Confirm account change"]');await p.type('textarea','Integration support action');await p.click('[aria-label="Confirm account change"] button');await p.waitForFunction(text=>[...document.querySelectorAll('[role=status]')].some(el=>el.textContent===text),{},notice)}
  await change(page,'Activate creator mode','Creator mode activated.');assert.equal((await request('auth/session',undefined,readerToken)).value.data.creatorEnabled,true);
  await change(page,'Deactivate creator mode','Creator mode deactivated.');assert.equal((await request('auth/session',undefined,readerToken)).value.data.creatorEnabled,false);
  await change(page,'Disable account','Account disabled.');assert.equal((await request('auth/session',undefined,readerToken)).status,401);
  assert.equal(await colleague.evaluate(async()=> (await fetch('/api/v1/staff/auth/session')).status),200,'Customer disable must not disable independent staff account');
  await change(page,'Enable account','Account enabled.');assert.equal((await request('auth/session',undefined,readerToken)).status,401,'Re-enable must not resurrect sessions');
  assert.match(customerID,/^[a-f0-9]{64}$/);execFileSync('psql',[dsn,'-v','ON_ERROR_STOP=1','-c',`UPDATE accounts.challenges SET created_at=now()-interval '2 minutes' WHERE email=(SELECT email FROM accounts.users WHERE id='${customerID}')`],{stdio:'ignore'});
  const freshChallenge=await request('auth/email-challenges',{email:colleagueEmail});assert.equal(freshChallenge.status,202);const freshMail=await mail(colleagueEmail,'Your Wolly verification code',new Set([readerMail.name]));const freshLogin=await request('auth/email-verifications',{challengeId:freshChallenge.value.data.challengeId,code:freshMail.body.match(/\b[0-9]{6}\b/)[0],client:'mobile'});assert.equal(freshLogin.status,200);readerToken=freshLogin.value.data.sessionToken;
  // Staff without invitation permission can manage customers; stale states require review.
  await openUsers(colleague,colleagueEmail);await colleague.waitForSelector(`button[data-user-id="${customerID}"]`);await colleague.click(`button[data-user-id="${customerID}"]`);await colleague.waitForSelector('[aria-label="User profile"]');
  const external=await page.evaluate(async id=>{const current=await(await fetch('/api/v1/staff/users/'+id)).json();return(await fetch('/api/v1/staff/users/'+id+'/creator-mode',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({enabled:true,expectedVersion:current.data.version})})).status},customerID);assert.equal(external,200);
  await clickText(colleague,'Activate creator mode');await colleague.click('[aria-label="Confirm account change"] button');await colleague.waitForFunction(()=>[...document.querySelectorAll('[role=alert]')].some(el=>el.textContent.includes('changed since')));
  await clickText(colleague,'Reload profile');await colleague.waitForFunction(()=>[...document.querySelectorAll('button')].some(el=>el.textContent==='Deactivate creator mode'));
  await change(colleague,'Deactivate creator mode','Creator mode deactivated.');assert.equal((await request('auth/session',undefined,readerToken)).value.data.creatorEnabled,false);
  await page.screenshot({path:'/tmp/wolly-customer-directory-desktop.png',fullPage:true});
  await colleague.setViewport({width:390,height:844});assert.equal(await colleague.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);await colleague.screenshot({path:'/tmp/wolly-customer-profile-mobile.png',fullPage:true});
  await colleague.waitForSelector('button[aria-label="Sign out"]:enabled');await colleague.click('button[aria-label="Sign out"]');await colleague.waitForSelector('input[name=email]:enabled');await colleague.goto(web);await colleague.waitForSelector('input[name=email]:enabled');assert.equal(new URL(colleague.url()).pathname,'/sign-in');
  assert.equal((await request('auth/session',undefined,readerToken)).status,200,'Staff logout must preserve the separate reader session');
  await colleague.goto(colleagueURL);await colleague.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('already been accepted'));
  await page.setViewport({width:1440,height:1000});await page.screenshot({path:'/tmp/wolly-staff-desktop.png',fullPage:true});await page.waitForSelector('button[aria-label="Sign out"]:enabled');await page.click('button[aria-label="Sign out"]');await page.waitForFunction(()=>location.pathname==='/sign-in'&&document.querySelector('input[name=email]:enabled'));await page.goto(web);await page.waitForSelector('input[name=email]:enabled');
  assert.deepEqual(errors,[],'Uncaught browser runtime/hydration errors');
  console.log('Back Office passed: private invitation → setup → sign-in → fifteen-minute OTP/retry/expiry/resend → protected session → staff invitations/duplicates → independent same-email reader/staff identities → scoped permissions → customer directory/profile/status/creator controls → stale-state recovery → sign-out/revocation.');
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
