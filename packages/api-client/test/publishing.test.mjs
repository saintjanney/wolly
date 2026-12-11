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
test('title delete and review withdrawal retain concurrency proofs and use scoped methods',async()=>{
 const calls=[];const deleted={id:draft.id,deleted:true};const client=createPublishingClient('/api/v1',async(url,init)=>{calls.push({url,init});return Response.json({data:deleted})});
 const proof={version:3,reviewId:'review',reviewVersion:2,publicationId:'publication',publicationVersion:1,confirmation:'DELETE'};
 assert.deepEqual(await client.deleteTitle(draft.id,proof),deleted);assert.equal(calls[0].init.method,'DELETE');assert.deepEqual(JSON.parse(calls[0].init.body),proof);
 const invalid=createPublishingClient('/api/v1',async()=>Response.json({data:{id:draft.id,deleted:false}}));await assert.rejects(invalid.deleteTitle(draft.id,proof),e=>e.code==='invalid_response');
 const denied=await proxyAPI(new Request('http://wolly.test/api/v1/auth/logout',{method:'DELETE',headers:{Origin:'http://wolly.test'}}),['auth','logout'],'creator','http://upstream.test');assert.equal(denied.status,404);
 const foreign=await proxyAPI(new Request('http://wolly.test/api/v1/creator/titles/'+draft.id,{method:'DELETE',headers:{Origin:'https://foreign.test'},body:JSON.stringify(proof)}),['creator','titles',draft.id],'creator','http://upstream.test');assert.equal(foreign.status,403);
});
test('shared title and content version clients validate authors and keep ownership out of requests',async()=>{
 const title={id:'a'.repeat(32),name:'Harbour',description:'Shared description',authors:['Ama','Kofi'],genre:'Fiction',version:1};let sent;
 const client=createPublishingClient('/api/v1',async(url,init)=>{sent={url,init};return Response.json({data:title})});assert.deepEqual(await client.saveWork(title),title);assert.ok(sent.url.endsWith('/creator/works/'+title.id));assert.equal(JSON.parse(sent.init.body).authors.length,2);
 const malformed=createPublishingClient('/api/v1',async()=>Response.json({data:{...title,authors:'Ama'}}));await assert.rejects(malformed.saveWork(title),e=>e.code==='invalid_response');
 const previous=globalThis.fetch;globalThis.fetch=async()=>Response.json({data:{}});try{const r=await proxyAPI(new Request('http://wolly.test/api/v1/creator/works/'+title.id+'/contents',{method:'POST',headers:{Origin:'http://wolly.test'},body:'{}'}),['creator','works',title.id,'contents'],'creator','http://upstream.test');assert.equal(r.status,200);const denied=await proxyAPI(new Request('http://wolly.test/api/v1/creator/works'),['creator','works'],'reader','http://upstream.test');assert.equal(denied.status,404)}finally{globalThis.fetch=previous}
});
