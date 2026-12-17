// "Você quis dizer …@gmail.com?": catches typos in the e-mail domain (gmial.com,
// hotmal.com, gmail.con) so a lead is not lost to an address that bounces.

/** Common providers in Brazil; a typo is matched against these. */
const DOMAINS = [
	'gmail.com',
	'hotmail.com',
	'hotmail.com.br',
	'outlook.com',
	'outlook.com.br',
	'live.com',
	'msn.com',
	'yahoo.com',
	'yahoo.com.br',
	'icloud.com',
	'me.com',
	'uol.com.br',
	'bol.com.br',
	'terra.com.br',
	'globo.com',
	'globomail.com',
	'ig.com.br',
	'protonmail.com'
];

/** Domains that do not exist but look like a known one plus ".br". */
const WRONG_BR: Record<string, string> = {
	'gmail.com.br': 'gmail.com',
	'icloud.com.br': 'icloud.com'
};

/** Misspelled endings with an obvious fix, for domains outside the list. */
const TLD_FIXES: [RegExp, string][] = [
	[/\.(con|cpm|cm|vom|xom|comm|coom|ocm|cim|clm|om)$/, '.com'],
	[/\.com\.(bt|vr|be|brr)$/, '.com.br'],
	[/\.(cmo)\.br$/, '.com.br']
];

/** Optimal string alignment distance (Levenshtein plus swapped neighbours). */
function distance(a: string, b: string): number {
	const d: number[][] = Array.from({ length: a.length + 1 }, (_, i) => [i]);
	for (let j = 1; j <= b.length; j++) d[0][j] = j;
	for (let i = 1; i <= a.length; i++) {
		for (let j = 1; j <= b.length; j++) {
			const cost = a[i - 1] === b[j - 1] ? 0 : 1;
			d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + cost);
			if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) {
				d[i][j] = Math.min(d[i][j], d[i - 2][j - 2] + 1);
			}
		}
	}
	return d[a.length][b.length];
}

/** The corrected address, or '' when the domain looks right (or is unknown). */
export function suggestEmail(value: string): string {
	// Suggested all lowercase: providers ignore case, and a clean address is what we want stored.
	const email = value.trim().toLowerCase();
	const at = email.lastIndexOf('@');
	if (at < 1) return '';
	const user = email.slice(0, at);
	const domain = email.slice(at + 1);
	if (!domain || DOMAINS.includes(domain)) return '';
	if (WRONG_BR[domain]) return `${user}@${WRONG_BR[domain]}`;

	let best = '';
	let bestDistance = Infinity;
	for (const known of DOMAINS) {
		const dist = distance(domain, known);
		if (dist < bestDistance) {
			best = known;
			bestDistance = dist;
		}
	}
	// One or two edits away from a big provider: almost surely a typo.
	// Short domains need an exact-ish match so "uol.com" does not become "bol.com.br".
	if (bestDistance <= (domain.length >= 9 ? 2 : 1)) return `${user}@${best}`;

	for (const [wrong, right] of TLD_FIXES) {
		if (wrong.test(domain)) return `${user}@${domain.replace(wrong, right)}`;
	}
	return '';
}
