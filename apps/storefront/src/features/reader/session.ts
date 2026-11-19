import {cache} from 'react';
import {cookies} from 'next/headers';
import {createAccountClient, ApiError} from '@wolly/api-client';

// Server-side verification protects the whole reader tree before private UI renders.
export const readerSession = cache(async () => {
  const token = (await cookies()).get('wolly_session')?.value;
  if (!token) return {account: null, unavailable: false};
  const origin = process.env.WOLLY_API_ORIGIN ?? 'http://127.0.0.1:8080';
  const accounts = createAccountClient(`${origin}/api/v1`, (url, init) => fetch(url, {
    ...init, headers: {...init?.headers, Cookie: `wolly_session=${encodeURIComponent(token)}`},
  }));
  try { return {account: (await accounts.session()).data, unavailable: false}; }
  catch (error) {
    if (error instanceof ApiError && error.status === 401) return {account: null, unavailable: false};
    return {account: null, unavailable: true};
  }
});
