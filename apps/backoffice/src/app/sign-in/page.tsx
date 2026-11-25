import {redirect} from 'next/navigation';
import {staffSession} from '../../features/staff/session';
import {StaffSignIn} from '../../features/staff/sign-in';
export default async function SignIn({searchParams}:{searchParams:Promise<{setup?:string}>}){const {staff}=await staffSession();if(staff)redirect('/');const params=await searchParams;return <StaffSignIn setupComplete={params.setup==='complete'}/>}
