'use client';
import {useEffect,useRef,useState,type FormEvent} from 'react';
import {createStaffClient,type StaffInvitationEnvelope} from '@wolly/api-client';
const api=createStaffClient();
export function AcceptInvitation(){
 const token=useRef('');const [invitation,setInvitation]=useState<StaffInvitationEnvelope['data']|null>(null);
 const [loading,setLoading]=useState(true),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>{
  // Fragment secrets never reach the web server, access logs or query strings.
  if(!token.current){token.current=new URLSearchParams(window.location.hash.slice(1)).get('token')??'';window.history.replaceState(null,'',window.location.pathname)}
  const controller=new AbortController();
  if(!token.current){setError('Open the complete account setup link from your invitation email.');setLoading(false);return}
  api.inspectInvitation(token.current,controller.signal).then(v=>{if(!controller.signal.aborted)setInvitation(v.data)}).catch(e=>{if(!controller.signal.aborted)setError(e instanceof Error?e.message:'Unable to read this invitation.')}).finally(()=>{if(!controller.signal.aborted)setLoading(false)});
  return()=>controller.abort();
 },[]);
 async function submit(e:FormEvent<HTMLFormElement>){e.preventDefault();const f=new FormData(e.currentTarget);setBusy(true);setError('');try{await api.acceptInvitation({token:token.current,firstName:String(f.get('firstName')),lastName:String(f.get('lastName')),phoneCountryCode:String(f.get('phoneCountryCode')),phoneNumber:String(f.get('phoneNumber'))});token.current='';window.location.replace('/sign-in?setup=complete')}catch(e){setError(e instanceof Error?e.message:'Unable to set up your account. Please retry.');setBusy(false)}}
 return <main className="staff-auth"><a className="brand" href="/">wolly <span>Back Office</span></a><section><p className="eyebrow">Your staff invitation</p><h1>Set up your account</h1>{loading?<p role="status">Checking your invitation…</p>:invitation?<><p>You’ve been invited as <strong>{invitation.email}</strong>. This staff account is separate from any reader or creator account.</p><form method="post" onSubmit={submit}><label>First name<input name="firstName" autoComplete="given-name" required maxLength={100}/></label><label>Last name<input name="lastName" autoComplete="family-name" required maxLength={100}/></label><div className="phone-fields"><label>Country calling code<input name="phoneCountryCode" type="tel" autoComplete="tel-country-code" placeholder="+233" pattern="\+[1-9][0-9]{0,2}" maxLength={4} required/></label><label>Phone number<input name="phoneNumber" type="tel" autoComplete="tel-national" placeholder="241234567" pattern="[0-9]{4,14}" maxLength={14} required/></label></div><p className="hint">Use a calling code and the national number, with no spaces and at most 15 digits in total.</p><button disabled={busy}>{busy?'Setting up…':'Set up account'}</button></form></>:<p>Ask the administrator who invited you for a new link if your invitation has expired.</p>}{error&&<p role="alert">{error}</p>}</section></main>;
}
