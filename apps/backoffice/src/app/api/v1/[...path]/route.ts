import { NextResponse, type NextRequest } from 'next/server';
const reads=new Set(['health/live','health/ready','capabilities','staff/auth/session']);
const writes=new Set(['staff/invitations','staff/invitations/inspect','staff/invitations/accept','staff/auth/email-challenges','staff/auth/email-verifications','staff/auth/email-resends','staff/auth/logout']);
async function proxy(request:NextRequest, context:{params:Promise<{path:string[]}>}){
 const {path}=await context.params;const route=path.join('/');
 const userRoute=request.method==='GET'?(route==='staff/users'||/^staff\/users\/[a-f0-9]{64}$/.test(route)):/^staff\/users\/[a-f0-9]{64}\/(status|creator-mode)$/.test(route);
 if(!userRoute&&!(request.method==='GET'?reads:writes).has(route))return NextResponse.json({error:{code:'not_implemented',message:'Endpoint unavailable.'}},{status:404});
 if(request.method==='POST'&&request.headers.get('origin')!==request.nextUrl.origin)return NextResponse.json({error:{code:'invalid_origin',message:'This origin is not permitted.'}},{status:403});
 try{
 const origin=process.env.WOLLY_API_ORIGIN??'http://127.0.0.1:8080';
 const headers:Record<string,string>={Accept:'application/json'};
 const staffCookie=request.cookies.get('wolly_staff_session');
 if(staffCookie)headers.Cookie=`wolly_staff_session=${encodeURIComponent(staffCookie.value)}`;
 if(request.method==='POST'){headers['Content-Type']='application/json';headers.Origin=new URL(origin).origin;}
 let body:string|undefined;
 if(request.method==='POST'){
  const reader=request.body?.getReader();let size=0;const chunks:Uint8Array[]=[];
  if(reader){while(true){const value=await reader.read();if(value.done)break;size+=value.value.length;if(size>8192){await reader.cancel();return NextResponse.json({error:{code:'invalid_request',message:'Request too large.'}},{status:413})}chunks.push(value.value);}}
  const bytes=new Uint8Array(size);let offset=0;for(const chunk of chunks){bytes.set(chunk,offset);offset+=chunk.length;}body=new TextDecoder().decode(bytes);
 }
 if(body&&new TextEncoder().encode(body).length>8192)return NextResponse.json({error:{code:'invalid_request',message:'Request too large.'}},{status:413});
 const response=await fetch(`${origin}/api/v1/${route}${route==='staff/users'?request.nextUrl.search:''}`,{method:request.method,headers,body,cache:'no-store',signal:AbortSignal.timeout(10000)});
 const result=NextResponse.json(await response.json(),{status:response.status,headers:{'Cache-Control':'no-store'}});
 const cookie=response.headers.get('set-cookie');if(cookie)result.headers.set('set-cookie',cookie);return result;
 }catch{return NextResponse.json({error:{code:'upstream_unavailable',message:'Account service is unavailable.'}},{status:502})}
}
export const GET=proxy;export const POST=proxy;
