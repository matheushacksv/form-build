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

	if (!res.ok) {
		const body = (await res.json().catch(() => ({}))) as { error?: string; details?: string[] };
		throw new ApiError(res.status, body.error ?? res.statusText, body.details ?? []);
	}
	return (res.status === 204 ? undefined : await res.json()) as T;
}
