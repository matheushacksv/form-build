import { describe, expect, it } from 'vitest';
import {
	buildPages,
	evaluateCondition,
	visibleFieldIds,
	visiblePages,
	type Answers
} from './conditions.ts';
import {
	groupFieldErrors,
	type Condition,
	type Field,
	type Operator,
	type RuleValue
} from './forms.ts';

const cond = (field: string, operator: Operator, value?: RuleValue): Condition => ({
	logic: 'all',
	rules: [{ field, operator, ...(value === undefined ? {} : { value }) }]
});

describe('evaluateCondition', () => {
	it('is true without a condition', () => {
		expect(evaluateCondition(undefined, {})).toBe(true);
	});

	const cases: [string, Condition, Answers, boolean][] = [
		// [description, condition, answers, expected]
		['text equals', cond('a', 'equals', 'x'), { a: 'x' }, true],
		['text equals is case-sensitive', cond('a', 'equals', 'x'), { a: 'X' }, false],
		['not_equals with empty answer', cond('a', 'not_equals', 'x'), {}, true],
		['contains is case-insensitive', cond('a', 'contains', 'rio'), { a: 'Rio de Janeiro' }, true],
		['not_contains with empty answer', cond('a', 'not_contains', 'x'), {}, true],
		['multiple choice contains', cond('a', 'contains', 'b'), { a: ['a', 'b'] }, true],
		['multiple choice not_contains', cond('a', 'not_contains', 'c'), { a: ['a', 'b'] }, true],
		['number greater_than', cond('a', 'greater_than', 17), { a: 18 }, true],
		['number less_than empty', cond('a', 'less_than', 17), {}, false],
		['number equals', cond('a', 'equals', 3), { a: 3 }, true],
		['number vs string is not equal', cond('a', 'equals', 3), { a: '3' }, false],
		['date after', cond('a', 'greater_than', '2026-01-01'), { a: '2026-06-01' }, true],
		['date before', cond('a', 'less_than', '2026-01-01'), { a: '2026-06-01' }, false],
		['checkbox equals true', cond('a', 'equals', true), { a: true }, true],
		['missing checkbox equals false', cond('a', 'equals', false), {}, true],
		['missing checkbox not_equals true', cond('a', 'not_equals', true), {}, true],
		['is_empty on empty array', cond('a', 'is_empty'), { a: [] }, true],
		['is_not_empty on text', cond('a', 'is_not_empty'), { a: 'x' }, true]
	];

	it.each(cases)('%s', (_, c, answers, expected) => {
		expect(evaluateCondition(c, answers)).toBe(expected);
	});

	it('all requires every rule, any requires one', () => {
		const rules = [
			{ field: 'a', operator: 'equals' as const, value: 'x' },
			{ field: 'b', operator: 'equals' as const, value: 'y' }
		];
		expect(evaluateCondition({ logic: 'all', rules }, { a: 'x', b: 'n' })).toBe(false);
		expect(evaluateCondition({ logic: 'any', rules }, { a: 'x', b: 'n' })).toBe(true);
	});
});

describe('visibleFieldIds', () => {
	const fields: Field[] = [
		{ id: 'a', type: 'single_choice', label: 'A', required: false },
		{
			id: 'b',
			type: 'short_text',
			label: 'B',
			required: false,
			condition: cond('a', 'equals', 'yes')
		},
		{
			id: 'c',
			type: 'short_text',
			label: 'C',
			required: false,
			condition: cond('b', 'is_not_empty')
		}
	];

	it('chains conditions', () => {
		expect([...visibleFieldIds(fields, { a: 'yes', b: 'x' })]).toEqual(['a', 'b', 'c']);
	});

	it('hiding a field hides fields that depend on it, even with a stale answer', () => {
		expect([...visibleFieldIds(fields, { a: 'no', b: 'x' })]).toEqual(['a']);
	});
});

describe('groupFieldErrors', () => {
	it('groups by field and translates known messages', () => {
		const { byField, other } = groupFieldErrors([
			'fields[0].condition.rules[0].field: "idade" must be the id of a field defined before this one',
			'fields[1].label: is required',
			'fields[1]: min must be <= max',
			'fields: at most 200 fields allowed'
		]);
		expect(byField.get(0)).toEqual(['Regra 1: a pergunta usada precisa vir antes desta.']);
		expect(byField.get(1)).toEqual([
			'Escreva o texto da pergunta.',
			'O valor mínimo é maior que o máximo.'
		]);
		expect(other).toEqual(['fields: at most 200 fields allowed']);
	});
});

describe('pages', () => {
	const fields: Field[] = [
		{ id: 'has_pet', type: 'single_choice', label: 'Pet?', required: true },
		{
			id: 'pet_page',
			type: 'page',
			label: 'Seu pet',
			required: false,
			condition: cond('has_pet', 'equals', 'yes')
		},
		{ id: 'pet_name', type: 'short_text', label: 'Nome', required: true },
		{ id: 'end', type: 'page', label: 'Fim', required: false },
		{ id: 'comment', type: 'long_text', label: 'Comentário', required: false }
	];

	it('hides questions on a hidden page', () => {
		expect([...visibleFieldIds(fields, { has_pet: 'no', pet_name: 'Rex' })]).toEqual([
			'has_pet',
			'end',
			'comment'
		]);
		expect([...visibleFieldIds(fields, { has_pet: 'yes' })]).toEqual([
			'has_pet',
			'pet_page',
			'pet_name',
			'end',
			'comment'
		]);
	});

	it('splits into pages and skips hidden ones', () => {
		const pages = buildPages(fields);
		expect(pages.map((p) => p.key)).toEqual(['', 'pet_page', 'end']);
		const shown = visiblePages(pages, visibleFieldIds(fields, { has_pet: 'no' }));
		expect(shown.map((p) => p.key)).toEqual(['', 'end']);
	});

	it('a leading page marker has no implicit page before it', () => {
		expect(buildPages(fields.slice(1)).map((p) => p.key)).toEqual(['pet_page', 'end']);
	});
});

describe('hidden fields', () => {
	const fields: Field[] = [
		{ id: 'src', type: 'hidden', label: 'Src', required: false },
		{
			id: 'p',
			type: 'page',
			label: 'P',
			required: false,
			condition: {
				logic: 'all',
				rules: [{ field: 'src', operator: 'equals', value: 'never' }]
			}
		},
		{ id: 'q', type: 'short_text', label: 'Q', required: false }
	];
	it('is always visible and never a page question', () => {
		const visible = visibleFieldIds(fields, { src: 'x' });
		expect(visible.has('src')).toBe(true);
		expect(visible.has('q')).toBe(false);
		expect(buildPages(fields).flatMap((p) => p.questions.map((q) => q.id))).toEqual(['q']);
	});
	it('feeds conditions', () => {
		expect(visibleFieldIds(fields, { src: 'never' }).has('q')).toBe(true);
	});
});
