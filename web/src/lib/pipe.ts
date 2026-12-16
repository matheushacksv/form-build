// Answer piping ("Obrigado, {nome}!") and hidden fields filled from the URL.
// TODO(worker C): implement; these stubs keep everything unchanged.
import type { Answers } from './conditions.ts';
import type { Ending } from './ending.ts';
import type { Field } from './forms.ts';

/** Fields with {field_id} placeholders in label/description replaced by answers. */
export function pipeFields(fields: Field[], answers: Answers): Field[] {
	void answers;
	return fields;
}

/** Ending with placeholders replaced; redirect_url values are URL-encoded. */
export function pipeEnding(ending: Ending, fields: Field[], answers: Answers): Ending {
	void fields;
	void answers;
	return ending;
}

/** Initial answers for hidden fields, read from the page URL query string. */
export function hiddenAnswersFromUrl(
	fields: Field[],
	params: Pick<URLSearchParams, 'get' | 'has'>
): Answers {
	void fields;
	void params;
	return {};
}
