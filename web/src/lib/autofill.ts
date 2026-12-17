// Mobile keyboard and browser autofill hints for text questions, so the phone shows
// the right keyboard and offers the person's saved name/e-mail with one tap.
import type { Field } from './forms.ts';

export interface InputHints {
	autocomplete?: HTMLInputElement['autocomplete'];
	autocapitalize?: 'off' | 'words' | 'sentences';
	inputmode?: 'email' | 'text';
	spellcheck?: boolean;
}

const normalize = (s: string) =>
	s
		.toLowerCase()
		.normalize('NFD')
		.replace(/[\u0300-\u036f]/g, '');

/** Hints for a short text or e-mail question; name questions are guessed from the label. */
export function inputHints(field: Pick<Field, 'type' | 'label'>): InputHints {
	if (field.type === 'email') {
		return { autocomplete: 'email', autocapitalize: 'off', inputmode: 'email', spellcheck: false };
	}
	if (field.type !== 'short_text') return {};

	const label = normalize(field.label ?? '');
	if (!/\bnome\b|\bsobrenome\b/.test(label)) return {};
	// "Nome da empresa", "nome do seu negócio"...: the company, not the person.
	if (/empresa|negocio|companhia|organizacao|loja|marca|escola|instituicao/.test(label)) {
		return { autocomplete: 'organization', autocapitalize: 'words' };
	}
	// "Nome do pet", "nome do seu filho"...: someone or something else.
	if (/\bnome d[oa]s? /.test(label)) {
		return { autocapitalize: 'words' };
	}
	const hints: InputHints = { autocapitalize: 'words', spellcheck: false };
	if (/\bsobrenome\b/.test(label) && !/\bnome e sobrenome\b/.test(label)) {
		hints.autocomplete = 'family-name';
	} else if (/primeiro nome/.test(label)) {
		hints.autocomplete = 'given-name';
	} else {
		hints.autocomplete = 'name';
	}
	return hints;
}
