import { describe, expect, it } from 'vitest';
import { buildSteps, navigableSteps, trailingLoading } from './steps.ts';
import type { Field } from './forms.ts';

const fields: Field[] = [
	{ id: 'a', type: 'short_text', label: 'A', required: false },
	{ id: 'p', type: 'page', label: 'Page', description: 'Desc', required: false },
	{ id: 'b', type: 'email', label: 'B', required: false },
	{ id: 'c', type: 'checkbox', label: 'C', required: false }
];

describe('buildSteps', () => {
	it('keeps pages intact in page mode', () => {
		expect(buildSteps(fields, false).map((p) => p.questions.map((q) => q.id))).toEqual([
			['a'],
			['b', 'c']
		]);
	});
	it('splits questions and keeps the page title on each step', () => {
		const steps = buildSteps(fields, true);
		expect(steps.map((p) => p.questions[0].id)).toEqual(['a', 'b', 'c']);
		expect(steps[1].marker?.label).toBe('Page');
		expect(steps[2].marker?.label).toBe('Page');
		expect(steps[0].marker).toBeUndefined();
	});
});

const q = (id: string): Field => ({ id, type: 'short_text', label: id, required: false });
const blk = (id: string, kind: 'text' | 'loading' = 'text'): Field => ({
	id,
	type: 'block',
	label: '',
	required: false,
	block: { kind, title: id }
});
const ids = (fs: Field[]) => buildSteps(fs, false).map((s) => s.questions.map((f) => f.id));

describe('buildSteps with blocks', () => {
	it('keeps the page key in page mode without loading', () => {
		const steps = buildSteps([q('a'), blk('t'), q('b')], false);
		expect(steps).toHaveLength(1);
		expect(steps[0].key).toBe('');
		expect(steps[0].loading).toBeUndefined();
	});
	it('splits a page at a loading screen', () => {
		const steps = buildSteps([q('a'), blk('l', 'loading'), q('b')], false);
		expect(steps.map((s) => s.questions.map((f) => f.id))).toEqual([['a'], ['l'], ['b']]);
		expect(steps.map((s) => s.loading?.id)).toEqual([undefined, 'l', undefined]);
		expect(new Set(steps.map((s) => s.key)).size).toBe(3);
		expect(steps[0].key).toBe('');
	});
	it('joins blocks with the next question when one per screen', () => {
		expect(
			buildSteps([blk('t'), q('a'), q('b')], true).map((s) => s.questions.map((f) => f.id))
		).toEqual([['t', 'a'], ['b']]);
	});
	it('gives trailing blocks a step of their own when one per screen', () => {
		const steps = buildSteps([q('a'), blk('t')], true);
		expect(steps.map((s) => s.questions.map((f) => f.id))).toEqual([['a'], ['t']]);
		expect(ids([q('a'), blk('t')])).toEqual([['a', 't']]);
	});
});

describe('navigableSteps / trailingLoading', () => {
	const steps = buildSteps(
		[q('a'), blk('l1', 'loading'), q('b'), blk('l2', 'loading'), blk('l3', 'loading')],
		false
	);
	it('drops only trailing loading steps', () => {
		expect(navigableSteps(steps).map((s) => s.questions[0].id)).toEqual(['a', 'l1', 'b']);
	});
	it('finds the last trailing loading screen', () => {
		expect(trailingLoading(steps)?.id).toBe('l3');
		expect(trailingLoading(navigableSteps(steps))).toBeUndefined();
	});
	it('is empty when everything is loading', () => {
		expect(navigableSteps(buildSteps([blk('l', 'loading')], false))).toEqual([]);
	});
});
