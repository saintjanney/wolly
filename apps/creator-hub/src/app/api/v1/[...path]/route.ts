import {type NextRequest} from 'next/server';
import {proxyAPI} from '@wolly/api-client/proxy';
async function proxy(request:NextRequest,context:{params:Promise<{path:string[]}>}){return proxyAPI(request,(await context.params).path,'creator',process.env.WOLLY_API_ORIGIN??'http://127.0.0.1:8080');}
export const GET=proxy;export const POST=proxy;

export const DELETE=proxy;
