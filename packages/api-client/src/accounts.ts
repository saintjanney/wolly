import {ApiError} from './errors.ts';
import type {RegistrationRequest, AccountEnvelope, ChallengeEnvelope, VerificationEnvelope, LogoutEnvelope} from './generated.ts';

type Envelope = {data: unknown};
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}
function account(value: unknown): boolean {
  return object(value) && ['id','firstName','lastName','dateOfBirth','email','accountId','readerProfileId'].every(key => typeof value[key] === 'string') && typeof value.emailVerified === 'boolean' && typeof value.creatorEnabled === 'boolean';
}

/** Browser account transport. Authentication stays in the HttpOnly cookie. */
export function createAccountClient(baseUrl = '/api/v1', transport: typeof fetch = fetch) {
  async function request<T extends Envelope>(path: string, body: unknown, valid: (data: unknown) => boolean, signal?: AbortSignal): Promise<T> {
    const response = await transport(`${baseUrl.replace(/\/$/, '')}/auth/${path}`, {
      method: body === undefined ? 'GET' : 'POST',
      credentials: 'same-origin',
      headers: body === undefined ? {Accept: 'application/json'} : {Accept: 'application/json', 'Content-Type': 'application/json'},
      body: body === undefined ? undefined : JSON.stringify(body),
      cache: 'no-store', signal: signal ?? AbortSignal.timeout(10000),
    });
    let value: unknown;
    try { value = await response.json(); }
    catch { throw new ApiError(response.ok ? 502 : response.status, 'invalid_response', 'Account service returned an unreadable response. Please retry.'); }
    if (!response.ok) {
      const error = object(value) && object(value.error) ? value.error : {};
      throw new ApiError(response.status, typeof error.code === 'string' ? error.code : 'request_failed', typeof error.message === 'string' ? error.message : 'Account service unavailable. Please retry.');
    }
    if (!object(value) || !valid(value.data)) throw new ApiError(502, 'invalid_response', 'Account service returned an invalid response. Please retry.');
    return value as T;
  }
  const challenge = (data: unknown) => object(data) && typeof data.challengeId === 'string' && data.challengeId.length > 0 && typeof data.expiresInSeconds === 'number' && data.expiresInSeconds > 0;
  return {
    register: (body: RegistrationRequest) => request<ChallengeEnvelope>('registrations', body, challenge),
    signIn: (email: string) => request<ChallengeEnvelope>('email-challenges', {email}, challenge),
    resend: (challengeId: string) => request<ChallengeEnvelope>('email-resends', {challengeId}, challenge),
    verify: (challengeId: string, code: string) => request<VerificationEnvelope>('email-verifications', {challengeId, code, client: 'web'}, data => object(data) && account(data.account) && typeof data.expiresInSeconds === 'number'),
    session: (signal?: AbortSignal) => request<AccountEnvelope>('session', undefined, account, signal),
    logout: () => request<LogoutEnvelope>('logout', {}, data => object(data) && data.signedOut === true),
  };
}
