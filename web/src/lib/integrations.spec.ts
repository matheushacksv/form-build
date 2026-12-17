import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import {
	cleanMappings,
	configMappings,
	legacyToMappings,
	moveItem,
	nextOwnerName,
	optionMismatch,
	optionsHint,
	ownerFromConfig,
	ownerPayload,
	suggestMappings,
	targetLabel,
	toggleUser,
	validateMappings,
	validateOwner,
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

const f = (id: string, type: Field['type'], extra: Partial<Field> = {}): Field => ({
	id,
	type,
	label: id,
	required: false,
	...extra
});

describe('pipedrive mapping helpers', () => {
	it('suggests name/email/phone', () => {
		const fields = [f('p1', 'page'), f('nome', 'short_text'), f('m', 'email'), f('t', 'phone')];
		expect(suggestMappings(fields)).toEqual([
			{ field_id: 'nome', target: 'person.name' },
			{ field_id: 'm', target: 'person.email' },
			{ field_id: 't', target: 'person.phone' }
		]);
		expect(suggestMappings([])).toEqual([]);
	});

	it('converts legacy config', () => {
		expect(legacyToMappings({ name_field: 'a', phone_field: 'c' })).toEqual([
			{ field_id: 'a', target: 'person.name' },
			{ field_id: 'c', target: 'person.phone' }
		]);
		expect(configMappings({ name_field: 'a' })).toHaveLength(1);
		expect(configMappings({ mappings: [{ field_id: 'x', target: 'deal.value' }, 3] })).toEqual([
			{ field_id: 'x', target: 'deal.value' }
		]);
	});

	it('validates mappings', () => {
		expect(validateMappings([], null).general).toMatch(/Nome/);
		const v = validateMappings(
			[
				{ field_id: 'a', target: 'person.name' },
				{ field_id: 'b', target: 'person.name' },
				{ field_id: '', target: 'person.email' }
			],
			null
		);
		expect(v.general).toBe('');
		expect(v.rows[1]).toMatch(/já está sendo usado/);
		expect(v.rows[2]).toMatch(/formulário/);
		expect(validateMappings([{ field_id: 'a', target: 'person.name' }]).rows).toEqual({});
	});

	it('labels targets', () => {
		expect(targetLabel('person.name')).toBe('Pessoa · Nome');
		const pd = {
			person: [],
			organization: [],
			deal: [{ key: 'k', name: 'Orçamento', field_type: 'double' }]
		};
		expect(targetLabel('deal.custom:k', pd)).toBe('Negócio · Orçamento');
		expect(targetLabel('deal.custom:zz', pd)).toBe('Negócio · Campo personalizado');
	});

	it('detects option mismatch and hints', () => {
		const pd = {
			key: 'k',
			name: 'N',
			field_type: 'enum',
			options: [
				{ id: 1, label: 'Sim' },
				{ id: 2, label: 'Não' }
			]
		};
		const ok = f('q', 'single_choice', { options: [{ value: 'a', label: ' sim ' }] });
		const bad = f('q', 'single_choice', { options: [{ value: 'a', label: 'Talvez' }] });
		expect(optionMismatch(ok, pd)).toBe(false);
		expect(optionMismatch(bad, pd)).toBe(true);
		expect(optionMismatch(f('t', 'short_text'), pd)).toBe(false);
		expect(optionsHint(pd)).toBe('opções: Sim, Não');
	});

	it('reorders and toggles queue', () => {
		expect(moveItem([1, 2, 3], 2, -1)).toEqual([1, 3, 2]);
		expect(moveItem([1, 2], 0, -1)).toEqual([1, 2]);
		expect(toggleUser([1], 2)).toEqual([1, 2]);
		expect(toggleUser([1, 2], 1)).toEqual([2]);
	});

	it('handles owner config', () => {
		expect(ownerFromConfig({})).toEqual({ mode: 'none', user_ids: [] });
		expect(
			ownerFromConfig({ owner: { mode: 'round_robin', user_ids: [1, 'x', 2] } }).user_ids
		).toEqual([1, 2]);
		expect(validateOwner({ mode: 'round_robin', user_ids: [1] })).toMatch(/2 usuários/);
		expect(validateOwner({ mode: 'single', user_ids: [] })).not.toBe('');
		expect(validateOwner({ mode: 'none', user_ids: [] })).toBe('');
		expect(ownerPayload({ mode: 'single', user_ids: [4, 5] }).user_ids).toEqual([4]);
		expect(cleanMappings([{ field_id: '', target: '' }])).toEqual([]);
	});

	it('names next owner', () => {
		const users = [{ id: 2, name: 'Ana', email: '' }];
		expect(nextOwnerName(2, users)).toBe('Ana');
		expect(nextOwnerName(null, users)).toBe('');
		expect(nextOwnerName(9, users)).toBe('');
	});
});
