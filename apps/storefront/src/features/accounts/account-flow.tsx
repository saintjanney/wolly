"use client";
import {useEffect,useState,type FormEvent} from 'react';
import {useRouter} from 'next/navigation';
import {readerDestination} from '../reader/destination';
import {createAccountClient,ApiError,type RegistrationRequest,type Account,type ChallengeEnvelope} from '@wolly/api-client';
const accounts=createAccountClient();
const countries='AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW'.split(' ');

export function AccountFlow({initialLogin=false,redirectTo}:{initialLogin?:boolean;redirectTo?:string}){
 const [countryNames,setCountryNames]=useState<Intl.DisplayNames|null>(null);
 useEffect(()=>{setCountryNames(new Intl.DisplayNames(['en'],{type:'region'}))},[]);
 const router=useRouter();
 const destination=readerDestination(redirectTo);
 const [login,setLogin]=useState(initialLogin),[challenge,setChallenge]=useState(''),[code,setCode]=useState(''),[email,setEmail]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[account,setAccount]=useState<Account|null>(null),[cooldown,setCooldown]=useState(0),[expiresAt,setExpiresAt]=useState(0),[remaining,setRemaining]=useState(0),[blocked,setBlocked]=useState(false);
 useEffect(()=>{const controller=new AbortController();accounts.session(controller.signal).then(v=>{if(!controller.signal.aborted)setAccount(v.data)}).catch(e=>{if(!controller.signal.aborted&&(!(e instanceof ApiError)||e.status!==401))setError(e instanceof Error?e.message:'Unable to restore your session.')});return()=>controller.abort()},[]);
 useEffect(()=>{if(account)router.replace(destination)},[account,router,destination]);
 useEffect(()=>{if(!cooldown)return;const t=setTimeout(()=>setCooldown(cooldown-1),1000);return()=>clearTimeout(t)},[cooldown]);
 useEffect(()=>{if(!challenge||!expiresAt)return;const tick=()=>setRemaining(Math.max(0,Math.ceil((expiresAt-Date.now())/1000)));tick();const t=setInterval(tick,1000);return()=>clearInterval(t)},[challenge,expiresAt]);
 function acceptChallenge(value:ChallengeEnvelope){setChallenge(value.data.challengeId);setExpiresAt(Date.now()+value.data.expiresInSeconds*1000);setRemaining(value.data.expiresInSeconds);setBlocked(false);setCode('');setCooldown(60)}
 async function run(action:()=>Promise<void>){setBusy(true);setError('');try{await action()}catch(e){setError(e instanceof Error?e.message:'Please retry.');if(e instanceof ApiError&&['otp_expired','otp_attempts_exceeded'].includes(e.code)){setBlocked(true);if(e.code==='otp_expired'){setRemaining(0);setExpiresAt(Date.now())}}}finally{setBusy(false)}}
 function submit(event:FormEvent<HTMLFormElement>){event.preventDefault();const f=new FormData(event.currentTarget);void run(async()=>{
 const address=String(f.get('email'));setEmail(address);
 const body:RegistrationRequest={firstName:String(f.get('firstName')??''),lastName:String(f.get('lastName')??''),dateOfBirth:String(f.get('dateOfBirth')??''),email:address,phoneNumber:String(f.get('phoneNumber')??''),phoneCountry:String(f.get('phoneCountry')??'')};
 const value=await (login?accounts.signIn(address):accounts.register(body));acceptChallenge(value);
 })}
 if(account)return <main aria-busy="true"><p className="eyebrow">Wolly · Web Reader</p><h1>Opening your reading space…</h1></main>;
 return <main><p className="eyebrow">Wolly</p><h1>{challenge?'Verify your email':login?'Sign in to Wolly':'Create your account'}</h1><section>
 {challenge?<form onSubmit={e=>{e.preventDefault();void run(async()=>{const value=await accounts.verify(challenge,code);setAccount(value.data.account);setCode('')})}}><p>{login?'If this email belongs to a verified Wolly account, a six-digit code will be sent to':'If eligible, a six-digit code will be sent to'} {email}. Check your email and spam folder. Use the latest code.</p><p role="status">{remaining>0?`Code expires in ${Math.floor(remaining/60)}:${String(remaining%60).padStart(2,'0')}`:'Your code has expired. Request a new code for the same email address.'}</p><label>Verification code<input autoComplete="one-time-code" inputMode="numeric" pattern="[0-9]{6}" maxLength={6} required value={code} onChange={e=>setCode(e.target.value.replace(/\D/g,''))}/></label><button disabled={busy||blocked||remaining===0}>Verify and continue</button><button type="button" disabled={busy||cooldown>0} onClick={()=>void run(async()=>{const value=await accounts.resend(challenge);acceptChallenge(value)})}>{cooldown?`Resend in ${cooldown}s`:'Resend code'}</button><button type="button" disabled={busy} onClick={()=>{setChallenge('');setCode('');setError('')}}>Change email</button></form>:<form onSubmit={submit}>
 {!login&&<><label>First name<input name="firstName" autoComplete="given-name" maxLength={100} required/></label><label>Last name<input name="lastName" autoComplete="family-name" maxLength={100} required/></label><label>Date of birth<input name="dateOfBirth" type="date" autoComplete="bday" max={new Date().toISOString().slice(0,10)} required/></label></>}
 <label>Email<input name="email" type="email" autoComplete="email" required defaultValue={email}/></label>
 {!login&&<><label>Phone country (optional)<select name="phoneCountry" defaultValue=""><option value="">Choose country</option>{countries.map(code=><option value={code} key={code}>{countryNames?`${countryNames.of(code)} (${code})`:code}</option>)}</select></label><label>Phone number (optional, international format)<input name="phoneNumber" type="tel" autoComplete="tel" placeholder="+233…"/></label><p>Leave both phone fields empty, or specify the country your number belongs to. Phone numbers are not verified in this flow.</p></>}
 <button disabled={busy}>{busy?'Please wait…':'Send email code'}</button><button type="button" disabled={busy} onClick={()=>{setLogin(!login);setError('')}}>{login?'Create an account':'Already registered? Sign in'}</button></form>}
 {error&&<p role="alert">{error}</p>}
 </section></main>;
}
