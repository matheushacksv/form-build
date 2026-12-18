import { describe, expect, it } from 'vitest';
import { buildPages, evaluateCondition, visibleFieldIds } from './conditions.ts';
import type { EndingVariant } from './ending.ts';
import {
	canMovePage,
	deletePage,
	canCreatePaths,
	createPathsForQuestion,
	endPathHere,
	existingPathValues,
	insertPage,
	movePage,
	pageUsage,
	pathOptions,
	pointAfterQuestion,
	splitCandidates,
	splitPath,
	stripCalc
} from './flow-edit.ts';
import { buildFlow, pathsCoverAllCases } from './flow.ts';
import type { Condition, Field } from './forms.ts';

const eq = (field: string, value: string): Condition => ({
	logic: 'all',
	rules: [{ field, operator: 'equals', value }]
});
const q = (id: string, extra: Partial<Field> = {}): Field => ({
	id,
	type: 'short_text',
	label: id,
	required: false,
	...extra
});
const pg = (id: string, extra: Partial<Field> = {}): Field => ({
	id,
	type: 'page',
	label: '',
	required: false,
	...extra
});
const choice = (id: string, values: string[], type: Field['type'] = 'single_choice'): Field => ({
	id,
	type,
	label: id,
	required: true,
	options: values.map((v) => ({ value: v, label: v.toUpperCase() }))
});
const ids = (f: Field[]) => f.map((x) => x.id);
const uniq = (f: Field[]) => new Set(ids(f)).size === f.length;
const renda = choice('renda', ['ate_50', 'mais_50']);

describe('insertPage', () => {
	it('appends a page with one question at the end of the flow', () => {
		const r = insertPage([q('a')], { before: 1 });
		expect(r.fields.map((f) => f.type)).toEqual(['short_text', 'page', 'short_text']);
		expect(r.pageKey).toBe(r.fields[1].id);
		expect(r.fields[1].condition).toBeUndefined();
		expect(buildPages(r.fields).map((p) => p.questions.length)).toEqual([1, 1]);
	});
	it('works on an empty form', () => {
		const r = insertPage([], { before: 0 });
		expect(r.fields).toHaveLength(2);
		expect(buildPages(r.fields)).toHaveLength(1);
	});
	it('does not steal the questions of the unmarked first page', () => {
		const f = [q('a'), q('b')];
		const r = insertPage(f, { before: 0 });
		const pages = buildPages(r.fields);
		expect(pages).toHaveLength(2);
		expect(pages[0].questions.map((x) => x.label)).toEqual(['Nova pergunta']);
		expect(pages[1].questions.map((x) => x.id)).toEqual(['a', 'b']);
		expect(uniq(r.fields)).toBe(true);
	});
	it('inherits the branch condition and lands inside the branch', () => {
		const f = [renda, pg('p1', { condition: eq('renda', 'ate_50') }), q('a'), pg('p2'), q('b')];
		const r = insertPage(f, { before: 2, condition: eq('renda', 'ate_50') });
		const pages = buildPages(r.fields);
		expect(pages.map((p) => p.key)).toEqual(['', 'p1', r.pageKey, 'p2']);
		expect(pages[2].marker?.condition).toEqual(eq('renda', 'ate_50'));
		expect(pages[3].marker?.condition).toBeUndefined();
		// the inherited condition is a copy
		expect(pages[2].marker?.condition).not.toBe(f[1].condition);
	});
	it('keeps ids unique when "etapa" and "nova_pergunta" exist', () => {
		const f = [pg('etapa'), q('nova_pergunta')];
		const r = insertPage(f, { before: 5 });
		expect(uniq(r.fields)).toBe(true);
		expect(r.pageKey).toBe('etapa_2');
		expect(r.questionId).toBe('nova_pergunta_2');
	});
	it('does not change the input', () => {
		const f = [q('a')];
		insertPage(f, { before: 0 });
		expect(f).toHaveLength(1);
	});
});

