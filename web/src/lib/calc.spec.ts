import { describe, expect, it } from 'vitest';
import { calculate, type Calc } from './calc.ts';

const c = (steps: Calc['steps'], field = 'a'): Calc => ({ field, steps });

describe('calculate', () => {
	it('returns the start answer without steps', () => {
		expect(calculate(c(undefined), { a: 7 })).toBe(7);
	});
	it.each([
		['multiply', 3, 30],
		['divide', 4, 2.5],
		['add', 5, 15],
		['subtract', 4, 6],
		['percent', 20, 2]
	] as const)('%s', (op, value, want) => {
		expect(calculate(c([{ op, value }]), { a: 10 })).toBe(want);
	});
	it('uses another answer as step value', () => {
		expect(calculate(c([{ op: 'multiply', field: 'b' }]), { a: 10, b: 3 })).toBe(30);
	});
	it('applies steps in order', () => {
		const steps: Calc['steps'] = [
			{ op: 'add', value: 2 },
			{ op: 'multiply', value: 3 }
		];
		expect(calculate(c(steps), { a: 1 })).toBe(9);
		expect(calculate(c([...steps].reverse()), { a: 1 })).toBe(5);
	});
	it('percent works on the running value', () => {
		expect(
			calculate(
				c([
					{ op: 'add', value: 100 },
					{ op: 'percent', value: 50 }
				]),
				{ a: 100 }
			)
		).toBe(100);
	});
	it('is undefined when an answer is missing or not a number', () => {
		expect(calculate(c(undefined), {})).toBeUndefined();
		expect(calculate(c(undefined), { a: '5' })).toBeUndefined();
		expect(calculate(c(undefined), { a: NaN })).toBeUndefined();
		expect(calculate(c([{ op: 'add', field: 'b' }]), { a: 1 })).toBeUndefined();
		expect(calculate(c([{ op: 'add', field: 'b' }]), { a: 1, b: 'x' })).toBeUndefined();
		expect(calculate(c([{ op: 'add' }]), { a: 1 })).toBeUndefined();
		expect(calculate(undefined, { a: 1 })).toBeUndefined();
	});
	it('accepts 0 as a valid answer', () => {
		expect(calculate(c([{ op: 'add', field: 'b' }]), { a: 0, b: 0 })).toBe(0);
		expect(calculate(c([{ op: 'multiply', field: 'b' }]), { a: 5, b: 0 })).toBe(0);
	});
	it('is undefined on division by zero', () => {
		expect(calculate(c([{ op: 'divide', value: 0 }]), { a: 1 })).toBeUndefined();
		expect(calculate(c([{ op: 'divide', field: 'b' }]), { a: 1, b: 0 })).toBeUndefined();
	});
	it('is undefined when the result is not finite', () => {
		expect(calculate(c([{ op: 'multiply', value: 1e308 }]), { a: 1e10 })).toBeUndefined();
	});
});
