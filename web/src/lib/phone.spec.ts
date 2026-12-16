import { describe, expect, it } from 'vitest';
import {
	countryByIso,
	flag,
	formatNational,
	formatPhone,
	parseE164,
	phoneError,
	toE164
} from './phone.ts';

describe('phone', () => {
	it('builds and parses E.164', () => {
		expect(toE164(countryByIso('BR'), '(11) 99999-8888')).toBe('+5511999998888');
		expect(toE164(countryByIso('BR'), '')).toBe('');
		expect(parseE164('+5511999998888')).toMatchObject({
			country: { iso: 'BR' },
			national: '11999998888'
		});
		// Longest code wins: +351 is Portugal, not +35x.
		expect(parseE164('+351912345678').country.iso).toBe('PT');
		// Shared +1 resolves to the preferred country, else the first listed.
		expect(parseE164('+12025550123', 'US').country.iso).toBe('US');
	});

	it('masks Brazilian numbers', () => {
		expect(formatNational(countryByIso('BR'), '11999998888')).toBe('(11) 99999-8888');
		expect(formatNational(countryByIso('BR'), '1133334444')).toBe('(11) 3333-4444');
		expect(formatNational(countryByIso('BR'), '119')).toBe('(11) 9');
		expect(formatPhone('+5511999998888')).toBe('+55 (11) 99999-8888');
	});

	it('validates', () => {
		expect(phoneError('+5511999998888')).toBe('');
		expect(phoneError('+55119999')).not.toBe('');
		expect(phoneError('+351912345678')).toBe('');
		expect(phoneError('5511999998888')).not.toBe('');
	});

	it('builds flag emoji', () => {
		expect(flag('BR')).toBe('🇧🇷');
	});
});
