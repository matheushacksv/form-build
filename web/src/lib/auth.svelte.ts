import { api } from './api.ts';

const STORAGE_KEY = 'auth';

type LoginResponse = { access_token: string; token_type: string; expires_at: string };
export type Stored = {
	token: string;
	expiresAt: string;
	/** When this token was obtained (login or refresh), in ms. */
	renewedAt?: number;
};

/** A session in use is renewed at most this often (the token itself lasts ~30 days). */
const RENEW_EVERY_MS = 6 * 60 * 60 * 1000;

/**
 * Renew after RENEW_EVERY_MS, or sooner once half of the token's life is gone (short
 * TTLs). Sessions saved before renewal existed have no renewedAt: renew right away.
 */
export function needsRenewal(s: Stored, now: number): boolean {
	if (!s.renewedAt) return true;
	const expires = Date.parse(s.expiresAt);
	const halfLife = (expires - s.renewedAt) / 2;
	return now - s.renewedAt >= Math.min(RENEW_EVERY_MS, halfLife);
}

function load(): Stored | null {
	if (typeof localStorage === 'undefined') return null;
	try {
		const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null') as Stored | null;
		if (stored && new Date(stored.expiresAt) > new Date()) return stored;
	} catch {
		// corrupted value: fall through and clear it
	}
	localStorage.removeItem(STORAGE_KEY);
	return null;
}

class Auth {
	#session = $state<Stored | null>(load());

	get token(): string | null {
		const s = this.#session;
		return s && new Date(s.expiresAt) > new Date() ? s.token : null;
	}

	get isLoggedIn(): boolean {
		return this.token !== null;
	}

	async login(email: string, password: string): Promise<void> {
		const res = await api<LoginResponse>('/auth/login', {
			method: 'POST',
			body: JSON.stringify({ email, password })
		});
		this.#save(res);
	}

	async acceptInvite(token: string, name: string, email: string, password: string) {
		this.#save(
			await api<LoginResponse>('/invites/accept', {
				method: 'POST',
				body: JSON.stringify({ token, name, email, password })
			})
		);
	}

	#save(res: Pick<LoginResponse, 'access_token' | 'expires_at'>) {
		this.#session = { token: res.access_token, expiresAt: res.expires_at, renewedAt: Date.now() };
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(this.#session));
		} catch {
			// storage blocked: the session lasts until the tab closes
		}
	}

	#renewing: Promise<void> | null = null;

	/**
	 * Keeps the session alive while the app is used: trades the token for a fresh one
	 * when the last renewal is older than RENEW_EVERY_MS. Network errors are ignored
	 * (next call retries); a 401 logs out through api().
	 */
	renew(): Promise<void> {
		const s = this.#session;
		if (!this.token || !s || !needsRenewal(s, Date.now())) return Promise.resolve();
		this.#renewing ??= api<LoginResponse>('/auth/refresh', { method: 'POST' })
			.then((res) => {
				if (this.#session === s) this.#save(res);
			})
			.catch(() => {})
			.finally(() => (this.#renewing = null));
		return this.#renewing;
	}

	/** Picks up a login, logout or renewal done in another tab. */
	syncFromStorage(): void {
		this.#session = load();
	}

	logout(): void {
		this.#session = null;
		localStorage.removeItem(STORAGE_KEY);
	}
}

export const auth = new Auth();
