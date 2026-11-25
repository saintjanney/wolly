// Reproduce extension mutations before hydration without changing any account data.
const assert=require('node:assert/strict');
const puppeteer=require('puppeteer');
const origin=process.env.WOLLY_BACKOFFICE_URL??'http://localhost:3002';
(async()=>{
 const browser=await puppeteer.launch({headless:true});
 try{
  for(const mode of ['clean','grammarly-body','nested-control']){
   const page=await browser.newPage();const warnings=[],errors=[];
   page.on('console',message=>{if(message.type()==='error'&&/hydrat|server.rendered/i.test(message.text()))warnings.push(message.text())});
   page.on('pageerror',error=>errors.push(error.message));
   if(mode!=='clean')await page.evaluateOnNewDocument(mode=>{
    function inject(){
     const element=mode==='grammarly-body'?document.body:document.querySelector('input[name=email]');
     if(!element)return false;
     if(mode==='grammarly-body'){
      element.setAttribute('data-new-gr-c-s-check-loaded','14.1169.0');
      element.setAttribute('data-gr-ext-installed','');
     }else element.setAttribute('data-test-hydration-mismatch','nested-element');
     return true;
    }
    if(!inject()){const observer=new MutationObserver(()=>{if(inject())observer.disconnect()});observer.observe(document,{childList:true,subtree:true})}
   },mode);
   await page.goto(origin+'/sign-in');await page.waitForSelector('input[name=email]:enabled');
   assert.deepEqual(errors,[],mode+': unexpected browser runtime errors');
   const expected=mode==='nested-control'||(mode==='grammarly-body'&&process.env.WOLLY_EXPECT_BODY_MISMATCH==='1');
   assert.equal(warnings.length>0,expected,mode+': unexpected hydration warning result');
   if(mode==='grammarly-body'){
    assert.equal(await page.$eval('body',el=>el.getAttribute('data-new-gr-c-s-check-loaded')),'14.1169.0');
    // Verify the hydrated controlled input actually works, without requesting an OTP.
    await page.type('input[name=email]','hydration-check@example.com');
    assert.equal(await page.$eval('input[name=email]',el=>el.value),'hydration-check@example.com');
   }
   console.log(mode+': '+(expected?'expected mismatch detected':'hydrated without warnings'));
   await page.close();
  }
 }finally{await browser.close()}
})().catch(error=>{console.error(error);process.exitCode=1});
