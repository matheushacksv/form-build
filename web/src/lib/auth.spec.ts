import { describe, expect, it, vi } from 'vitest';

vi.mock('./api.ts', () => ({ api: vi.fn() }));
const { needsRenewal } = await import('./auth.svelte.ts');

const H = 60 * 60 * 1000;
const at = (renewedAt: number, ttl: number) => ({
	token: 't',
	renewedAt,
	expiresAt: new Date(renewedAt + ttl).toISOString()
});

describe('needsRenewal', () => {
	it('renews old sessions saved without renewedAt', () => {
		expect(
			needsRenewal({ token: 't', expiresAt: new Date(Date.now() + H).toISOString() }, Date.now())
		).toBe(true);
	});
	it('30-day token: renews after 6 hours', () => {
		const t0 = Date.UTC(2026, 11, 17);
		const s = at(t0, 30 * 24 * H);
		expect(needsRenewal(s, t0 + 5 * H)).toBe(false);
		expect(needsRenewal(s, t0 + 6 * H)).toBe(true);
	});
	it('1-hour token: renews after half its life', () => {
		const t0 = Date.UTC(2026, 11, 17);
		const s = at(t0, H);
		expect(needsRenewal(s, t0 + 29 * 60 * 1000)).toBe(false);
		expect(needsRenewal(s, t0 + 30 * 60 * 1000)).toBe(true);
	});
});
