import { describe, expect, it } from 'vitest';
import { fbcValue } from './meta-pixel.ts';

describe('fbcValue', () => {
	it('prefers the _fbc cookie', () => {
		expect(fbcValue('fb.1.1.abc', 'IwAR1', 5)).toBe('fb.1.1.abc');
	});
	it('builds one from the ad click id', () => {
		expect(fbcValue('', 'IwAR1', 1700000000000)).toBe('fb.1.1700000000000.IwAR1');
	});
	it('is empty without either', () => {
		expect(fbcValue('', '')).toBe('');
	});
});
