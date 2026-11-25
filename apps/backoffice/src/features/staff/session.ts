import {cache} from 'react';
import {cookies} from 'next/headers';
import {createStaffClient,ApiError} from '@wolly/api-client';
export const staffSession=cache(async()=>{
 const token=(await cookies()).get('wolly_staff_session')?.value;
 if(!token)return {staff:null,unavailable:false};
 const origin=process.env.WOLLY_API_ORIGIN??'http://127.0.0.1:8080';
 try{
  const client=createStaffClient(`${origin}/api/v1`,(url,init)=>fetch(url,{...init,headers:{...init?.headers,Cookie:`wolly_staff_session=${encodeURIComponent(token)}`}}));
  return {staff:(await client.session()).data,unavailable:false};
 }catch(e){return {staff:null,unavailable:!(e instanceof ApiError&&(e.status===401||e.status===403))}}
});