describe('splitPath', () => {
	const base = [renda, q('nome')];
	it('lists only choice questions before the spot', () => {
		const f = [q('x'), renda, choice('late', ['s']), q('z')];
		// before page 1? only one implicit page exists: end = 1
		expect(splitCandidates(f, { before: 1 }).map((c) => c.id)).toEqual(['renda', 'late']);
		const g = [q('x'), pg('p'), renda, pg('p2'), choice('late', ['s'])];
		expect(splitCandidates(g, { before: 2 }).map((c) => c.id)).toEqual(['renda']);
		expect(splitCandidates(g, { before: 0 })).toEqual([]);
	});
	it('creates one conditional page per chosen option, each with a question', () => {
		const r = splitPath(base, { before: 1 }, 'renda', ['ate_50', 'mais_50']);
		if (!r.ok) throw new Error(r.error);
		const pages = buildPages(r.fields);
		expect(pages).toHaveLength(3);
		expect(pages[1].marker?.condition).toEqual(eq('renda', 'ate_50'));
		expect(pages[2].marker?.condition).toEqual(eq('renda', 'mais_50'));
		expect(pages.slice(1).every((p) => p.questions.length === 1)).toBe(true);
		expect(r.pageKeys).toEqual([pages[1].key, pages[2].key]);
		expect(uniq(r.fields)).toBe(true);
		// the paths cover every option: no "Senão: pula"
		expect(buildFlow(r.fields, {}, []).rows.at(-1)).toMatchObject({
			kind: 'branch',
			canSkip: false
		});
	});
	it('uses only selected options and offers "skip" for the rest', () => {
		const r = splitPath(base, { before: 1 }, 'renda', ['mais_50']);
		if (!r.ok) throw new Error(r.error);
		const flow = buildFlow(r.fields, {}, []);
		expect(flow.rows.at(-1)).toMatchObject({ kind: 'branch', canSkip: true });
	});
	it('splits at the end, between shared pages, leaving later pages shared', () => {
		const f = [renda, pg('p2'), q('after')];
		const r = splitPath(f, { before: 1 }, 'renda', ['ate_50', 'mais_50']);
		if (!r.ok) throw new Error(r.error);
		const pages = buildPages(r.fields);
		expect(pages.map((p) => !!p.marker?.condition)).toEqual([false, true, true, false]);
		expect(pages[3].key).toBe('p2');
	});
	it('splits a branch again (nested): new pages carry both rules', () => {
		const f = [
			renda,
			choice('uf', ['sp', 'rj']),
			pg('p1', { condition: eq('renda', 'ate_50') }),
			q('a')
		];
		const r = splitPath(f, { before: 2, condition: eq('renda', 'ate_50') }, 'uf', ['sp', 'rj']);
		if (!r.ok) throw new Error(r.error);
		const nested = buildPages(r.fields).slice(2);
		expect(nested.map((p) => p.marker?.condition)).toEqual([
			{
				logic: 'all',
				rules: [
					{ field: 'renda', operator: 'equals', value: 'ate_50' },
					{ field: 'uf', operator: 'equals', value: 'sp' }
				]
			},
			{
				logic: 'all',
				rules: [
					{ field: 'renda', operator: 'equals', value: 'ate_50' },
					{ field: 'uf', operator: 'equals', value: 'rj' }
				]
			}
		]);
		// each nested page is only visible on its own path
		const vis = visibleFieldIds(r.fields, { renda: 'ate_50', uf: 'sp' });
		expect(vis.has(nested[0].key)).toBe(true);
		expect(vis.has(nested[1].key)).toBe(false);
	});
	it('does not offer the question the path already uses', () => {
		const f = [renda, pg('p1', { condition: eq('renda', 'ate_50') }), q('a')];
		expect(splitCandidates(f, { before: 2, condition: eq('renda', 'ate_50') })).toEqual([]);
	});
	it('refuses an "or" path with several rules', () => {
		const or: Condition = {
			logic: 'any',
			rules: [
				{ field: 'renda', operator: 'equals', value: 'a' },
				{ field: 'renda', operator: 'equals', value: 'b' }
			]
		};
		const f = [renda, choice('uf', ['sp']), pg('p', { condition: or }), q('a')];
		const r = splitPath(f, { before: 2, condition: or }, 'uf', ['sp']);
		expect(r.ok).toBe(false);
	});
	it('handles option values with special characters', () => {
		const weird = choice('plano', ['a "b"', "c'd & e", 'ç/ã é?', '50%']);
		const r = splitPath([weird, q('x')], { before: 1 }, 'plano', ['a "b"', "c'd & e", 'ç/ã é?']);
		if (!r.ok) throw new Error(r.error);
		const pages = buildPages(r.fields).slice(1);
		expect(pages.map((p) => p.marker?.condition?.rules[0].value)).toEqual([
			'a "b"',
			"c'd & e",
			'ç/ã é?'
		]);
		expect(uniq(r.fields)).toBe(true);
		expect(evaluateCondition(pages[1].marker?.condition, { plano: "c'd & e" })).toBe(true);
	});
	it('uses "contains" for multiple choice and booleans for yes/no', () => {
		const m = choice('m', ['x', 'y'], 'multiple_choice');
		const r = splitPath([m, q('z')], { before: 1 }, 'm', ['x']);
		if (!r.ok) throw new Error(r.error);
		expect(buildPages(r.fields)[1].marker?.condition?.rules[0]).toEqual({
			field: 'm',
			operator: 'contains',
			value: 'x'
		});
		const c: Field = q('sim', { type: 'checkbox' });
		const s = splitPath([c, q('z')], { before: 1 }, 'sim', ['true', 'false']);
		if (!s.ok) throw new Error(s.error);
		const pages = buildPages(s.fields);
		expect(pages.slice(1).map((p) => p.marker?.condition?.rules[0].value)).toEqual([true, false]);
		expect(pathsCoverAllCases(pages.slice(1), s.fields)).toBe(true);
	});
	it('rejects unknown questions and empty selections', () => {
		expect(splitPath(base, { before: 1 }, 'nome', ['x']).ok).toBe(false);
		expect(splitPath(base, { before: 1 }, 'renda', []).ok).toBe(false);
		expect(splitPath(base, { before: 1 }, 'renda', ['nao_existe']).ok).toBe(false);
	});
});

