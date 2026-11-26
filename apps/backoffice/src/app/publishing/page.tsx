import {redirect} from 'next/navigation';
import {staffSession} from '../../features/staff/session';
import {StaffRecovery} from '../../features/staff/recovery';
import {PublishingReviews} from '../../features/publishing/reviews';
export const metadata={title:'Publishing — Wolly Back Office'};
export default async function Page(){const {staff,unavailable}=await staffSession();if(unavailable)return <StaffRecovery/>;if(!staff)redirect('/sign-in');return <PublishingReviews/>;}
