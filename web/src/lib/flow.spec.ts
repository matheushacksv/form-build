import { describe, expect, it } from 'vitest';
import {
	buildFlow,
	conditionFields,
	conditionsExclusive,
	flowWarnings,
	pathsCoverAllCases,
	simulate
} from './flow.ts';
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

describe('coverage with "any" conditions and short labels', () => {
	const fat: Field = {
		id: 'fat',
		type: 'single_choice',
		label: 'Qual é o faturamento?',
		required: true,
		options: [
			{ value: 'a', label: 'Até R$ 50 mil' },
			{ value: 'b', label: 'De R$ 50 mil a R$ 200 mil' },
			{ value: 'c', label: 'Acima de R$ 200 mil' }
		]
	};
	const any = (...vals: string[]): Condition => ({
		logic: 'any',
		rules: vals.map((v) => ({ field: 'fat', operator: 'equals', value: v }))
	});
	const f = [
		fat,
		page('p1', { condition: any('a', 'b') }),
		q('x'),
		page('p2', { condition: eq('fat', 'c') }),
		q('y')
	];

	it('counts options joined by "any" as covered', () => {
		const pages = buildPages(f).slice(1);
		expect(pathsCoverAllCases(pages, f)).toBe(true);
		expect(pathsCoverAllCases(pages.slice(0, 1), f)).toBe(false);
		const row = buildFlow(f, {}, []).rows[1];
		expect(row.kind === 'branch' && row.canSkip).toBe(false);
	});
	it('is not simple with "all" over several rules or other operators', () => {
		const all: Condition = { logic: 'all', rules: any('a', 'b').rules };
		const g = [
			fat,
			page('p1', { condition: all }),
			q('x'),
			page('p2', { condition: eq('fat', 'c') }),
			q('y')
		];
		expect(pathsCoverAllCases(buildPages(g).slice(1), g)).toBe(false);
		const ne: Condition = {
			logic: 'all',
			rules: [{ field: 'fat', operator: 'not_equals', value: 'c' }]
		};
		const h = [
			fat,
			page('p1', { condition: ne }),
			q('x'),
			page('p2', { condition: eq('fat', 'c') }),
			q('y')
		];
		expect(pathsCoverAllCases(buildPages(h).slice(1), h)).toBe(false);
	});
	it('labels lanes with the answers only and names the shared question once', () => {
		const row = buildFlow(f, {}, []).rows[1];
		if (row.kind !== 'branch') throw new Error('branch expected');
		expect(row.question).toBe('Qual é o faturamento?');
		expect(row.pages.map((p) => p.answerLabel)).toEqual([
			'Até R$ 50 mil ou De R$ 50 mil a R$ 200 mil',
			'Acima de R$ 200 mil'
		]);
		expect(row.pages[1].edgeLabel).toBe('Se Qual é o faturamento? é igual a Acima de R$ 200 mil');
	});
	it('puts conditions that can hold together in separate rows', () => {
		const g = [
			fat,
			plan,
			page('p1', { condition: eq('fat', 'a') }),
			q('x'),
			page('p2', { condition: eq('plano', 'pro') }),
			q('y')
		];
		const { rows } = buildFlow(g, {}, []);
		expect(rows.map((r) => r.kind)).toEqual(['single', 'branch', 'branch']);
		expect(rows.map((r) => r.kind === 'branch' && r.question)).toEqual([false, fat.label, 'Plano']);
	});
	it('does not show a "not equal" page as a sibling of the options it overlaps', () => {
		const ne: Condition = {
			logic: 'all',
			rules: [{ field: 'fat', operator: 'not_equals', value: 'a' }]
		};
		const g = [
			fat,
			page('p1', { condition: eq('fat', 'a') }),
			q('x'),
			page('p2', { condition: eq('fat', 'b') }),
			q('y'),
			page('p3', { condition: ne }),
			q('z'),
			page('p4', { condition: ne }),
			q('w')
		];
		const { rows } = buildFlow(g, {}, []);
		expect(rows.map((r) => (r.kind === 'branch' ? r.pages.length : 1))).toEqual([1, 2, 2]);
		const last = rows[2];
		// p3 and p4 share a condition: one lane with two stacked pages
		expect(last.kind === 'branch' && last.lanes.map((l) => l.length)).toEqual([2]);
		expect(last.kind === 'branch' && last.canSkip).toBe(true);
	});
	it('does the same for endings', () => {
		const v: EndingVariant[] = [
			{ condition: any('a', 'b'), ending: {} },
			{ condition: eq('fat', 'c'), ending: {} }
		];
		const flow = buildFlow([fat, q('x')], {}, v);
		expect(flow.endingQuestion).toBe('Qual é o faturamento?');
		expect(flow.endings.map((e) => e.answerLabel)).toEqual([
			'Até R$ 50 mil ou De R$ 50 mil a R$ 200 mil',
			'Acima de R$ 200 mil',
			''
		]);
		expect(buildFlow(f, {}, []).endingQuestion).toBeUndefined();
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
	it('does not call a rule on the lead temperature impossible', () =>
		expect(ids([plan], [{ condition: eq('_score', 'hot'), ending: {} }])).toEqual([]));
});

describe('conditionsExclusive', () => {
	const rule = (operator: Condition['rules'][number]['operator'], value: string) => ({
		field: 'x',
		operator,
		value
	});
	const all = (...rules: Condition['rules']): Condition => ({ logic: 'all', rules });
	const any = (...rules: Condition['rules']): Condition => ({ logic: 'any', rules });
	it('detects different equals values and opposite operators', () => {
		expect(conditionsExclusive(all(rule('equals', 'a')), all(rule('equals', 'b')))).toBe(true);
		expect(conditionsExclusive(all(rule('equals', 'a')), all(rule('equals', 'a')))).toBe(false);
		expect(conditionsExclusive(all(rule('equals', 'a')), all(rule('not_equals', 'a')))).toBe(true);
		expect(conditionsExclusive(all(rule('contains', 'a')), all(rule('not_contains', 'a')))).toBe(
			true
		);
		expect(conditionsExclusive(all(rule('equals', 'a')), all(rule('not_equals', 'b')))).toBe(false);
	});
	it('needs every alternative of an "any" to conflict', () => {
		expect(
			conditionsExclusive(any(rule('equals', 'a'), rule('equals', 'b')), all(rule('equals', 'c')))
		).toBe(true);
		expect(
			conditionsExclusive(any(rule('equals', 'a'), rule('equals', 'b')), all(rule('equals', 'b')))
		).toBe(false);
	});
	it('is false without conditions', () => {
		expect(conditionsExclusive(undefined, all(rule('equals', 'a')))).toBe(false);
	});
});

describe('ended branches', () => {
	const sel: Field = {
		id: 'fat',
		type: 'single_choice',
		label: 'Faturamento',
		required: true,
		options: [
			{ value: 'a', label: 'Até 50 mil' },
			{ value: 'b', label: 'Mais de 50 mil' }
		]
	};
	const notB: Condition = {
		logic: 'all',
		rules: [{ field: 'fat', operator: 'not_equals', value: 'b' }]
	};
	const f = [
		sel,
		page('p2', { condition: eq('fat', 'a') }),
		q('x'),
		page('p3', { condition: eq('fat', 'b') }),
		q('y'),
		page('contato', { condition: notB }),
		q('mail')
	];
	const v: EndingVariant[] = [
		{ condition: eq('fat', 'b'), ending: { title: 'Final — Mais de 50 mil' } },
		{ condition: eq('fat', 'zzz'), ending: { title: 'Outro' } }
	];

	it('draws the ending under its branch and out of the bottom row', () => {
		const flow = buildFlow(f, {}, v);
		const branch = flow.rows[1];
		if (branch.kind !== 'branch') throw new Error('branch expected');
		expect(branch.lanes.map((l) => l[0].title)).toEqual(['Etapa 2', 'Etapa 3']);
		expect(branch.laneEndings).toEqual([-1, 0]);
		expect(flow.endings.map((e) => e.inline)).toEqual([true, false, false]);
	});
	it('shows later pages as plain continuation, hiding the exclusion', () => {
		const flow = buildFlow(f, {}, v);
		expect(flow.rows.map((r) => r.kind)).toEqual(['single', 'branch', 'single']);
		const last = flow.rows[2];
		if (last.kind !== 'single') throw new Error('single expected');
		expect(last.page.edgeLabel).toBe('');
		expect(last.page.conditional).toBe(false);
		expect(last.page.note).toContain('não encerrou');
		// the real condition is kept for edits
		expect(last.page.condition).toEqual(notB);
		const branch = flow.rows[1];
		expect(branch.kind === 'branch' && branch.canSkip).toBe(false);
	});
	it('keeps the rest of a page condition when stripping the exclusion', () => {
		const own: Condition = {
			logic: 'all',
			rules: [{ field: 'mail', operator: 'is_empty' }, ...notB.rules]
		};
		const g = f.map((x) => (x.id === 'contato' ? { ...x, condition: own } : x));
		const last = buildFlow(g, {}, v).rows[2];
		expect(last.kind === 'branch' && last.pages[0].edgeLabel).toContain('mail');
	});
	it('does not end a branch whose later pages are still shared', () => {
		const g = f.map((x) => (x.id === 'contato' ? { ...x, condition: undefined } : x));
		const flow = buildFlow(g, {}, v);
		const branch = flow.rows[1];
		expect(branch.kind === 'branch' && branch.laneEndings).toEqual([-1, -1]);
		expect(flow.endings[0].inline).toBe(false);
	});
	it('ends a last branch with no later pages', () => {
		const flow = buildFlow(f.slice(0, 5), {}, v.slice(0, 1));
		const branch = flow.rows[1];
		expect(branch.kind === 'branch' && branch.laneEndings).toEqual([-1, 0]);
	});
	it('still simulates with the real data', () => {
		const s = simulate(f, {}, v, { fat: 'b' });
		expect([...s.pages]).toEqual(['page:', 'page:p3']);
		expect(s.endingIndex).toBe(0);
		expect([...simulate(f, {}, v, { fat: 'a' }).pages]).toEqual([
			'page:',
			'page:p2',
			'page:contato'
		]);
	});
});