describe('endPathHere', () => {
	const branch = eq('renda', 'ate_50');
	// renda | [ate_50: p_low] [mais_50: p_high] | p_shared
	const flow: Field[] = [
		renda,
		pg('p_low', { condition: branch }),
		q('low'),
		pg('p_high', { condition: eq('renda', 'mais_50') }),
		q('high'),
		pg('p_shared'),
		q('shared')
	];

	it('adds a conditional ending first and excludes the branch from later shared pages', () => {
		const existing: EndingVariant[] = [
			{ condition: eq('renda', 'mais_50'), ending: { title: 'X' } }
		];
		const r = endPathHere(flow, existing, { before: 2, condition: branch });
		if (!r.ok) throw new Error(r.error);
		expect(r.endings).toHaveLength(2);
		expect(r.endings[0]).toEqual({
			condition: branch,
			ending: { title: 'Final — ATE_50' }
		});
		expect(r.endings[0].condition).not.toBe(branch);
		expect(r.endings[1]).toBe(existing[0]);
		// sibling branch is already exclusive; only the shared page changes
		expect(r.changedPages).toEqual(['Etapa 4']);
		const shared = r.fields.find((f) => f.id === 'p_shared');
		expect(shared?.condition).toEqual({
			logic: 'all',
			rules: [{ field: 'renda', operator: 'not_equals', value: 'ate_50' }]
		});
		expect(r.fields.find((f) => f.id === 'p_high')?.condition).toEqual(eq('renda', 'mais_50'));
		// behaviour: low-income respondents skip the shared page; others keep it
		const low = visibleFieldIds(r.fields, { renda: 'ate_50' });
		expect(low.has('p_shared')).toBe(false);
		expect(low.has('shared')).toBe(false);
		const high = visibleFieldIds(r.fields, { renda: 'mais_50' });
		expect(high.has('p_shared')).toBe(true);
		const none = visibleFieldIds(r.fields, {});
		expect(none.has('p_shared')).toBe(true);
	});
	it('ANDs with an existing "all" condition', () => {
		const notEmpty: Condition = {
			logic: 'all',
			rules: [{ field: 'renda', operator: 'is_not_empty' }]
		};
		const f = flow.map((x) => (x.id === 'p_shared' ? { ...x, condition: notEmpty } : x));
		const r = endPathHere(f, [], { before: 2, condition: branch });
		if (!r.ok) throw new Error(r.error);
		expect(r.fields.find((x) => x.id === 'p_shared')?.condition?.rules).toEqual([
			{ field: 'renda', operator: 'is_not_empty' },
			{ field: 'renda', operator: 'not_equals', value: 'ate_50' }
		]);
	});
	it('turns a multi-rule "all" branch into an OR of negations', () => {
		const two: Condition = {
			logic: 'all',
			rules: [
				{ field: 'renda', operator: 'equals', value: 'ate_50' },
				{ field: 'uf', operator: 'equals', value: 'sp' }
			]
		};
		const f = [
			renda,
			choice('uf', ['sp', 'rj']),
			pg('p', { condition: two }),
			q('a'),
			pg('s'),
			q('b')
		];
		const r = endPathHere(f, [], { before: 2, condition: two });
		if (!r.ok) throw new Error(r.error);
		const cond = r.fields.find((x) => x.id === 's')?.condition;
		expect(cond?.logic).toBe('any');
		expect(cond?.rules.map((x) => x.operator)).toEqual(['not_equals', 'not_equals']);
		expect(evaluateCondition(cond, { renda: 'ate_50', uf: 'sp' })).toBe(false);
		expect(evaluateCondition(cond, { renda: 'ate_50', uf: 'rj' })).toBe(true);
	});
	it('shows the later page as its own row after the branch, not as another path', () => {
		const r = endPathHere(flow, [], { before: 2, condition: branch });
		if (!r.ok) throw new Error(r.error);
		const rows = buildFlow(r.fields, {}, []).rows;
		expect(rows.map((x) => (x.kind === 'branch' ? `branch(${x.lanes.length})` : 'single'))).toEqual(
			['single', 'branch(2)', 'branch(1)']
		);
	});
	it('changes nothing when there are no later pages', () => {
		const f = flow.slice(0, 3);
		const r = endPathHere(f, [], { before: 2, condition: branch });
		if (!r.ok) throw new Error(r.error);
		expect(r.changedPages).toEqual([]);
		expect(r.fields).toEqual(f);
	});
	it('explains when a later condition cannot be combined, changing nothing', () => {
		const or: Condition = {
			logic: 'any',
			rules: [
				{ field: 'nome', operator: 'is_empty' },
				{ field: 'nome', operator: 'equals', value: 'x' }
			]
		};
		const f = flow.map((x) => (x.id === 'p_shared' ? { ...x, condition: or } : x));
		const r = endPathHere([q('nome'), ...f], [], { before: 3, condition: branch });
		expect(r).toMatchObject({ ok: false });
		if (!r.ok) expect(r.error).toContain('Lista');
	});
	it('cannot negate a greater-than rule', () => {
		const gt: Condition = {
			logic: 'all',
			rules: [{ field: 'n', operator: 'greater_than', value: 3 }]
		};
		const f = [q('n', { type: 'number' }), pg('p', { condition: gt }), q('a'), pg('s'), q('b')];
		expect(endPathHere(f, [], { before: 2, condition: gt }).ok).toBe(false);
	});
	it('refuses a path that already has its own ending, or no path', () => {
		const existing: EndingVariant[] = [{ condition: branch, ending: {} }];
		expect(endPathHere(flow, existing, { before: 2, condition: branch }).ok).toBe(false);
		expect(endPathHere(flow, [], { before: 2 }).ok).toBe(false);
	});
});

