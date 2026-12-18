// Answer piping ("Obrigado, {nome}!") and hidden fields filled from the URL.
import type { Block } from './blocks.ts';
import { isEmptyAnswer, visibleFieldIds, type Answers } from './conditions.ts';
import type { Ending } from './ending.ts';
import { isQuestion, type Field } from './forms.ts';
import { formatAnswer } from './responses.ts';

const PLACEHOLDER = /\{([a-z][a-z0-9_]*)\}/g;
const MAX_HIDDEN_LENGTH = 1000;

/** Resolves {id} to the readable answer ('' when unanswered or hidden by a condition). */
function resolver(fields: Field[], answers: Answers): (id: string) => string | undefined {
	const visible = visibleFieldIds(fields, answers);
	const byId = new Map(fields.filter(isQuestion).map((f) => [f.id, f]));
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

const blockTexts = (b: Block | undefined): string[] =>
	b
		? [b.title, b.text, ...(b.items ?? []).flatMap((i) => [i.title, i.text])].filter(
				(t): t is string => !!t
			)
		: [];

function pipeBlock(b: Block, resolve: (id: string) => string | undefined): Block {
	return {
		...b,
		...(b.title ? { title: pipeText(b.title, resolve) } : {}),
		...(b.text ? { text: pipeText(b.text, resolve) } : {}),
		...(b.items
			? {
					items: b.items.map((i) => ({
						title: pipeText(i.title, resolve),
						...(i.text ? { text: pipeText(i.text, resolve) } : {})
					}))
				}
			: {})
	};
}

/** Fields (and pages) with {field_id} placeholders in label/description replaced by answers. */
export function pipeFields(fields: Field[], answers: Answers): Field[] {
	const hasBrace = (f: Field) =>
		f.label.includes('{') ||
		f.description?.includes('{') ||
		blockTexts(f.block).some((t) => t.includes('{'));
	if (!fields.some(hasBrace)) return fields;
	const resolve = resolver(fields, answers);
	return fields.map((f) => {
		if (f.block) return hasBrace(f) ? { ...f, block: pipeBlock(f.block, resolve) } : f;
		const label = pipeText(f.label, resolve);
		const description = f.description ? pipeText(f.description, resolve) : f.description;
		return label === f.label && description === f.description ? f : { ...f, label, description };
	});
}

/** Ending with placeholders replaced; redirect_url/button_url values are URL-encoded. */
export function pipeEnding(ending: Ending, fields: Field[], answers: Answers): Ending {
	const resolve = resolver(fields, answers);
	const out: Ending = { ...ending };
	for (const k of [
		'title',
		'message',
		'button_label',
		'whatsapp_message',
		'whatsapp_label'
	] as const) {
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
