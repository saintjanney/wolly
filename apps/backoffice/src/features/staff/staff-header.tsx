'use client';
import Link from 'next/link';
import {useEffect,useState} from 'react';
import {createStaffClient} from '@wolly/api-client';
export function StaffHeader(){
 const [ready,setReady]=useState(false),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>setReady(true),[]);
 async function logout(){setBusy(true);setError('');try{await createStaffClient().logout();window.location.replace('/sign-in')}catch(e){setError(e instanceof Error?e.message:'Unable to sign out. Please retry.');setBusy(false)}}
 return <><header><Link className="brand" href="/">wolly <span>Back Office</span></Link><button className="secondary" aria-label="Sign out" disabled={!ready||busy} onClick={()=>void logout()}>Sign out</button></header><nav className="staff-nav" aria-label="Back-office navigation"><Link href="/">Home</Link><Link href="/users">Users</Link><Link href="/publishing">Publishing</Link></nav>{error&&<p role="alert">{error}</p>}</>;
}
