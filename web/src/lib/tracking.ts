/** Traffic-source capture for the public form (mirrors models.MetaKeys in the API). */
export const META_KEYS = [
	'utm_source',
	'utm_medium',
	'utm_campaign',
	'utm_term',
	'utm_content',
	'utm_id',
	'fbclid',
	'gclid',
	'ttclid',
	'referrer'
] as const;

export type Meta = Partial<Record<(typeof META_KEYS)[number], string>>;

const MAX_LEN = 500;

function clean(v: unknown): string {
	return typeof v === 'string' ? [...v.trim()].slice(0, MAX_LEN).join('') : '';
}

/** Only whitelisted keys, non-empty trimmed strings. */
export function pickMeta(raw: unknown): Meta {
	const out: Meta = {};
	if (!raw || typeof raw !== 'object') return out;
	for (const k of META_KEYS) {
		const v = clean((raw as Record<string, unknown>)[k]);
		if (v) out[k] = v;
	}
	return out;
}

/** Referrer URL, only when it comes from a different origin than the form's. */
function externalReferrer(referrer: string, origin: string): string {
	if (!referrer) return '';
	try {
		return new URL(referrer).origin === origin ? '' : referrer;
	} catch {
		return '';
	}
}

/**
 * Pure capture: values in the URL (and an external referrer) win over `stored` ones.
 */
export function captureMeta(
	search: string,
	referrer: string,
	origin: string,
	stored: Meta = {}
): Meta {
	const params = new URLSearchParams(search);
	const fresh: Record<string, string> = {};
	for (const k of META_KEYS) {
		if (k !== 'referrer') fresh[k] = params.get(k) ?? '';
	}
	fresh.referrer = externalReferrer(referrer, origin);
	return { ...pickMeta(stored), ...pickMeta(fresh) };
}

const storageKey = (formId: string) => `fb-meta:${formId}`;

/** Captures this visit's source and persists it for the tab session. Browser only. */
export function loadMeta(formId: string): Meta {
	let stored: Meta = {};
	try {
		stored = pickMeta(JSON.parse(sessionStorage.getItem(storageKey(formId)) ?? 'null'));
	} catch {
		// storage unavailable or corrupt: start fresh
	}
	const meta = captureMeta(location.search, document.referrer, location.origin, stored);
	try {
		sessionStorage.setItem(storageKey(formId), JSON.stringify(meta));
	} catch {
		// private mode / quota: capture still works for this page view
	}
	return meta;
}
