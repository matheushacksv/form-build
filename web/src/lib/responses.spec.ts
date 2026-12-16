import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import { answerErrors, buildSubmission, formatAnswer, clientErrors } from './responses.ts';

const fields: Field[] = [
	{
		id: 'has_pet',
		type: 'single_choice',
		label: 'Tem pet?',
		required: true,
		options: [
			{ value: 'op_y', label: 'Sim' },
			{ value: 'op_n', label: 'Não' }
		]
	},
	{
		id: 'pet_name',
		type: 'short_text',
		label: 'Nome',
		required: true,
		condition: { logic: 'all', rules: [{ field: 'has_pet', operator: 'equals', value: 'op_y' }] }
	}
];

describe('buildSubmission', () => {
	it('drops hidden and empty answers', () => {
		expect(buildSubmission(fields, { has_pet: 'op_n', pet_name: 'Rex' })).toEqual({
			has_pet: 'op_n'
		});
		expect(buildSubmission(fields, { has_pet: 'op_y', pet_name: '' })).toEqual({ has_pet: 'op_y' });
	});
});

describe('clientErrors', () => {
	it('checks email format only when answered', () => {
		const email: Field[] = [{ id: 'mail', type: 'email', label: 'Email', required: false }];
		expect(clientErrors(email, {})).toEqual({});
		expect(Object.keys(clientErrors(email, { mail: 'joao' }))).toEqual(['mail']);
		expect(Object.keys(clientErrors(email, { mail: 'joao@x' }))).toEqual(['mail']);
		expect(clientErrors(email, { mail: 'joao@exemplo.com' })).toEqual({});
	});

	it('only flags visible required fields', () => {
		expect(Object.keys(clientErrors(fields, {}))).toEqual(['has_pet']);
		expect(Object.keys(clientErrors(fields, { has_pet: 'op_n' }))).toEqual([]);
		expect(Object.keys(clientErrors(fields, { has_pet: 'op_y' }))).toEqual(['pet_name']);
	});
});

describe('answerErrors', () => {
	it('maps API details to fields in Portuguese', () => {
		const { byField, other } = answerErrors([
			'answers.pet_name: is required',
			'answers.age: must be <= 5',
			'something else'
		]);
		expect(byField).toEqual({
			pet_name: 'Esta pergunta é obrigatória.',
			age: 'Informe um valor menor ou igual a 5.'
		});
		expect(other).toEqual(['something else']);
	});
});

describe('formatAnswer', () => {
	it('shows option labels, dates and checkboxes for humans', () => {
		expect(formatAnswer(fields[0], 'op_y')).toBe('Sim');
		expect(formatAnswer({ id: 'd', type: 'date', label: 'D', required: false }, '2026-12-16')).toBe(
			'16/12/2026'
		);
		expect(formatAnswer({ id: 'c', type: 'checkbox', label: 'C', required: false }, true)).toBe(
			'Sim'
		);
		expect(formatAnswer(fields[1], undefined)).toBe('');
	});
});
