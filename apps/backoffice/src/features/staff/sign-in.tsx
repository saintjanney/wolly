'use client';
import {useEffect,useState,type FormEvent} from 'react';
import {ApiError,createStaffClient,type ChallengeEnvelope} from '@wolly/api-client';
const api=createStaffClient();
export function StaffSignIn({setupComplete=false}:{setupComplete?:boolean}){
 const [ready,setReady]=useState(false);
 useEffect(()=>setReady(true),[]);
 const [email,setEmail]=useState(''),[challenge,setChallenge]=useState(''),[code,setCode]=useState('');
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[blocked,setBlocked]=useState(false);
 const [deadline,setDeadline]=useState(0),[resendAt,setResendAt]=useState(0),[now,setNow]=useState(0);
 useEffect(()=>{if(!challenge)return;const t=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(t)},[challenge]);
 function accept(value:ChallengeEnvelope){const t=Date.now();setChallenge(value.data.challengeId);setDeadline(t+value.data.expiresInSeconds*1000);setResendAt(t+60000);setNow(t);setCode('');setBlocked(false)}
 async function run(action:()=>Promise<void>){setBusy(true);setError('');try{await action()}catch(e){setError(e instanceof Error?e.message:'Please retry.');if(e instanceof ApiError&&['otp_expired','otp_attempts_exceeded'].includes(e.code)){setBlocked(true);if(e.code==='otp_expired')setDeadline(0)}}finally{setBusy(false)}}
 const remaining=Math.max(0,Math.ceil((deadline-now)/1000)),cooldown=Math.max(0,Math.ceil((resendAt-now)/1000));
 function submit(e:FormEvent){e.preventDefault();void run(async()=>{if(challenge){await api.verify(challenge,code);window.location.replace('/')}else accept(await api.signIn(email.trim()))})}
 return <main className="staff-auth"><a className="brand" href="/">wolly <span>Back Office</span></a><section><p className="eyebrow">Platform staff</p><h1>{challenge?'Enter your sign-in code':'Sign in to Back Office'}</h1>
 {setupComplete&&!challenge&&<p role="status" className="notice">Your staff account is ready. Sign in with your invited email address.</p>}
 <form method="post" onSubmit={submit}>{challenge?<><p>If this email belongs to an enabled staff account, a six-digit code will be sent to <strong>{email}</strong>. Check your inbox and spam folder.</p><p role="status">{remaining>0?`Code expires in ${Math.floor(remaining/60)}:${String(remaining%60).padStart(2,'0')}`:'Your code has expired. Request a new code for the same email.'}</p><label>Six-digit code<input autoComplete="one-time-code" inputMode="numeric" pattern="[0-9]{6}" maxLength={6} required value={code} onChange={e=>setCode(e.target.value.replace(/\D/g,''))}/></label><button disabled={busy||blocked||remaining===0}>Verify and sign in</button><button className="secondary" type="button" disabled={busy||cooldown>0} onClick={()=>void run(async()=>accept(await api.resend(challenge)))}>{cooldown?`Resend in ${cooldown}s`:'Resend code'}</button><button className="text-button" type="button" disabled={busy} onClick={()=>{setChallenge('');setCode('');setError('');setBlocked(false)}}>Change email</button></>:<><p>Use the email address invited to Wolly Back Office.</p><label>Email address<input disabled={!ready} name="email" type="email" autoComplete="email" required maxLength={254} value={email} onChange={e=>setEmail(e.target.value)}/></label><button disabled={!ready||busy}>{!ready?'Preparing sign-in…':busy?'Sending…':'Send sign-in code'}</button><p className="hint">Staff access is invitation-only. Reader and Creator Hub accounts cannot sign in here.</p></>}</form><noscript><p>Enable JavaScript to sign in to Wolly Back Office.</p></noscript>{error&&<p role="alert">{error}</p>}</section></main>;
}
