import { describe, expect, it } from 'vitest';
import {
	attemptsLabel,
	friendlyError,
	insertPlaceholder,
	mappableFields,
	maskToken,
	pipeTitle
} from './integrations.ts';

describe('integration helpers', () => {
	it('pipes form values into deal titles', () => {
		expect(pipeTitle('Lead {nome} · {city}', { nome: 'Ana', city: 'Recife' })).toBe(
			'Lead Ana · Recife'
		);
	});

	it('masks tokens and keeps the final four characters', () => {
		expect(maskToken('token-1234')).toBe('••••1234');
		expect(maskToken('')).toBe('');
	});

	it('translates delivery errors', () => {
		expect(friendlyError('remote returned HTTP 405')).toBe('O endereço respondeu HTTP 405');
		expect(friendlyError('Pipedrive returned HTTP 401')).toBe('Token do Pipedrive inválido (401)');
		expect(friendlyError('Pipedrive returned HTTP 429')).toBe('Limite de requisições do Pipedrive');
		expect(friendlyError('blocked webhook address')).toBe('Endereço bloqueado (rede interna)');
		expect(friendlyError('Post x: context deadline exceeded')).toBe('Tempo esgotado');
		expect(friendlyError('resposta excluída')).toBe('resposta excluída');
		expect(friendlyError('algo estranho')).toBe('algo estranho');
		expect(friendlyError(null)).toBe('');
	});

	it('pluralizes attempts', () => {
		expect(attemptsLabel(1)).toBe('1 tentativa');
		expect(attemptsLabel(3)).toBe('3 tentativas');
	});

	it('orders mappable fields by compatible type and drops page/hidden', () => {
		const f = (id: string, type: string) => ({ id, type, label: id, required: false }) as never;
		const list = [f('a', 'long_text'), f('p', 'page'), f('h', 'hidden'), f('n', 'short_text')];
		expect(mappableFields(list, 'name').map((x) => x.id)).toEqual(['n', 'a']);
	});

	it('inserts placeholders into the title', () => {
		expect(insertPlaceholder('Lead', 'nome')).toBe('Lead {nome}');
		expect(insertPlaceholder('', 'nome')).toBe('{nome}');
	});
});
