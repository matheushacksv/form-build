import { describe, expect, it } from 'vitest';
import { captureMeta, pickMeta } from './tracking.ts';

const O = 'https://forms.test';

describe('captureMeta', () => {
	it('reads whitelisted params and ignores others', () => {
		expect(captureMeta('?utm_source=ig&utm_campaign=x&foo=bar', '', O)).toEqual({
			utm_source: 'ig',
			utm_campaign: 'x'
		});
	});
	it('trims, drops empty, truncates to 500 chars', () => {
		const m = captureMeta(`?utm_source=%20a%20&utm_medium=%20&gclid=${'z'.repeat(600)}`, '', O);
		expect(m.utm_source).toBe('a');
		expect(m.utm_medium).toBeUndefined();
		expect(m.gclid).toHaveLength(500);
	});
	it('keeps referrer only from another origin', () => {
		expect(captureMeta('', 'https://forms.test/x', O)).toEqual({});
		expect(captureMeta('', 'https://google.com/', O)).toEqual({ referrer: 'https://google.com/' });
		expect(captureMeta('', 'not a url', O)).toEqual({});
	});
	it('URL wins over stored, stored fills the gaps', () => {
		expect(captureMeta('?utm_source=new', '', O, { utm_source: 'old', utm_medium: 'cpc' })).toEqual(
			{ utm_source: 'new', utm_medium: 'cpc' }
		);
	});
	it('keeps stored referrer when current one is internal', () => {
		expect(captureMeta('', 'https://forms.test/', O, { referrer: 'https://g.com/' })).toEqual({
			referrer: 'https://g.com/'
		});
	});
});

describe('pickMeta', () => {
	it('rejects bad input', () => {
		expect(pickMeta(null)).toEqual({});
		expect(pickMeta({ utm_source: 5, foo: 'x', gclid: 'ok' })).toEqual({ gclid: 'ok' });
	});
});