describe('deletePage / pageUsage', () => {
	const f = [
		renda,
		pg('p1'),
		q('a'),
		q('b', { condition: eq('a', 'x') }),
		pg('p2', { condition: eq('b', 'y') }),
		q('c')
	];
	it('removes the marker and its questions only', () => {
		const r = deletePage(f, [], 'p2');
		expect(ids(r.fields)).toEqual(['renda', 'p1', 'a', 'b']);
		expect(ids(deletePage(f, [], 'p1').fields)).toEqual(['renda', 'p2', 'c']);
	});
	it('deletes the unmarked first page', () => {
		expect(ids(deletePage(f, [], '').fields)).toEqual(['p1', 'a', 'b', 'p2', 'c']);
	});
	it('strips rules that used deleted questions, from pages, questions and endings', () => {
		const v: EndingVariant[] = [{ condition: eq('a', 'x'), ending: {} }];
		expect(pageUsage(f, v, 'p1')).toEqual({ fields: 1, endings: 1 });
		const r = deletePage(f, v, 'p1');
		expect(r.fields.find((x) => x.id === 'p2')?.condition).toBeUndefined();
		expect(r.endings[0].condition).toBeUndefined();
		// the input stays intact
		expect(f[4].condition).toEqual(eq('b', 'y'));
	});
	it('drops calculator steps and the start of deleted questions', () => {
		const calc = (field: string, steps: string[]): Field => ({
			...q('calc'),
			type: 'block',
			block: {
				kind: 'calculator',
				calc: {
					field,
					steps: [
						{ op: 'add', value: 2 },
						...steps.map((s) => ({ op: 'multiply' as const, field: s }))
					]
				}
			}
		});
		const g = [
			pg('p1'),
			q('a', { type: 'number' }),
			pg('p2'),
			q('b', { type: 'number' }),
			calc('b', ['a'])
		];
		expect(pageUsage(g, [], 'p1')).toEqual({ fields: 1, endings: 0 });
		const r = deletePage(g, [], 'p1');
		expect(r.fields.at(-1)?.block?.calc).toEqual({ field: 'b', steps: [{ op: 'add', value: 2 }] });
		const s = deletePage(g, [], 'p2');
		expect(s.fields.at(-1)?.block?.calc).toBeUndefined();
		// the input stays intact
		expect(g[4].block?.calc?.steps).toHaveLength(2);
		expect(stripCalc({ field: 'a' }, new Set(['z']))).toEqual({ field: 'a' });
	});
	it('ignores unknown keys', () => {
		const r = deletePage(f, [], 'nope');
		expect(r.fields).toBe(f);
		expect(pageUsage(f, [], 'nope')).toEqual({ fields: 0, endings: 0 });
	});
});

