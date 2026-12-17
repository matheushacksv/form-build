import { describe, expect, it } from 'vitest';
import { inputHints } from './autofill.ts';

const short = (label: string) => inputHints({ type: 'short_text', label });

describe('inputHints', () => {
	it('gives e-mail questions the e-mail keyboard and autofill', () => {
		expect(inputHints({ type: 'email', label: 'Seu e-mail' })).toEqual({
			autocomplete: 'email',
			autocapitalize: 'off',
			inputmode: 'email',
			spellcheck: false
		});
	});

	it('guesses person name questions from the label', () => {
		expect(short('Qual é o seu nome?').autocomplete).toBe('name');
		expect(short('Nome completo').autocomplete).toBe('name');
		expect(short('Nome e sobrenome').autocomplete).toBe('name');
		expect(short('NOME').autocomplete).toBe('name');
		expect(short('Primeiro nome').autocomplete).toBe('given-name');
		expect(short('Sobrenome').autocomplete).toBe('family-name');
		expect(short('Qual é o seu nome?').autocapitalize).toBe('words');
	});

	it('uses organization for company names', () => {
		expect(short('Qual é o nome da sua empresa?').autocomplete).toBe('organization');
		expect(short('Nome do negócio').autocomplete).toBe('organization');
	});

	it('does not autofill other names or unrelated questions', () => {
		expect(short('Nome do seu filho').autocomplete).toBeUndefined();
		expect(short('Qual sua cidade?')).toEqual({});
		expect(short('Renome')).toEqual({});
		expect(inputHints({ type: 'long_text', label: 'Seu nome' })).toEqual({});
	});
});
