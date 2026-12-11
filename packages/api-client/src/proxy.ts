/** App-scoped allowlists and bounded private streaming for Next route adapters. */
export async function proxyAPI(request: Request, path: string[], scope: 'creator' | 'reader' | 'staff', origin: string): Promise<Response> {
    const route = path.join('/');
    const get = request.method === 'GET';
    const common = get ? ['health/live', 'health/ready', 'capabilities'] : [];
    const auth = scope === 'staff' ? (get ? ['staff/auth/session', 'staff/users'] : ['staff/invitations', 'staff/invitations/inspect', 'staff/invitations/accept', 'staff/auth/email-challenges', 'staff/auth/email-verifications', 'staff/auth/email-resends', 'staff/auth/logout']) : (get ? ['auth/session'] : ['auth/registrations', 'auth/email-challenges', 'auth/email-verifications', 'auth/email-resends', 'auth/logout']);
    const product = scope === 'creator' ? (get ? /^creator\/(works(?:\/[a-f0-9]{32})?|profile|series|titles(?:\/[a-f0-9]{32}(?:\/(readiness|preview|cover))?)?)$/ : /^creator\/(works(?:\/[a-f0-9]{32}(?:\/contents)?)?|profile|series|titles(?:\/[a-f0-9]{32}(?:\/(uploads|submissions|review-withdrawals))?)?)$/) : scope === 'reader' ? (get ? /^reading\/(store|library|books\/[a-f0-9]{32}(?:\/(cover|content))?)$/ : /^reading\/(library|books\/[a-f0-9]{32}\/progress)$/) : (get ? /^staff\/(users\/[a-f0-9]{64}|publishing\/(reviews(?:\/[a-f0-9]{32}(?:\/(preview|cover))?)?|publications))$/ : /^staff\/(users\/[a-f0-9]{64}\/(status|creator-mode)|publishing\/(reviews\/[a-f0-9]{32}\/decision|publications\/[a-f0-9]{32}\/visibility))$/);
    const fail = (status: number, code: string, message: string) => Response.json({ error: { code, message } }, { status });
    if (request.method==='DELETE' && (scope!=='creator'||!/^creator\/(titles|works)\/[a-f0-9]{32}$/.test(route)))return fail(404,'not_implemented','Endpoint unavailable.');
    if (!['GET', 'POST','DELETE'].includes(request.method) || !common.includes(route) && !auth.includes(route) && !product.test(route))
        return fail(404, 'not_implemented', 'Endpoint unavailable.');
    if (!get && request.headers.get('origin') !== new URL(request.url).origin)
        return fail(403, 'invalid_origin', 'This origin is not permitted.');
    try {
        const headers = new Headers({ Accept: request.headers.get('accept') ?? 'application/json' });
        const cookieName = scope === 'staff' ? 'wolly_staff_session' : 'wolly_session';
        const cookie = request.headers.get('cookie')?.split(';').map(v => v.trim()).find(v => v.startsWith(cookieName + '='));
        if (cookie)
            headers.set('Cookie', cookie);
        for (const k of ['range', 'if-range'])
            if (request.headers.has(k))
                headers.set(k, request.headers.get(k)!);
        let body: ArrayBuffer | undefined;
        if (!get) {
            headers.set('Origin', new URL(origin).origin);
            const upload = scope === 'creator' && /\/uploads$/.test(route);
            headers.set('Content-Type', upload ? 'application/octet-stream' : 'application/json');
            if (upload) {
                for (const key of ['X-Filename', 'X-Draft-Version'])
                    headers.set(key, request.headers.get(key) ?? '');
            }
            const max = upload ? 50 * 1024 * 1024 : 65536;
            const chunks: Uint8Array[] = [];
            let size = 0;
            const reader = request.body?.getReader();
            if (reader)
                while (true) {
                    const part = await reader.read();
                    if (part.done)
                        break;
                    size += part.value.length;
                    if (size > max) {
                        await reader.cancel();
                        return fail(413, 'invalid_request', 'Request too large.');
                    }
                    chunks.push(part.value);
                }
            const bytes = new Uint8Array(size);
            let offset = 0;
            for (const chunk of chunks) {
                bytes.set(chunk, offset);
                offset += chunk.length;
            }
            body = bytes.buffer;
        }
        const response = await fetch(`${origin}/api/v1/${route}${new URL(request.url).search}`, { method: request.method, headers, body, cache: 'no-store', signal: AbortSignal.timeout(90000) });
        const output = new Headers({ 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' });
        for (const key of ['content-type', 'content-disposition', 'content-length', 'content-range', 'accept-ranges', 'content-security-policy', 'set-cookie']) {
            const value = response.headers.get(key);
            if (value)
                output.set(key, value);
        }
        return new Response(response.body, { status: response.status, headers: output });
    }
    catch {
        return fail(502, 'upstream_unavailable', 'Wolly services are unavailable. Please retry.');
    }
}
