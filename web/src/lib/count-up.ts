// Numbers that grow from 0 on the stats block: "+500", "98%", "R$ 1.500", "4,9".

export interface CountParts {
	prefix: string;
	suffix: string;
	value: number;
	decimals: number;
	/** Thousands separator as written ('' when the number has none). */
	group: string;
	/** Decimal separator as written. */
	decimal: string;
}

/** Splits the first number of a text; null when there is none (the text is shown as is). */
export function parseCount(text: string): CountParts | null {
	const m = /\d[\d.,]*\d|\d/.exec(text);
	if (!m) return null;
	const raw = m[0];
	const dots = raw.split('.').length - 1;
	const commas = raw.split(',').length - 1;
	let decimal = ',';
	let group = '';
	if (dots && commas) {
		decimal = raw.lastIndexOf('.') > raw.lastIndexOf(',') ? '.' : ',';
		group = decimal === '.' ? ',' : '.';
	} else if (commas) {
		// pt-BR: a single comma is the decimal mark.
		if (commas > 1) group = ',';
	} else if (dots) {
		const tail = raw.slice(raw.lastIndexOf('.') + 1);
		if (dots > 1 || (tail.length === 3 && raw.indexOf('.') <= 3)) group = '.';
		else decimal = '.';
	}
	const clean = raw.split(group || '\0').join('');
	const [int, frac = ''] = clean.split(decimal);
	const value = Number(`${int}${frac ? `.${frac}` : ''}`);
	if (!Number.isFinite(value)) return null;
	return {
		prefix: text.slice(0, m.index),
		suffix: text.slice(m.index + raw.length),
		value,
		decimals: frac.length,
		group,
		decimal
	};
}

/** The text with the number at `t` of its way (0 = zero, 1 = the original value). */
export function formatCount(p: CountParts, t: number): string {
	const eased = 1 - Math.pow(1 - Math.min(Math.max(t, 0), 1), 3);
	const [int, frac] = (p.value * eased).toFixed(p.decimals).split('.');
	const grouped = p.group ? int.replace(/\B(?=(\d{3})+(?!\d))/g, p.group) : int;
	return `${p.prefix}${grouped}${frac ? p.decimal + frac : ''}${p.suffix}`;
}
