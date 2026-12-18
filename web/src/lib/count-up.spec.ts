import { describe, expect, it } from 'vitest';
import { formatCount, parseCount } from './count-up.ts';

const end = (s: string) => {
	const p = parseCount(s);
	return p && formatCount(p, 1);
};

describe('count-up', () => {
	it('gives the original text back at the end', () => {
		for (const s of ['+500', '98%', 'R$ 1.500', '4,9', '1.234.567', '12,5 mil', '3.5x', '0']) {
			expect(end(s)).toBe(s);
		}
	});
	it('starts at zero keeping prefix, suffix and decimals', () => {
		expect(formatCount(parseCount('+500')!, 0)).toBe('+0');
		expect(formatCount(parseCount('98%')!, 0)).toBe('0%');
		expect(formatCount(parseCount('4,9')!, 0)).toBe('0,0');
		expect(formatCount(parseCount('R$ 1.500')!, 0)).toBe('R$ 0');
	});
	it('keeps separators halfway', () => {
		const mid = formatCount(parseCount('R$ 10.000')!, 0.5);
		expect(mid).toMatch(/^R\$ \d{1,2}\.\d{3}$/);
	});
	it('reads dots as thousands only in groups of three', () => {
		expect(parseCount('1.500')?.value).toBe(1500);
		expect(parseCount('4.9')?.value).toBe(4.9);
		expect(parseCount('4,9')?.value).toBe(4.9);
		expect(parseCount('1.234,56')?.value).toBe(1234.56);
	});
	it('leaves text without a number alone', () => {
		expect(parseCount('Sem número')).toBeNull();
		expect(parseCount('')).toBeNull();
	});
	it('clamps t', () => {
		const p = parseCount('10')!;
		expect(formatCount(p, 5)).toBe('10');
		expect(formatCount(p, -1)).toBe('0');
	});
});
