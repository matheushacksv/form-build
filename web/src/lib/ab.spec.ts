import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { publicFormPath, readAb, rememberAb } from './ab.ts';
import { sessionId, track } from './analytics.ts';

const EXP = '0f8fad5b-d9cb-469f-a165-70867728950e';

function memoryStorage() {
	const m = new Map<string, string>();
	return {
		getItem: (k: string) => m.get(k) ?? null,
		setItem: (k: string, v: string) => void m.set(k, v),
		removeItem: (k: string) => void m.delete(k)
	};
}

describe('ab storage', () => {
	beforeEach(() => vi.stubGlobal('localStorage', memoryStorage()));
	afterEach(() => vi.unstubAllGlobals());

	it('remembers, overwrites and forgets', () => {
		expect(readAb('f1')).toBeNull();
		rememberAb('f1', { id: EXP, variant: 'b' });
		expect(readAb('f1')).toBe(`${EXP}.b`);
		rememberAb('f1', { id: EXP, variant: 'a' });
		expect(readAb('f1')).toBe(`${EXP}.a`);
		rememberAb('f1', undefined);
		expect(readAb('f1')).toBeNull();
	});
	it('ignores garbage', () => {
		localStorage.setItem('fb-ab:f1', 'nope');
		expect(readAb('f1')).toBeNull();
		expect(publicFormPath('f1')).toBe('/public/forms/f1');
	});
	it('builds the path with an encoded ab', () => {
		rememberAb('f1', { id: EXP, variant: 'b' });
		expect(publicFormPath('f1')).toBe(`/public/forms/f1?ab=${encodeURIComponent(`${EXP}.b`)}`);
	});
	it('survives broken storage', () => {
		vi.stubGlobal('localStorage', {
			getItem() {
				throw new Error('blocked');
			},
			setItem() {
				throw new Error('blocked');
			},
			removeItem() {
				throw new Error('blocked');
			}
		});
		expect(readAb('f1')).toBeNull();
		expect(() => rememberAb('f1', { id: EXP, variant: 'a' })).not.toThrow();
	});
});

describe('events during a test', () => {
	beforeEach(() => vi.stubGlobal('sessionStorage', memoryStorage()));
	afterEach(() => vi.unstubAllGlobals());

	it('keys the session by test', () => {
		const plain = sessionId('f1');
		const test = sessionId('f1', EXP);
		expect(test).not.toBe(plain);
		expect(sessionId('f1', EXP)).toBe(test);
	});
	it('sends experiment and variant', () => {
		const fetchMock = vi.fn(() => Promise.resolve(new Response(null, { status: 204 })));
		vi.stubGlobal('navigator', { sendBeacon: () => false });
		vi.stubGlobal('fetch', fetchMock);
		track('f1', 'view', '', { id: EXP, variant: 'b' });
		const init = (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1];
		expect(JSON.parse(init.body as string)).toMatchObject({ experiment: EXP, variant: 'b' });
		track('f1', 'view');
		const init2 = (fetchMock.mock.calls[1] as unknown as [string, RequestInit])[1];
		expect(JSON.parse(init2.body as string)).not.toHaveProperty('experiment');
	});
});
