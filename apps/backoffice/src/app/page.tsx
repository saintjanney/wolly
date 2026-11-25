import {redirect} from 'next/navigation';
import {staffSession} from '../features/staff/session';
import {StaffDashboard} from '../features/staff/dashboard';
import {StaffRecovery} from '../features/staff/recovery';
export default async function BackOffice(){const {staff,unavailable}=await staffSession();if(unavailable)return <StaffRecovery/>;if(!staff)redirect('/sign-in');return <StaffDashboard staff={staff}/>}