describe('movePage', () => {
	const f = [q('a'), pg('p1'), q('b'), pg('p2'), q('c'), pg('p3'), q('d')];
	const order = (x: Field[]) => ids(x).join(',');
	it('swaps shared pages with their questions', () => {
		expect(order(movePage(f, 'p2', 1))).toBe('a,p1,b,p3,d,p2,c');
		expect(order(movePage(f, 'p2', -1))).toBe('a,p2,c,p1,b,p3,d');
	});
	it('cannot move past the ends', () => {
		expect(movePage(f, 'p3', 1)).toBe(f);
		expect(canMovePage(f, 'p3', 1)).toBe(false);
		expect(canMovePage(f, 'p1', -1)).toBe(true);
	});
	it('moving the unmarked first page gives it a marker and keeps its questions', () => {
		const r = movePage(f, '', 1);
		const pages = buildPages(r);
		expect(pages.map((p) => p.questions.map((x) => x.id).join(''))).toEqual(['b', 'a', 'c', 'd']);
		expect(uniq(r)).toBe(true);
		expect(movePage([q('a'), q('b')], '', 1).length).toBe(2);
	});
	it('moving up never merges a page into the unmarked first one', () => {
		const pages = buildPages(movePage(f, 'p1', -1));
		expect(pages.map((p) => p.questions.map((x) => x.id).join(''))).toEqual(['b', 'a', 'c', 'd']);
	});
	it('moves inside a lane only, and jumps over a whole branch from a shared page', () => {
		const g = [
			renda,
			pg('top'),
			q('t'),
			pg('lo1', { condition: eq('renda', 'ate_50') }),
			q('l1'),
			pg('hi', { condition: eq('renda', 'mais_50') }),
			q('h'),
			pg('lo2', { condition: eq('renda', 'ate_50') }),
			q('l2'),
			pg('end'),
			q('e')
		];
		// lo2 is under lo1 in the same lane; hi is a separate lane
		expect(canMovePage(g, 'hi', 1)).toBe(false);
		expect(canMovePage(g, 'hi', -1)).toBe(false);
		expect(order(movePage(g, 'lo2', -1))).toBe('renda,top,t,lo2,l2,lo1,l1,hi,h,end,e');
		expect(order(movePage(g, 'lo1', 1))).toBe('renda,top,t,hi,h,lo2,l2,lo1,l1,end,e');
		// shared pages cross the entire branch
		expect(order(movePage(g, 'top', 1))).toBe(
			'renda,lo1,l1,hi,h,lo2,l2,top,t,end,e'.replace('renda,', 'renda,')
		);
		expect(order(movePage(g, 'end', -1))).toBe('renda,top,t,end,e,lo1,l1,hi,h,lo2,l2');
	});
});

