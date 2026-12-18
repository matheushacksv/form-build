import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import {
	cleanMappings,
	configMappings,
	legacyToMappings,
	moveItem,
	cycleSummary,
	equalWeights,
	formatPercent,
	nextAssignments,
	nextOwnerName,
	parsePercent,
	validateWeights,
	weightedCycle,
	weightsTotal,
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
	LEAD_SOURCES,
	sourceLabel,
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
		expect(friendlyError('meta returned HTTP 400: Invalid OAuth access token.')).toBe(
			'Token da Meta inválido ou expirado'
		);
		expect(friendlyError('meta returned HTTP 400: Invalid parameter')).toBe(
			'A Meta recusou: Invalid parameter'
		);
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

describe('weighted distribution', () => {
	it('matches the shared Go vectors', () => {
		expect(weightedCycle([37.5, 37.5, 25], 3)).toEqual([0, 1, 2, 0, 1, 2, 0, 1]);
		expect(weightedCycle([60, 40], 2)).toEqual([0, 1, 0, 1, 0]);
		expect(weightedCycle([40, 40, 20], 3)).toEqual([0, 1, 2, 0, 1]);
		expect(weightedCycle(undefined, 3)).toEqual([0, 1, 2]);
	});
	it('parses and formats percentages', () => {
		expect(parsePercent('37,5')).toBe(37.5);
		expect(parsePercent('37.5')).toBe(37.5);
		expect(parsePercent('abc')).toBeNaN();
		expect(parsePercent('')).toBeNaN();
		expect(formatPercent(37.5)).toBe('37,5');
	});
	it('splits equally with the last absorbing rounding', () => {
		expect(equalWeights(3)).toEqual([33.33, 33.33, 33.34]);
		expect(equalWeights(2)).toEqual([50, 50]);
		expect(weightsTotal(equalWeights(7))).toBe(100);
	});
	it('validates weights', () => {
		expect(validateWeights([50, 50])).toBe('');
		expect(validateWeights([50, 45])).toMatch(/100%/);
		expect(validateWeights([100, 0])).not.toBe('');
		expect(validateWeights([33.333, 66.667])).toMatch(/casas/);
		expect(validateWeights([NaN, 100])).not.toBe('');
	});
	it('payload sends weights only in porcentagens mode', () => {
		expect(ownerPayload({ mode: 'round_robin', user_ids: [1, 2] })).toEqual({
			mode: 'round_robin',
			user_ids: [1, 2]
		});
		expect(
			ownerPayload({ mode: 'round_robin', user_ids: [1, 2], weights: [60, 40] }).weights
		).toEqual([60, 40]);
		expect(
			ownerFromConfig({ owner: { mode: 'round_robin', user_ids: [1, 2], weights: [60, 40] } })
				.weights
		).toEqual([60, 40]);
		expect(validateOwner({ mode: 'round_robin', user_ids: [1, 2], weights: [60, 30] })).not.toBe(
			''
		);
	});
	it('describes the cycle in words', () => {
		const names = ['Ana', 'Bruno', 'Carla'];
		const c = weightedCycle([37.5, 37.5, 25], 3);
		expect(cycleSummary(c, names)).toBe(
			'A cada 8 leads: Ana recebe 3, Bruno recebe 3, Carla recebe 2.'
		);
		expect(cycleSummary([0, 1], ['A', 'B'])).toBe(
			'A cada 2 leads: A recebe 1 lead, B recebe 1 lead.'
		);
		expect(nextAssignments(c, names, 3, 0, 4)).toEqual(['Ana', 'Bruno', 'Carla', 'Ana']);
		expect(nextAssignments(c, names, null, 2, 2)).toEqual(['Carla', 'Ana']);
	});
});

describe('pipedrive account helpers', () => {
	it('status text', async () => {
		const { accountStatusText, tokenTail } = await import('./integrations.ts');
		expect(accountStatusText({ company_name: 'Acme', user_name: 'Ana' })).toBe(
			'Conectado a Acme como Ana'
		);
		expect(accountStatusText({ company_name: 'Acme', user_name: null })).toBe('Conectado a Acme');
		expect(accountStatusText({ company_name: null, user_name: null })).toBe('Conectado');
		expect(tokenTail('1234')).toBe('termina em 1234');
		expect(tokenTail(null)).toBe('');
	});
	it('error mapping', async () => {
		const { connectError, isNotConnectedError } = await import('./integrations.ts');
		const { ApiError } = await import('./api.ts');
		expect(connectError(new ApiError(400, 'invalid_token'))).toBe(
			'Token inválido. Confira no Pipedrive e tente de novo.'
		);
		expect(connectError(new ApiError(502, 'bad_gateway'))).toBe(
			'Não foi possível falar com o Pipedrive agora.'
		);
		expect(isNotConnectedError(new ApiError(409, 'pipedrive_not_connected'))).toBe(true);
		expect(isNotConnectedError(new ApiError(409, 'other'))).toBe(false);
		expect(isNotConnectedError(new Error('x'))).toBe(false);
	});
});

it('offers the lead score as a Pipedrive source', () => {
	expect(LEAD_SOURCES.map((s) => s.id)).toEqual(
		expect.arrayContaining(['score.points', 'score.level'])
	);
	expect(sourceLabel('score.points', [])).toBe('Pontuação do lead');
});
