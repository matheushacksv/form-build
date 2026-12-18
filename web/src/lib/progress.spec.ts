import { describe, expect, it } from 'vitest';
import { progressPhrase } from './progress.ts';

describe('progressPhrase', () => {
	it('has no phrase under 3 steps', () => {
		expect(progressPhrase(1, 2)).toBe('');
		expect(progressPhrase(2, 2)).toBe('');
		expect(progressPhrase(1, 1)).toBe('');
	});
	it('marks first, last and one left', () => {
		expect(progressPhrase(1, 5)).toBe('Vamos lá!');
		expect(progressPhrase(4, 5)).toBe('Falta só mais uma!');
		expect(progressPhrase(5, 5)).toBe('Última! Você chegou lá.');
	});
	it('marks halfway', () => {
		expect(progressPhrase(3, 5)).toBe('Metade já foi!');
		expect(progressPhrase(5, 10)).toBe('Metade já foi!');
	});
	it('is empty elsewhere and out of range', () => {
		expect(progressPhrase(2, 6)).toBe('');
		expect(progressPhrase(0, 5)).toBe('');
		expect(progressPhrase(6, 5)).toBe('');
	});
	it('3 steps: first, one left, last', () => {
		expect([1, 2, 3].map((s) => progressPhrase(s, 3))).toEqual([
			'Vamos lá!',
			'Falta só mais uma!',
			'Última! Você chegou lá.'
		]);
	});
});
