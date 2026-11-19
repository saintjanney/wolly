import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createAccountClient,ApiError} from '../src/index.ts';
const account={id:'user-1',firstName:'Ama',lastName:'Mensah',dateOfBirth:'1995-04-12',email:'ama@example.com',phoneNumber:'',phoneCountry:'',accountId:'personal-1',readerProfileId:'reader-1',emailVerified:true,creatorEnabled:false};
test('account methods use cookie authentication and the versioned HTTP contract',async()=>{
 const seen=[];
 const client=createAccountClient('/api/v1/',async(url,init)=>{
  assert.equal(init.credentials,'same-origin');assert.equal(init.cache,'no-store');assert.equal(init.headers.Authorization,undefined);
  seen.push([url,init.method,init.body&&JSON.parse(init.body)]);
  const data=url.endsWith('session')?account:url.endsWith('verifications')?{account,expiresInSeconds:28800}:url.endsWith('logout')?{signedOut:true}:{challengeId:'challenge-1',expiresInSeconds:600};
  return Response.json({data});
 });
 await client.register({firstName:account.firstName,lastName:account.lastName,dateOfBirth:account.dateOfBirth,email:account.email});
 await client.signIn(account.email);await client.resend('challenge-1');
 assert.deepEqual((await client.verify('challenge-1','123456')).data.account,account);
 assert.deepEqual((await client.session()).data,account);await client.logout();
 assert.deepEqual(seen.map(x=>[x[0],x[1]]),['registrations','email-challenges','email-resends','email-verifications','session','logout'].map(x=>['/api/v1/auth/'+x,x==='session'?'GET':'POST']));
 assert.deepEqual(seen[3][2],{challengeId:'challenge-1',code:'123456',client:'web'});
 assert.deepEqual(seen[5][2],{});
});
test('preserves OTP recovery and session denial error codes',async()=>{
 for(const code of ['invalid_otp','otp_expired','otp_attempts_exceeded','unauthenticated']){
  const client=createAccountClient('/api/v1',async()=>Response.json({error:{code,message:'Try again'}},{status:code==='unauthenticated'?401:422}));
  await assert.rejects(client.verify('challenge-1','123456'),e=>e instanceof ApiError&&e.code===code&&e.message==='Try again');
 }
});
test('rejects malformed account, challenge, logout and non-JSON responses',async()=>{
 for(const operation of [c=>c.session(),c=>c.signIn(account.email),c=>c.logout(),c=>c.verify('challenge-1','123456')]){
  await assert.rejects(operation(createAccountClient('/api/v1',async()=>Response.json({data:{}}))),e=>e.code==='invalid_response');
 }
 await assert.rejects(createAccountClient('/api/v1',async()=>new Response('offline',{status:502})).session(),e=>e instanceof ApiError&&e.status===502);
});
