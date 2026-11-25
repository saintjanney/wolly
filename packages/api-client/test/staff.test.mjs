import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createStaffClient,ApiError} from '../src/index.ts';
const staff={id:'staff-1',email:'staff@example.com',firstName:'Ama',lastName:'Mensah',phoneCountryCode:'+233',phoneNumber:'241234567',emailVerified:true,canInvite:false};
test('staff API uses independent endpoints and cookie sessions with fifteen-minute codes',async()=>{
 const calls=[];const client=createStaffClient('/api/v1/',async(url,init)=>{
  assert.equal(init.credentials,'same-origin');assert.equal(init.headers.Authorization,undefined);calls.push([url,init.body&&JSON.parse(init.body)]);
  let data;if(url.endsWith('/session'))data=staff;else if(url.endsWith('/email-verifications'))data={staff,expiresInSeconds:28800};else if(url.endsWith('/accept'))data={accountCreated:true};else if(url.endsWith('/logout'))data={signedOut:true};else if(url.includes('/invitations'))data={id:'invite-1',email:staff.email,expiresAt:'2026-11-27T00:00:00Z'};else data={challengeId:'staff-code-1',expiresInSeconds:900};return Response.json({data});
 });
 await client.invite({email:staff.email,canInvite:false});await client.inspectInvitation('private-token');await client.acceptInvitation({token:'private-token',firstName:'Ama',lastName:'Mensah',phoneCountryCode:'+233',phoneNumber:'241234567'});
 assert.equal((await client.signIn(staff.email)).data.expiresInSeconds,900);await client.resend('staff-code-1');assert.equal((await client.verify('staff-code-1','123456')).data.staff.id,staff.id);assert.equal((await client.session()).data.id,staff.id);await client.logout();
 assert.ok(calls.every(([url])=>url.startsWith('/api/v1/staff/')));assert.deepEqual(calls[5][1],{challengeId:'staff-code-1',code:'123456'});
});
test('staff client preserves duplicate email, OTP and permission errors and rejects reader DTOs',async()=>{
 for(const [status,code] of [[409,'staff_email_exists'],[422,'otp_expired'],[422,'otp_attempts_exceeded'],[403,'staff_invite_forbidden']]){
  const client=createStaffClient('/api/v1',async()=>Response.json({error:{code,message:'Please retry'}},{status}));await assert.rejects(client.signIn(staff.email),e=>e instanceof ApiError&&e.status===status&&e.code===code);
 }
 await assert.rejects(createStaffClient('/api/v1',async()=>Response.json({data:{challengeId:'reader-code',expiresInSeconds:600}})).signIn(staff.email),e=>e.code==='invalid_response');
 await assert.rejects(createStaffClient('/api/v1',async()=>Response.json({data:{accountId:'reader-account'}})).session(),e=>e.code==='invalid_response');
});
test('customer administration encodes queries and preserves versions and explicit state',async()=>{
 const summary={id:'a'.repeat(64),firstName:'Reader',lastName:'User',email:'reader@example.com',enabled:true,creatorEnabled:false,joinedAt:'2026-11-25T00:00:00Z',version:1};
 const detail={...summary,dateOfBirth:'1995-04-12',phoneNumber:'',phoneCountry:'',accountId:'account-1',readerProfileId:'profile-1',profileName:'Reader',emailVerified:true};
 const calls=[];const client=createStaffClient('/api/v1',async(url,init)=>{calls.push([url,init]);return Response.json(url.includes('?')?{data:[summary],page:{nextCursor:''}}:{data:detail})});
 assert.equal((await client.listUsers('name & email','',25)).data.length,1);assert.ok(calls[0][0].includes('q=name+%26+email'));assert.equal((await client.user(summary.id)).data.dateOfBirth,detail.dateOfBirth);
 await client.setUserStatus(summary.id,{enabled:false,expectedVersion:1,reason:'Support request'});assert.deepEqual(JSON.parse(calls[2][1].body),{enabled:false,expectedVersion:1,reason:'Support request'});assert.ok(calls[2][0].endsWith('/status'));
 await client.setCreatorMode(summary.id,{enabled:true,expectedVersion:2});assert.ok(calls[3][0].endsWith('/creator-mode'));
 await assert.rejects(createStaffClient('/api/v1',async()=>Response.json({data:[summary]})).listUsers(),e=>e.code==='invalid_response');
 await assert.rejects(createStaffClient('/api/v1',async()=>Response.json({error:{code:'user_state_conflict',message:'Reload first'}},{status:409})).setUserStatus(summary.id,{enabled:false,expectedVersion:1}),e=>e.code==='user_state_conflict');
});
