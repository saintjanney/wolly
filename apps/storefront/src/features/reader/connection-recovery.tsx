'use client';
import {useRouter} from 'next/navigation';
export function ConnectionRecovery() {
  const router = useRouter();
  return <main><p className="eyebrow">Wolly · Web Reader</p><h1>Let’s reconnect.</h1><section><p role="alert">We couldn’t check your account right now. Please try again in a moment.</p><button onClick={()=>router.refresh()}>Try again</button></section></main>;
}
