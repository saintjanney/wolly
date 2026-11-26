import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createPublishingClient} from '../src/publishing.ts';
import {proxyAPI} from '../src/proxy.ts';
const draft={id:'a'.repeat(32),ownerId:'owner',editionId:'edition',languageEditionId:'language',deliveryId:'delivery',seriesId:'',seriesName:'',seriesPosition:0,name:'Book',description:'A book',author:'Ama',language:'en',category:'novel',editionLabel:'First',coverId:'',jobId:'',version:2};
test('publishing transports only editable metadata and rejects malformed wire responses',async()=>{
 let sent;const client=createPublishingClient('/api/v1',async(url,init)=>{sent={url,init};return Response.json({data:draft})});
 const saved=await client.saveTitle(draft.id,draft);assert.equal(saved.version,2);const payload=JSON.parse(sent.init.body);assert.equal('ownerId' in payload,false);assert.equal('jobId' in payload,false);assert.equal(payload.version,2);assert.equal(sent.init.credentials,'same-origin');
 const bad=createPublishingClient('/api/v1',async()=>Response.json({data:{...draft,version:'2'}}));await assert.rejects(bad.saveTitle(draft.id,draft),e=>e.code==='invalid_response');
 const conflict=createPublishingClient('/api/v1',async()=>Response.json({error:{code:'stale_version',message:'Reload the draft.'}},{status:409}));await assert.rejects(conflict.saveTitle(draft.id,draft),e=>e.code==='stale_version'&&e.status===409);
});
test('app-scoped proxies reject foreign surface endpoints and cross-origin mutations',async()=>{
 assert.equal((await proxyAPI(new Request('http://wolly.test/api/v1/staff/publishing/reviews'),['staff','publishing','reviews'],'reader','http://upstream.test')).status,404);
 assert.equal((await proxyAPI(new Request('http://wolly.test/api/v1/creator/profile',{method:'POST',headers:{Origin:'https://foreign.test'},body:'{}'}),['creator','profile'],'creator','http://upstream.test')).status,403);
});
test('private file proxies forward only the correct cookie and preserve range responses',async()=>{
 const previous=globalThis.fetch;let forwarded;
 globalThis.fetch=async(url,init)=>{forwarded={url,init};return new Response('%PDF-',{status:206,headers:{'Content-Type':'application/pdf','Content-Range':'bytes 0-4/100','Accept-Ranges':'bytes'}})};
 try{const id='a'.repeat(32);const r=await proxyAPI(new Request(`http://wolly.test/api/v1/reading/books/${id}/content`,{headers:{Cookie:'wolly_staff_session=private-staff; wolly_session=reader-token',Range:'bytes=0-4'}}),['reading','books',id,'content'],'reader','http://upstream.test');assert.equal(r.status,206);assert.equal(r.headers.get('content-range'),'bytes 0-4/100');assert.equal(forwarded.init.headers.get('Cookie'),'wolly_session=reader-token');assert.equal(forwarded.init.headers.get('Range'),'bytes=0-4');assert.equal(r.headers.get('cache-control'),'no-store');assert.equal(await r.text(),'%PDF-');}finally{globalThis.fetch=previous;}
});
