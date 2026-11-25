'use client';
import {useEffect,useState,type FormEvent} from 'react';
import {createStaffClient,type Staff} from '@wolly/api-client';
import {StaffHeader} from './staff-header';
const api=createStaffClient();
export function StaffDashboard({staff}:{staff:Staff}){
 const [ready,setReady]=useState(false);
 useEffect(()=>setReady(true),[]);
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[sent,setSent]=useState('');
 async function invite(e:FormEvent<HTMLFormElement>){e.preventDefault();const form=e.currentTarget;const f=new FormData(form);setBusy(true);setError('');setSent('');try{const v=await api.invite({email:String(f.get('email')),canInvite:f.get('canInvite')==='on'});setSent(`Invitation queued for ${v.data.email}. The account setup link expires in 48 hours.`);form.reset()}catch(e){setError(e instanceof Error?e.message:'Unable to send the invitation. Please retry.')}finally{setBusy(false)}}
 return <main className="staff-dashboard"><StaffHeader/><p className="eyebrow">Wolly platform staff</p><h1>Welcome, {staff.firstName}.</h1><p>Signed in as {staff.email}.</p>{error&&<p role="alert">{error}</p>}{staff.canInvite?<section><h2>Invite a staff member</h2><p>An existing reader or creator email can be invited. Existing staff accounts and pending invitations cannot be invited again.</p><form method="post" onSubmit={invite}><label>Email address<input disabled={!ready} name="email" type="email" autoComplete="off" required maxLength={254}/></label><label className="checkbox"><input disabled={!ready} name="canInvite" type="checkbox"/>Allow this staff member to invite other staff</label><button disabled={!ready||busy}>{busy?'Please wait…':'Send invitation'}</button></form>{sent&&<p className="notice" role="status">{sent}</p>}</section>:<section><h2>Your staff account is ready</h2><p>Only staff authorised to manage invitations can add other back-office users.</p></section>}<p className="hint">Additional publishing, finance and support tools will appear as those back-office features are released.</p></main>;
}
