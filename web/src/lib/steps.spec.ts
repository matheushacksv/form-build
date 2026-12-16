import { describe, expect, it } from 'vitest';
import { buildSteps } from './steps.ts';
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
