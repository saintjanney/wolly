// Browser account + reader checks against built apps and a controlled HTTP API fixture.
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {createServer} = require('node:http');
const assert = require('node:assert/strict');
const puppeteer = require('puppeteer');
(async () => {
 const account={id:'user-1',firstName:'Ama',lastName:'Mensah',dateOfBirth:'1995-04-12',email:'ama@example.com',phoneNumber:'',phoneCountry:'',accountId:'personal-1',readerProfileId:'reader-1',emailVerified:true,creatorEnabled:false};
 let current,signed,resends,failLogout,offline;
 const failures=[];
 const mode=process.env.WOLLY_SMOKE_MODE==='development'?'dev':'start';
 const api=createServer(async(req,res)=>{
  try {
   let raw='';for await(const chunk of req)raw+=chunk;
   const body=JSON.parse(raw||'{}');const path=req.url;let status=200,data;
   if(offline){status=503;data={error:{code:'service_unavailable',message:'Account service unavailable'}}}
   else if(path.endsWith('/session')){const valid=signed&&req.headers.cookie?.includes('wolly_session=fixture');status=valid?200:401;data=valid?{data:account}:{error:{code:'unauthenticated',message:'Sign in'}}}
   else if(path.endsWith('/registrations')){assert.equal(body.firstName,'Ama');assert.equal(body.lastName,'Mensah');assert.equal(body.dateOfBirth,'1995-04-12');assert.equal(body.email,'ama@example.com');assert.equal(body.phoneCountry,'GH');assert.equal(body.phoneNumber,'+233241234567');current='registration';status=202;data={data:{challengeId:current,expiresInSeconds:600}}}
   else if(path.endsWith('/email-challenges')){assert.equal(body.email,'ama@example.com');status=202;data={data:{challengeId:current,expiresInSeconds:600}}}
   else if(path.endsWith('/email-resends')){assert.equal(body.challengeId,current);current='renewed-'+(++resends);status=202;data={data:{challengeId:current,expiresInSeconds:resends===1?1:600}}}
   else if(path.endsWith('/email-verifications')){
    assert.equal(body.challengeId,current);assert.equal(body.client,'web');
    if(body.code==='000000'){status=422;data={error:{code:'invalid_otp',message:'The code is incorrect. Please try again.'}}}
    else if(body.code==='222222'){status=422;data={error:{code:'otp_expired',message:'Your code has expired. Request a new code.'}}}
    else{assert.equal(body.code,'123456');signed=true;res.setHeader('Set-Cookie','wolly_session=fixture; HttpOnly; Path=/; SameSite=Strict');data={data:{account,expiresInSeconds:28800}}}
   }else if(path.endsWith('/logout')){
    if(failLogout){status=503;data={error:{code:'service_unavailable',message:'Please retry sign out.'}}}
    else{signed=false;res.setHeader('Set-Cookie','wolly_session=; Max-Age=0; HttpOnly; Path=/; SameSite=Strict');data={data:{signedOut:true}}}
   }else throw Error('Unexpected API path '+path);
   res.writeHead(status,{'Content-Type':'application/json','Cache-Control':'no-store'});res.end(JSON.stringify(data));
  }catch(error){failures.push(error);res.writeHead(500);res.end('{}')}
 });
 await new Promise(resolve=>api.listen(18502,'127.0.0.1',resolve));
 let browser;
 try {
  browser=await puppeteer.launch({headless:true});
  for(const [app,port] of [['storefront',18500],['creator-hub',18501]].filter(([name])=>!process.env.WOLLY_SMOKE_WEB_APP||name===process.env.WOLLY_SMOKE_WEB_APP)){
   current='first';signed=false;resends=0;failLogout=false;offline=false;
   const server=spawn(process.execPath,['node_modules/next/dist/bin/next',mode,'apps/'+app,'--port',String(port)],{stdio:'ignore',detached:true,env:{...process.env,WOLLY_API_ORIGIN:'http://127.0.0.1:18502'}});
   const page=await browser.newPage();
   const browserErrors=[];
   page.on('pageerror',error=>{browserErrors.push(error.message);console.error('Browser runtime error:',error.message)});
   try {
    const origin=`http://localhost:${port}`;
    for(let i=0;i<100;i++){try{if((await fetch(origin+'/sign-in')).ok)break}catch{}await new Promise(r=>setTimeout(r,100))}
    await page.evaluateOnNewDocument(()=>{const original=window.setTimeout;window.setTimeout=(fn,ms,...args)=>original(fn,ms===1000?10:ms,...args)});
    async function welcome(){await page.waitForFunction(()=>document.querySelector('h1')?.textContent.includes('Welcome, Ama'));if(app==='storefront')assert.equal(new URL(page.url()).pathname,'/reader')}
    async function logout(){if(app==='storefront')await page.click('button[aria-label="Sign out"]');else await page.click('button');await page.waitForSelector('input[name=email]')}
    async function enter(code){await page.$eval('input[autocomplete=one-time-code]',(el,value)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}))},code);await page.click('form button')}
    if(app==='storefront'){
     await page.goto(origin+'/reader/store');await page.waitForSelector('input[name=email]');assert.equal(new URL(page.url()).pathname,'/sign-in');
    }else await page.goto(origin+'/sign-in');
    await page.waitForSelector('input[name=email]');assert.equal(await page.$('input[name=firstName]'),null);
    await page.type('input[name=email]','ama@example.com');await page.click('form button');await page.waitForSelector('input[autocomplete=one-time-code]');
    await enter('000000');await page.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('incorrect'));assert.equal(await page.$eval('form button',el=>el.disabled),false);
    await enter('222222');await page.waitForFunction(()=>document.querySelector('form button')?.disabled&&document.querySelector('[role=alert]')?.textContent.includes('expired'));
    async function resend(){await page.waitForFunction(()=>{const b=document.querySelectorAll('form button')[1];return b&&!b.disabled});await page.evaluate(()=>document.querySelectorAll('form button')[1].click())}
    await resend();await page.waitForFunction(()=>document.querySelector('[role=status]')?.textContent.includes('Code expires in'));await page.waitForFunction(()=>document.querySelector('[role=status]')?.textContent.includes('Your code has expired'));assert.equal(await page.$eval('form button',el=>el.disabled),true);
    await resend();await page.waitForFunction(()=>!document.querySelector('form button')?.disabled);await enter('123456');await welcome();await page.reload();await welcome();
    if(app==='storefront'){
     await page.click('nav a[href="/reader/store"]');await page.waitForFunction(()=>document.querySelector('h1')?.textContent==='Store');
     assert.equal(await page.$eval('nav a[aria-current=page]',el=>el.textContent.includes('Store')),true);
     await page.setViewport({width:390,height:844});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
     await page.screenshot({path:'/tmp/wolly-web-reader-store.png',fullPage:true});
     failLogout=true;await page.click('button[aria-label="Sign out"]');await page.waitForFunction(()=>document.querySelector('[role=alert]')?.textContent.includes('retry sign out'));assert.equal(new URL(page.url()).pathname,'/reader/store');failLogout=false;
     offline=true;await page.reload();await page.waitForFunction(()=>document.querySelector('h1')?.textContent.includes('reconnect'));assert.equal(new URL(page.url()).pathname,'/reader/store');offline=false;await page.click('button');await page.waitForFunction(()=>document.querySelector('h1')?.textContent==='Store');
    }
    await logout();
    if(app==='storefront'){
     await page.goBack();await page.waitForFunction(()=>location.pathname==='/sign-in'&&document.querySelector('input[name=email]'));assert.equal(new URL(page.url()).pathname,'/sign-in');
     await page.goto(origin+'/reader');await page.waitForSelector('input[name=email]');assert.equal(new URL(page.url()).pathname,'/sign-in');
    }
    await page.goto(origin+'/register');await page.waitForSelector('input[name=firstName]');
    for(const [name,value] of Object.entries({firstName:'Ama',lastName:'Mensah',dateOfBirth:'1995-04-12',email:'ama@example.com',phoneNumber:'+233241234567'}))await page.$eval(`input[name=${name}]`,(el,value)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}))},value);
    await page.select('select[name=phoneCountry]','GH');await page.click('form button');await page.waitForSelector('input[autocomplete=one-time-code]');await enter('123456');await welcome();
    if(app==='storefront'){
     await page.setViewport({width:1440,height:1000});await page.screenshot({path:'/tmp/wolly-web-reader-library.png',fullPage:true});
     await page.goto(origin+'/sign-in?next=https://example.com');await welcome();
     await page.goto(origin+'/sign-in?next=/reader/store');await page.waitForFunction(()=>document.querySelector('h1')?.textContent==='Store');
     signed=false;await page.reload();await page.waitForSelector('input[name=email]');assert.equal(new URL(page.url()).pathname,'/sign-in');
    }else await logout();
    if(mode!=='dev')await page.waitForNetworkIdle();
    assert.deepEqual(browserErrors,[], 'Browser runtime or hydration errors');
    assert.deepEqual(failures,[]);
    console.log(app+' ('+mode+'): account flow, OTP recovery, session restoration and logout passed'+(app==='storefront'?'; reader redirects, store, mobile layout, protected pages, outage recovery and safe destinations passed':''));
   }finally{await page.close();process.kill(-server.pid,'SIGTERM');if(server.exitCode===null)await once(server,'exit')}
  }
 }finally{if(browser)await browser.close();await new Promise(resolve=>{api.close(resolve);api.closeAllConnections()})}
})().catch(error=>{console.error(error);process.exitCode=1});