describe('paths per option from the question', () => {
	const form = [renda, q('nome'), pg('p2'), q('x'), pg('p3'), q('y')];

	it('offers only single choice and yes/no, and only options with text', () => {
		expect(canCreatePaths(renda)).toBe(true);
		expect(canCreatePaths(q('c', { type: 'checkbox' }))).toBe(true);
		expect(canCreatePaths(choice('m', ['a'], 'multiple_choice'))).toBe(false);
		const blank: Field = {
			...renda,
			options: [
				{ value: 'a', label: 'A' },
				{ value: 'b', label: '  ' }
			]
		};
		expect(pathOptions(blank).map((o) => o.value)).toEqual(['a']);
		expect(pathOptions(q('c', { type: 'checkbox' })).map((o) => o.value)).toEqual([
			'true',
			'false'
		]);
	});

	it('points right after the page holding the question, on its own path', () => {
		expect(pointAfterQuestion(form, 'renda')).toEqual({ before: 1 });
		expect(pointAfterQuestion(form, 'x')).toEqual({ before: 2 });
		expect(pointAfterQuestion(form, 'nope')).toBeNull();
		const cond = eq('renda', 'ate_50');
		const f = [renda, pg('p2', { condition: cond }), choice('uf', ['sp', 'rj'])];
		expect(pointAfterQuestion(f, 'uf')).toEqual({ before: 2, condition: cond });
	});

	it('creates one path per option right after the etapa', () => {
		const r = createPathsForQuestion(form, [], 'renda', ['ate_50', 'mais_50'], false);
		if (!r.ok) throw new Error(r.error);
		const pages = buildPages(r.fields);
		expect(pages).toHaveLength(5);
		expect(pages[1].marker?.condition).toEqual(eq('renda', 'ate_50'));
		expect(pages[2].marker?.condition).toEqual(eq('renda', 'mais_50'));
		expect(pages[3].marker?.id).toBe('p2');
		expect(r.endings).toEqual([]);
		expect(uniq(r.fields)).toBe(true);
	});

	it('also creates an ending per path, hiding the later etapas from them', () => {
		const r = createPathsForQuestion(form, [], 'renda', ['ate_50', 'mais_50'], true);
		if (!r.ok) throw new Error(r.error);
		expect(r.endings).toHaveLength(2);
		expect(r.endings.map((e) => e.condition)).toEqual(
			expect.arrayContaining([eq('renda', 'ate_50'), eq('renda', 'mais_50')])
		);
		// later etapas are no longer shown to people who followed a path
		const later = r.fields.filter((f) => f.type === 'page' && ['p2', 'p3'].includes(f.id));
		for (const p of later) expect(p.condition?.rules.length).toBeGreaterThan(0);
		const answers = { renda: 'ate_50' };
		const seen = visibleFieldIds(r.fields, answers);
		expect(seen.has('x')).toBe(false);
	});

	it('works for yes/no questions', () => {
		const f = [q('sim', { type: 'checkbox' }), q('z')];
		const r = createPathsForQuestion(f, [], 'sim', ['true', 'false'], true);
		if (!r.ok) throw new Error(r.error);
		expect(r.endings).toHaveLength(2);
	});

	it('lists options that already have a path and adds only the missing ones', () => {
		const first = createPathsForQuestion(form, [], 'renda', ['ate_50'], false);
		if (!first.ok) throw new Error(first.error);
		expect(existingPathValues(first.fields, 'renda')).toEqual(['ate_50']);
		expect(existingPathValues(form, 'renda')).toEqual([]);
		const more = createPathsForQuestion(first.fields, [], 'renda', ['mais_50'], false);
		if (!more.ok) throw new Error(more.error);
		expect(existingPathValues(more.fields, 'renda').sort()).toEqual(['ate_50', 'mais_50']);
	});

	it('changes nothing when an ending cannot be created', () => {
		const taken = createPathsForQuestion(form, [], 'renda', ['ate_50'], true);
		if (!taken.ok) throw new Error(taken.error);
		const again = createPathsForQuestion(
			taken.fields.filter((f) => f.id !== taken.pageKeys[0] && f.label !== 'Nova pergunta'),
			taken.endings,
			'renda',
			['ate_50'],
			true
		);
		expect(again.ok).toBe(false);
	});

	it('fails for unknown questions', () => {
		expect(createPathsForQuestion(form, [], 'nope', ['a'], false).ok).toBe(false);
	});
});
