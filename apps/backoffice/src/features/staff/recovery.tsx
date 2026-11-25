'use client';
import {useRouter} from 'next/navigation';
export function StaffRecovery(){const router=useRouter();return <main className="staff-auth"><section><h1>Let’s reconnect.</h1><p role="alert">We couldn’t check your staff session. Please try again.</p><button onClick={()=>router.refresh()}>Try again</button></section></main>}
