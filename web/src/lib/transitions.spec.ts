import { describe, expect, it } from 'vitest';
import { stepCss, stepIn } from './transitions.ts';

describe('stepCss', () => {
	it('ends at the resting state', () => {
		expect(stepCss('up', 1)).toBe('opacity:1;transform:translateY(0px)');
		expect(stepCss('zoom', 1)).toBe('opacity:1;transform:scale(1)');
	});

	it('slides from the side of the movement', () => {
		expect(stepCss('side', 0, 1)).toContain('translateX(28px)');
		expect(stepCss('side', 0, -1)).toContain('translateX(-28px)');
	});

	it('only fades for fade, nothing for none', () => {
		expect(stepCss('fade', 0.5)).toBe('opacity:0.5');
		expect(stepCss('none', 0)).toBe('');
	});
});

describe('stepIn', () => {
	const el = {} as Element;
	it('is instant for none or reduced motion', () => {
		expect(stepIn(el, { kind: 'none' }).duration).toBe(0);
		expect(stepIn(el, { kind: 'up', reduce: true }).duration).toBe(0);
		expect(stepIn(el, { kind: 'up' }).duration).toBeGreaterThan(0);
	});
});
