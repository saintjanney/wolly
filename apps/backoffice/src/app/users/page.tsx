import {redirect} from 'next/navigation';
import {staffSession} from '../../features/staff/session';
import {StaffRecovery} from '../../features/staff/recovery';
import {UserDirectory} from '../../features/staff/user-directory';
export const metadata={title:'Users — Wolly Back Office'};
export default async function Users(){const {staff,unavailable}=await staffSession();if(unavailable)return <StaffRecovery/>;if(!staff)redirect('/sign-in');return <UserDirectory/>}
