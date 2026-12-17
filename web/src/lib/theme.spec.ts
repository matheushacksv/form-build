import { describe, expect, it } from 'vitest';
import {
	FONTS,
	colorHint,
	darken,
	isHexColor,
	onColor,
	themeStyle,
	translateDesignProblem
} from './theme.ts';

describe('themeStyle', () => {
	it('is empty for the default theme', () => {
		expect(themeStyle({})).toBe('');
	});
	it('sets the text color and fades it for secondary text', () => {
		const s = themeStyle({ text_color: '#eeeeee' });
		expect(s).toContain('--fb-text:#eeeeee');
		expect(s).toContain('--fb-muted:color-mix(in srgb,#eeeeee 72%,transparent)');
		expect(themeStyle({ text_color: 'white' })).toBe('');
	});
	it('derives hover and contrast color from primary', () => {
		const s = themeStyle({ primary_color: '#ffffff' });
		expect(s).toContain('--fb-primary:#ffffff');
		expect(s).toContain('--fb-on-primary:#000000');
		expect(themeStyle({ primary_color: '#000000' })).toContain('--fb-on-primary:#ffffff');
	});
	it('skips invalid colors, so nothing can be injected', () => {
		expect(themeStyle({ primary_color: 'red;x:y' })).toBe('');
	});
	it('sets radius and font', () => {
		const s = themeStyle({ radius: 'none', font: 'lora' });
		expect(s).toContain('--fb-radius:0');
		expect(s).toContain('--fb-card-radius:0');
		expect(s).toContain('--fb-font:');
		expect(themeStyle({ radius: 'x', font: 'comic' })).toBe('');
	});
});

describe('colors', () => {
	it('darkens', () => expect(darken('#ffffff', 0.5)).toBe('#808080'));
	it('picks readable text', () => {
		expect(onColor('#4f46e5')).toBe('#ffffff');
		expect(onColor('#facc15')).toBe('#000000');
	});
	it('validates hex', () => {
		expect(isHexColor('#AbC123')).toBe(true);
		expect(isHexColor('#abc')).toBe(false);
		expect(colorHint('#12')).not.toBe('');
		expect(colorHint('')).toBe('');
	});
});

describe('FONTS', () => {
	it('has unique ids', () => {
		expect(new Set(FONTS.map((f) => f.id)).size).toBe(FONTS.length);
	});
});

describe('translateDesignProblem', () => {
	it('translates known problems', () => {
		expect(translateDesignProblem('theme.primary_color: must be a color like #RRGGBB')).toMatch(
			/Cor principal/
		);
	});
	it('passes unknown through', () => {
		expect(translateDesignProblem('x: y')).toBe('x: y');
	});
});
