import {ApiError} from './errors.ts';
import type {ChallengeEnvelope,Staff,StaffEnvelope,StaffInvitationEnvelope,StaffInviteRequest,StaffSetupRequest,StaffSetupEnvelope,StaffVerificationEnvelope,LogoutEnvelope,StaffCustomerSummary,StaffCustomerDetails,StaffCustomersEnvelope,StaffCustomerEnvelope,StaffCustomerStateRequest} from './generated.ts';
export type {StaffCustomerSummary,StaffCustomerDetails,StaffCustomersEnvelope,StaffCustomerEnvelope,StaffCustomerStateRequest,Staff,StaffEnvelope,StaffInvitationEnvelope,StaffInviteRequest,StaffSetupRequest,StaffSetupEnvelope,StaffVerificationEnvelope} from './generated.ts';
function object(v:unknown):v is Record<string,unknown>{return typeof v==='object'&&v!==null}
function staff(v:unknown):v is Staff{return object(v)&&['id','email','firstName','lastName','phoneCountryCode','phoneNumber'].every(k=>typeof v[k]==='string')&&typeof v.emailVerified==='boolean'&&typeof v.canInvite==='boolean'}
export function createStaffClient(baseUrl='/api/v1',transport:typeof fetch=fetch){
 async function request<T>(path:string,body:unknown,valid:(v:unknown,envelope:Record<string,unknown>)=>boolean,signal?:AbortSignal):Promise<T>{
  const r=await transport(`${baseUrl.replace(/\/$/,'')}/staff/${path}`,{method:body===undefined?'GET':'POST',credentials:'same-origin',headers:{Accept:'application/json',...(body===undefined?{}:{'Content-Type':'application/json'})},body:body===undefined?undefined:JSON.stringify(body),cache:'no-store',signal:signal??AbortSignal.timeout(10000)});
  let value:unknown;try{value=await r.json()}catch{throw new ApiError(r.ok?502:r.status,'invalid_response','The staff service returned an unreadable response. Please retry.')}
  if(!r.ok){const error=object(value)&&object(value.error)?value.error:{};throw new ApiError(r.status,typeof error.code==='string'?error.code:'request_failed',typeof error.message==='string'?error.message:'Staff service unavailable. Please retry.')}
  if(!object(value)||!valid(value.data,value))throw new ApiError(502,'invalid_response','Invalid staff response. Please retry.');return value as T;
 }
 const challenge=(v:unknown)=>object(v)&&typeof v.challengeId==='string'&&v.challengeId.length>0&&v.expiresInSeconds===900;
 const invitation=(v:unknown)=>object(v)&&typeof v.id==='string'&&typeof v.email==='string'&&typeof v.expiresAt==='string';
 const customer=(v:unknown)=>object(v)&&['id','firstName','lastName','email','joinedAt'].every(k=>typeof v[k]==='string')&&typeof v.enabled==='boolean'&&typeof v.creatorEnabled==='boolean'&&Number.isSafeInteger(v.version)&&Number(v.version)>0;
 const detail=(v:unknown)=>customer(v)&&object(v)&&['dateOfBirth','phoneNumber','phoneCountry','accountId','readerProfileId','profileName'].every(k=>typeof v[k]==='string')&&typeof v.emailVerified==='boolean';
 return {
  listUsers:(q='',cursor='',limit=25,signal?:AbortSignal)=>request<StaffCustomersEnvelope>('users?'+new URLSearchParams({q,cursor,limit:String(limit)}),undefined,(v,e)=>Array.isArray(v)&&v.every(customer)&&object(e.page)&&typeof e.page.nextCursor==='string',signal),
  user:(id:string,signal?:AbortSignal)=>request<StaffCustomerEnvelope>('users/'+encodeURIComponent(id),undefined,detail,signal),
  setUserStatus:(id:string,body:StaffCustomerStateRequest)=>request<StaffCustomerEnvelope>('users/'+encodeURIComponent(id)+'/status',body,detail),
  setCreatorMode:(id:string,body:StaffCustomerStateRequest)=>request<StaffCustomerEnvelope>('users/'+encodeURIComponent(id)+'/creator-mode',body,detail),
  invite:(body:StaffInviteRequest)=>request<StaffInvitationEnvelope>('invitations',body,invitation),
  inspectInvitation:(token:string,signal?:AbortSignal)=>request<StaffInvitationEnvelope>('invitations/inspect',{token},invitation,signal),
  acceptInvitation:(body:StaffSetupRequest)=>request<StaffSetupEnvelope>('invitations/accept',body,v=>object(v)&&v.accountCreated===true),
  signIn:(email:string)=>request<ChallengeEnvelope>('auth/email-challenges',{email},challenge),
  resend:(challengeId:string)=>request<ChallengeEnvelope>('auth/email-resends',{challengeId},challenge),
  verify:(challengeId:string,code:string)=>request<StaffVerificationEnvelope>('auth/email-verifications',{challengeId,code},v=>object(v)&&staff(v.staff)&&v.expiresInSeconds===28800),
  session:(signal?:AbortSignal)=>request<StaffEnvelope>('auth/session',undefined,staff,signal),
  logout:()=>request<LogoutEnvelope>('auth/logout',{},v=>object(v)&&v.signedOut===true),
 };
}
