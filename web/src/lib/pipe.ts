// Answer piping ("Obrigado, {nome}!") and hidden fields filled from the URL.
import { isEmptyAnswer, visibleFieldIds, type Answers } from './conditions.ts';
import type { Ending } from './ending.ts';
import type { Field } from './forms.ts';
import { formatAnswer } from './responses.ts';

const PLACEHOLDER = /\{([a-z][a-z0-9_]*)\}/g;
const MAX_HIDDEN_LENGTH = 1000;

/** Resolves {id} to the readable answer ('' when unanswered or hidden by a condition). */
function resolver(fields: Field[], answers: Answers): (id: string) => string | undefined {
	const visible = visibleFieldIds(fields, answers);
	const byId = new Map(fields.filter((f) => f.type !== 'page').map((f) => [f.id, f]));
	return (id) => {
		const f = byId.get(id);
		if (!f) return undefined;
		const value = answers[id];
		if (!visible.has(id) || isEmptyAnswer(value)) return '';
		return formatAnswer(f, value);
	};
}

function pipeText(text: string, resolve: (id: string) => string | undefined): string {
	return text.replace(PLACEHOLDER, (match, id: string) => resolve(id) ?? match);
}

/** Like pipeText for links: values are URL-encoded and only the query/fragment is filled. */
function pipeUrl(url: string, resolve: (id: string) => string | undefined): string {
	const cut = url.search(/[?#]/);
	if (cut < 0) return url;
	const tail = url.slice(cut).replace(PLACEHOLDER, (match, id: string) => {
		const v = resolve(id);
		return v === undefined ? match : encodeURIComponent(v);
	});
	return url.slice(0, cut) + tail;
}

/** Fields (and pages) with {field_id} placeholders in label/description replaced by answers. */
export function pipeFields(fields: Field[], answers: Answers): Field[] {
	if (!fields.some((f) => f.label.includes('{') || f.description?.includes('{'))) return fields;
	const resolve = resolver(fields, answers);
	return fields.map((f) => {
		const label = pipeText(f.label, resolve);
		const description = f.description ? pipeText(f.description, resolve) : f.description;
		return label === f.label && description === f.description ? f : { ...f, label, description };
	});
}

/** Ending with placeholders replaced; redirect_url/button_url values are URL-encoded. */
export function pipeEnding(ending: Ending, fields: Field[], answers: Answers): Ending {
	const resolve = resolver(fields, answers);
	const out: Ending = { ...ending };
	for (const k of ['title', 'message', 'button_label'] as const) {
		if (out[k]) out[k] = pipeText(out[k], resolve);
	}
	for (const k of ['button_url', 'redirect_url'] as const) {
		if (out[k]) out[k] = pipeUrl(out[k], resolve);
	}
	return out;
}

/** Initial answers for hidden fields, read from the page URL query string. */
export function hiddenAnswersFromUrl(
	fields: Field[],
	params: Pick<URLSearchParams, 'get' | 'has'>
): Answers {
	const out: Answers = {};
	for (const f of fields) {
		if (f.type !== 'hidden' || !params.has(f.id)) continue;
		const v = params.get(f.id);
		if (v) out[f.id] = [...v].slice(0, MAX_HIDDEN_LENGTH).join('');
	}
	return out;
}
