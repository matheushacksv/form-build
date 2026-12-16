// Phone answers are stored as E.164 ("+5511999998888"): "+", country code and
// national number, digits only. The API checks the same shape (answers.go).

export interface Country {
	iso: string; // ISO 3166-1 alpha-2, also used to build the flag emoji
	name: string;
	dial: string; // country calling code, digits only
}

export const DEFAULT_COUNTRY = 'BR';

// Most common countries for a Brazilian audience; Brazil first, the rest by name.
export const COUNTRIES: Country[] = [
	{ iso: 'BR', name: 'Brasil', dial: '55' },
	{ iso: 'ZA', name: 'África do Sul', dial: '27' },
	{ iso: 'DE', name: 'Alemanha', dial: '49' },
	{ iso: 'AO', name: 'Angola', dial: '244' },
	{ iso: 'SA', name: 'Arábia Saudita', dial: '966' },
	{ iso: 'AR', name: 'Argentina', dial: '54' },
	{ iso: 'AU', name: 'Austrália', dial: '61' },
	{ iso: 'AT', name: 'Áustria', dial: '43' },
	{ iso: 'BE', name: 'Bélgica', dial: '32' },
	{ iso: 'BO', name: 'Bolívia', dial: '591' },
	{ iso: 'CV', name: 'Cabo Verde', dial: '238' },
	{ iso: 'CA', name: 'Canadá', dial: '1' },
	{ iso: 'CL', name: 'Chile', dial: '56' },
	{ iso: 'CN', name: 'China', dial: '86' },
	{ iso: 'CO', name: 'Colômbia', dial: '57' },
	{ iso: 'KR', name: 'Coreia do Sul', dial: '82' },
	{ iso: 'CR', name: 'Costa Rica', dial: '506' },
	{ iso: 'CU', name: 'Cuba', dial: '53' },
	{ iso: 'DK', name: 'Dinamarca', dial: '45' },
	{ iso: 'EG', name: 'Egito', dial: '20' },
	{ iso: 'AE', name: 'Emirados Árabes Unidos', dial: '971' },
	{ iso: 'EC', name: 'Equador', dial: '593' },
	{ iso: 'ES', name: 'Espanha', dial: '34' },
	{ iso: 'US', name: 'Estados Unidos', dial: '1' },
	{ iso: 'FI', name: 'Finlândia', dial: '358' },
	{ iso: 'FR', name: 'França', dial: '33' },
	{ iso: 'GR', name: 'Grécia', dial: '30' },
	{ iso: 'GT', name: 'Guatemala', dial: '502' },
	{ iso: 'GW', name: 'Guiné-Bissau', dial: '245' },
	{ iso: 'NL', name: 'Holanda', dial: '31' },
	{ iso: 'IN', name: 'Índia', dial: '91' },
	{ iso: 'IE', name: 'Irlanda', dial: '353' },
	{ iso: 'IL', name: 'Israel', dial: '972' },
	{ iso: 'IT', name: 'Itália', dial: '39' },
	{ iso: 'JP', name: 'Japão', dial: '81' },
	{ iso: 'MZ', name: 'Moçambique', dial: '258' },
	{ iso: 'MX', name: 'México', dial: '52' },
	{ iso: 'NO', name: 'Noruega', dial: '47' },
	{ iso: 'NZ', name: 'Nova Zelândia', dial: '64' },
	{ iso: 'PA', name: 'Panamá', dial: '507' },
	{ iso: 'PY', name: 'Paraguai', dial: '595' },
	{ iso: 'PE', name: 'Peru', dial: '51' },
	{ iso: 'PL', name: 'Polônia', dial: '48' },
	{ iso: 'PT', name: 'Portugal', dial: '351' },
	{ iso: 'GB', name: 'Reino Unido', dial: '44' },
	{ iso: 'DO', name: 'República Dominicana', dial: '1' },
	{ iso: 'RU', name: 'Rússia', dial: '7' },
	{ iso: 'ST', name: 'São Tomé e Príncipe', dial: '239' },
	{ iso: 'SE', name: 'Suécia', dial: '46' },
	{ iso: 'CH', name: 'Suíça', dial: '41' },
	{ iso: 'TL', name: 'Timor-Leste', dial: '670' },
	{ iso: 'TR', name: 'Turquia', dial: '90' },
	{ iso: 'UA', name: 'Ucrânia', dial: '380' },
	{ iso: 'UY', name: 'Uruguai', dial: '598' },
	{ iso: 'VE', name: 'Venezuela', dial: '58' }
];

const byIso = new Map(COUNTRIES.map((c) => [c.iso, c]));

export const countryByIso = (iso: string): Country => byIso.get(iso) ?? byIso.get(DEFAULT_COUNTRY)!;

/** Flag emoji from the ISO code (regional indicator symbols). */
export const flag = (iso: string) =>
	String.fromCodePoint(...[...iso.toUpperCase()].map((ch) => 0x1f1e6 + ch.charCodeAt(0) - 65));

/** Max national digits so the full number stays within E.164's 15 digits. */
export const maxNationalDigits = (c: Country) => 15 - c.dial.length;

export const toE164 = (c: Country, national: string): string => {
	const digits = national.replace(/\D/g, '');
	return digits ? `+${c.dial}${digits}` : '';
};

/**
 * Splits an E.164 value into country and national digits. Codes shared by several
 * countries (+1) resolve to the preferred one, else the first in the list.
 */
export function parseE164(
	value: string,
	preferred = DEFAULT_COUNTRY
): {
	country: Country;
	national: string;
} {
	const digits = value.replace(/\D/g, '');
	const matches = COUNTRIES.filter((c) => digits.startsWith(c.dial));
	if (!value.startsWith('+') || matches.length === 0) {
		return { country: countryByIso(preferred), national: digits };
	}
	const longest = Math.max(...matches.map((c) => c.dial.length));
	const best = matches.filter((c) => c.dial.length === longest);
	const country = best.find((c) => c.iso === preferred) ?? best[0];
	return { country, national: digits.slice(country.dial.length) };
}

/** Formats national digits for display: Brazilian mask, plain digits elsewhere. */
export function formatNational(c: Country, national: string): string {
	const d = national.replace(/\D/g, '');
	if (c.iso !== 'BR') return d;
	if (d.length <= 2) return d.length ? `(${d}` : '';
	const ddd = d.slice(0, 2);
	const rest = d.slice(2);
	const split = rest.length > 8 ? 5 : 4; // mobile numbers have 9 digits
	return rest.length > split
		? `(${ddd}) ${rest.slice(0, split)}-${rest.slice(split)}`
		: `(${ddd}) ${rest}`;
}

/** Human-readable phone for lists: "+55 (11) 99999-8888". */
export function formatPhone(value: string): string {
	if (!value.startsWith('+')) return value;
	const { country, national } = parseE164(value);
	return `+${country.dial} ${formatNational(country, national)}`.trim();
}

/** Error message for an E.164 value, or '' when it looks valid. */
export function phoneError(value: string): string {
	const { country, national } = parseE164(value);
	if (!/^\+[1-9]\d{7,14}$/.test(value)) return 'Informe um telefone válido.';
	if (country.iso === 'BR' && (national.length < 10 || national.length > 11))
		return 'Informe o DDD e o número, como (11) 99999-8888.';
	return '';
}
