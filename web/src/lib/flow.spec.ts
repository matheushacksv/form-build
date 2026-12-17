import { describe, expect, it } from 'vitest';
import { buildFlow, conditionFields, flowWarnings, pathsCoverAllCases, simulate } from './flow.ts';
import { buildPages } from './conditions.ts';
import type { Condition, Field } from './forms.ts';
import type { EndingVariant } from './ending.ts';

const eq = (field: string, value: string): Condition => ({
	logic: 'all',
	rules: [{ field, operator: 'equals', value }]
});

const plan: Field = {
	id: 'plano',
	type: 'single_choice',
	label: 'Plano',
	required: true,
	options: [
		{ value: 'free', label: 'Grátis' },
		{ value: 'pro', label: 'Premium' }
	]
};
const q = (id: string, extra: Partial<Field> = {}): Field => ({
	id,
	type: 'short_text',
	label: id,
	required: false,
	...extra
});
const page = (id: string, extra: Partial<Field> = {}): Field => ({
	id,
	type: 'page',
	label: '',
	required: false,
	...extra
});

const fields: Field[] = [
	plan,
	page('p_free', { label: 'Grátis', condition: eq('plano', 'free') }),
	q('a'),
	page('p_pro', { label: 'Premium', condition: eq('plano', 'pro') }),
	q('b'),
	page('p_end'),
	q('c')
];
const variants: EndingVariant[] = [
	{ condition: eq('plano', 'pro'), ending: { title: 'Final Premium' } }
];

describe('buildFlow', () => {
	it('groups consecutive conditional pages into one branch that rejoins', () => {
		const { rows, endings } = buildFlow(fields, { title: 'Obrigado' }, variants);
		expect(rows.map((r) => r.kind)).toEqual(['single', 'branch', 'single']);
		const branch = rows[1];
		if (branch.kind !== 'branch') throw new Error('branch expected');
		expect(branch.pages.map((p) => p.edgeLabel)).toEqual([
			'Se Plano é igual a Grátis',
			'Se Plano é igual a Premium'
		]);
		expect(branch.canSkip).toBe(false);
		expect(endings.map((e) => e.edgeLabel)).toEqual([
			'Se Plano é igual a Premium',
			'Para todos os outros'
		]);
	});
	it('offers a skip edge when options are not all covered', () => {
		const f = fields.filter((x) => x.id !== 'p_pro' && x.id !== 'b');
		const { rows } = buildFlow(f, {}, []);
		const branch = rows.find((r) => r.kind === 'branch');
		expect(branch && branch.kind === 'branch' && branch.canSkip).toBe(true);
	});
	it('describes redirects', () => {
		const { endings } = buildFlow(
			fields,
			{ type: 'redirect', redirect_url: 'https://www.exemplo.com.br/obrigado' },
			[]
		);
		expect(endings[0].redirectHost).toBe('exemplo.com.br');
	});
});

describe('pathsCoverAllCases', () => {
	it('needs every option', () => {
		const pages = buildPages(fields).slice(1, 3);
		expect(pathsCoverAllCases(pages, fields)).toBe(true);
		expect(pathsCoverAllCases(pages.slice(0, 1), fields)).toBe(false);
	});
});

describe('simulate', () => {
	it('follows the answers like the runner', () => {
		const s = simulate(fields, {}, variants, { plano: 'pro' });
		expect([...s.pages]).toEqual(['page:', 'page:p_pro', 'page:p_end']);
		expect(s.endingIndex).toBe(0);
		const none = simulate(fields, {}, variants, {});
		expect([...none.pages]).toEqual(['page:', 'page:p_end']);
		expect(none.endingIndex).toBe(-1);
	});
});

describe('conditionFields', () => {
	it('lists only questions used in conditions', () => {
		expect(conditionFields(fields, variants).map((f) => f.id)).toEqual(['plano']);
	});
});

describe('flowWarnings', () => {
	const ids = (f: Field[], v: EndingVariant[] = []) => flowWarnings(f, {}, v).map((w) => w.id);

	it('is quiet for a healthy form', () => {
		expect(ids(fields, variants)).toEqual([]);
	});
	it('flags empty pages', () => {
		expect(ids([q('a'), page('p2')])).toEqual(['empty:page:p2']);
	});
	it('flags pages whose question comes later', () => {
		const f = [q('a'), page('p2', { condition: eq('z', 'x') }), q('b'), q('z')];
		expect(ids(f)).toEqual(['never:page:p2']);
	});
	it('flags deleted options and deleted questions', () => {
		const f = [plan, page('p2', { condition: eq('plano', 'gone') }), q('b')];
		expect(ids(f)).toContain('never:page:p2');
		const g = [q('a'), page('p2', { condition: eq('nada', 'x') }), q('b')];
		expect(ids(g)).toContain('never:page:p2');
	});
	it('only warns about later use when the rule can still match', () => {
		const cond: Condition = { logic: 'all', rules: [{ field: 'z', operator: 'is_empty' }] };
		const f = [q('a'), page('p2', { condition: cond }), q('b'), q('z')];
		expect(ids(f)).toEqual(['later:page:p2']);
	});
	it('flags questions that use a later question', () => {
		const cond: Condition = { logic: 'all', rules: [{ field: 'z', operator: 'is_empty' }] };
		expect(ids([q('a', { condition: cond }), q('z')])).toEqual(['later:a']);
	});
	it('flags unusable endings', () => {
		const v: EndingVariant[] = [
			{ condition: { logic: 'all', rules: [] }, ending: { title: 'Todos' } },
			{ condition: eq('plano', 'pro'), ending: { title: 'Depois' } },
			{ condition: undefined, ending: { title: 'Solto' } }
		];
		const w = ids([plan, q('a')], v);
		expect(w).toEqual(['after:1', 'after:2', 'default-unused']);
		expect(ids([plan, q('a')], [{ condition: eq('plano', 'zzz'), ending: {} }])).toEqual([
			'never:ending:0'
		]);
		expect(ids([plan, q('a')], [{ condition: undefined, ending: {} }])).toEqual(['nocond:0']);
	});
});
