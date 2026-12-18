import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import { hiddenAnswersFromUrl, pipeEnding, pipeFields } from './pipe.ts';
import { buildSubmission, clientErrors } from './responses.ts';

const fields: Field[] = [
	{ id: 'nome', type: 'short_text', label: 'Nome', required: true },
	{
		id: 'plano',
		type: 'single_choice',
		label: 'Plano',
		required: false,
		options: [{ value: 'op_a', label: 'Plano A' }]
	},
	{ id: 'origem', type: 'hidden', label: 'Origem', required: false },
	{
		id: 'extra',
		type: 'short_text',
		label: 'Olá, {nome} ({plano})! {desconhecido}',
		description: 'Para {nome}',
		required: false,
		condition: { logic: 'all', rules: [{ field: 'nome', operator: 'equals', value: 'zzz' }] }
	}
];

describe('pipeFields in blocks', () => {
	const block: Field = {
		id: 'b1',
		type: 'block',
		label: '',
		required: false,
		block: {
			kind: 'benefits',
			title: 'Olá, {nome}',
			text: 'Para {nome}',
			items: [{ title: 'Plano {plano}', text: '{nome} {desconhecido}' }]
		}
	};
	it('replaces {id} in title, text and items', () => {
		const out = pipeFields([...fields, block], { nome: 'Ana', plano: 'op_a' }).at(-1)!;
		expect(out.block?.title).toBe('Olá, Ana');
		expect(out.block?.text).toBe('Para Ana');
		expect(out.block?.items).toEqual([{ title: 'Plano Plano A', text: 'Ana {desconhecido}' }]);
	});
});

describe('pipeFields', () => {
	it('replaces known ids with readable answers and keeps unknown ones', () => {
		const out = pipeFields(fields, { nome: 'Ana', plano: 'op_a' });
		expect(out[3].label).toBe('Olá, Ana (Plano A)! {desconhecido}');
		expect(out[3].description).toBe('Para Ana');
	});
	it('treats unanswered and condition-hidden answers as empty', () => {
		expect(pipeFields(fields, {})[3].label).toBe('Olá,  ()! {desconhecido}');
		const hiddenByCondition: Field[] = [
			{
				...fields[0],
				condition: { logic: 'all', rules: [{ field: 'plano', operator: 'equals', value: 'op_a' }] }
			},
			fields[1],
			{ id: 'x', type: 'short_text', label: 'Oi {nome}', required: false }
		];
		expect(pipeFields(hiddenByCondition, { nome: 'Ana' })[2].label).toBe('Oi ');
	});
	it('pipes hidden field values', () => {
		const f: Field[] = [
			fields[2],
			{ id: 'x', type: 'short_text', label: 'De {origem}', required: false }
		];
		expect(pipeFields(f, { origem: 'insta' })[1].label).toBe('De insta');
	});
});

describe('pipeEnding', () => {
	const answers = { nome: 'Ana & Bia', plano: 'op_a' };
	it('fills text and encodes urls', () => {
		const out = pipeEnding(
			{
				title: 'Obrigado, {nome}!',
				message: 'Plano {plano}',
				button_label: 'Ir {nome}',
				button_url: 'https://x.com/a?n={nome}',
				redirect_url: 'https://x.com/obrigado?n={nome}#{plano}'
			},
			fields,
			answers
		);
		expect(out.title).toBe('Obrigado, Ana & Bia!');
		expect(out.message).toBe('Plano Plano A');
		expect(out.button_label).toBe('Ir Ana & Bia');
		expect(out.button_url).toBe('https://x.com/a?n=Ana%20%26%20Bia');
		expect(out.redirect_url).toBe('https://x.com/obrigado?n=Ana%20%26%20Bia#Plano%20A');
	});
	it('never fills placeholders before the query string', () => {
		const out = pipeEnding({ redirect_url: 'https://{nome}.com/{nome}?a={nome}' }, fields, {
			nome: 'evil'
		});
		expect(out.redirect_url).toBe('https://{nome}.com/{nome}?a=evil');
	});
});

describe('hiddenAnswersFromUrl', () => {
	it('reads only hidden fields', () => {
		const params = new URLSearchParams('origem=teste&nome=x&nada=1');
		expect(hiddenAnswersFromUrl(fields, params)).toEqual({ origem: 'teste' });
	});
	it('truncates long values and skips empty ones', () => {
		const long = hiddenAnswersFromUrl(fields, new URLSearchParams('origem=' + 'a'.repeat(1500)));
		expect(String(long.origem).length).toBe(1000);
		expect(hiddenAnswersFromUrl(fields, new URLSearchParams('origem='))).toEqual({});
	});
});

describe('hidden fields in submission', () => {
	it('keeps hidden answers and skips client validation', () => {
		const f: Field[] = [{ ...fields[2], required: true }];
		expect(buildSubmission(f, { origem: 'insta' })).toEqual({ origem: 'insta' });
		expect(clientErrors(f, {})).toEqual({});
	});
});
