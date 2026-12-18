// Public side of an A/B test: remembers which version a visitor got, so the same
// person sees the same version on the next visit. The respondent never sees any of it.

import type { Variant } from './experiment.ts';

const KEY_PREFIX = 'fb-ab:';
/** `<experiment id>.<a|b>`; also checked by the inline script in app.html. */
const VALUE = /^[0-9a-fA-F-]{36}\.[ab]$/;

/** The version of a running test the API answered with. */
export interface Assignment {
	id: string;
	variant: Variant;
}

/** Remembered version of this form (`<experiment id>.<a|b>`), or null. Storage errors are ignored. */
export function readAb(formId: string): string | null {
	try {
		const v = localStorage.getItem(KEY_PREFIX + formId);
		return v && VALUE.test(v) ? v : null;
	} catch {
		return null;
	}
}

/** Remembers the answer's test, replacing an older one; forgets it when the answer has none. */
export function rememberAb(formId: string, experiment: Assignment | undefined | null): void {
	try {
		if (experiment)
			localStorage.setItem(KEY_PREFIX + formId, `${experiment.id}.${experiment.variant}`);
		else localStorage.removeItem(KEY_PREFIX + formId);
	} catch {
		// private mode or blocked storage: the visitor just gets a draw next time
	}
}

/** API path of the public form, asking for the remembered version. */
export function publicFormPath(formId: string): string {
	const ab = readAb(formId);
	return `/public/forms/${formId}${ab ? `?ab=${encodeURIComponent(ab)}` : ''}`;
}
