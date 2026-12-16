import { api } from './api.ts';

const STORAGE_KEY = 'auth';

type LoginResponse = { access_token: string; token_type: string; expires_at: string };
type Stored = { token: string; expiresAt: string };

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
		this.#session = { token: res.access_token, expiresAt: res.expires_at };
		localStorage.setItem(STORAGE_KEY, JSON.stringify(this.#session));
	}

	logout(): void {
		this.#session = null;
		localStorage.removeItem(STORAGE_KEY);
	}
}

export const auth = new Auth();
