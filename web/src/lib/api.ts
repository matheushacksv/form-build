import { auth } from './auth.svelte.ts';

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string,
		public details: string[] = []
	) {
		super(message);
	}
}

/** Calls the Go API through the /api proxy, attaching the bearer token when logged in. */
export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
	const headers = new Headers(init.headers);
	// FormData sets its own multipart Content-Type (with the boundary).
	if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type'))
		headers.set('Content-Type', 'application/json');
	if (auth.token) headers.set('Authorization', `Bearer ${auth.token}`);

	const res = await fetch(`/api${path}`, { ...init, headers });

	if (res.status === 401 && auth.token) auth.logout();
	return readResponse<T>(res);
}

/** Body of a successful response, or ApiError with the API's message and details. */
export async function readResponse<T>(res: Response): Promise<T> {
	if (!res.ok) {
		const body = (await res.json().catch(() => ({}))) as { error?: string; details?: string[] };
		throw new ApiError(res.status, body.error ?? res.statusText, body.details ?? []);
	}
	// 204 and bodiless 202 (e.g. "retry delivery") have nothing to parse.
	const text = res.status === 204 ? '' : await res.text();
	return (text ? JSON.parse(text) : undefined) as T;
}

/**
 * GET through the request app.html started early for this path, if any (used once);
 * otherwise a normal api() call. A failed early request falls back to a normal one.
 */
export async function apiPrefetched<T>(path: string): Promise<T> {
	const early = typeof window !== 'undefined' ? window.__fbPrefetch : undefined;
	if (early?.path === path) {
		window.__fbPrefetch = undefined;
		const res = await early.res.catch(() => null);
		if (res) return readResponse<T>(res);
	}
	return api<T>(path);
}
