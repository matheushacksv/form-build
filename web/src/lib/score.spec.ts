import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import { computeScore, levelInfo, maxScore, scoringProblemText, SCORE_QUESTION } from './score.ts';

const opt = (value: string, points?: number) => ({ value, label: value, points });
const fields: Field[] = [
	{
		id: 'a',
		type: 'single_choice',
		label: 'A',
		required: false,
		options: [opt('x', 10), opt('y', 40), opt('z', -5)]
	},
	{
		id: 'b',
		type: 'multiple_choice',
		label: 'B',
		required: false,
		options: [opt('p', 20), opt('q', 30), opt('r', -10), opt('s')]
	},
	{ id: 'c', type: 'short_text', label: 'C', required: false }
];

describe('maxScore', () => {
	it('uses the best single option and the positive multiple options', () =>
		expect(maxScore(fields)).toBe(90));
	it('is 0 without points and never negative', () => {
		expect(maxScore([])).toBe(0);
		expect(
			maxScore([
				{ ...fields[0], options: [opt('x', -5)] },
				{ ...fields[1], options: [opt('p')] }
			])
		).toBe(0);
	});
});

describe('computeScore', () => {
	it('is off without scoring', () => expect(computeScore(undefined, fields, {})).toBeUndefined());
	it('sums picked options and picks the level', () => {
		const s = { warm: 30, hot: 60 };
		expect(computeScore(s, fields, { a: 'y', b: ['p', 'q'] })).toEqual({
			points: 90,
			level: 'hot'
		});
		expect(computeScore(s, fields, { a: 'y' })).toEqual({ points: 40, level: 'warm' });
		expect(computeScore(s, fields, { a: 'z' })).toEqual({ points: -5, level: 'cold' });
	});
});

it('describes the pseudo question and levels', () => {
	expect(SCORE_QUESTION.options?.map((o) => o.value)).toEqual(['hot', 'warm', 'cold']);
	expect(levelInfo('warm').label).toBe('Morno');
});

it('translates scoring problems', () => {
	expect(scoringProblemText('scoring.hot', 'must be greater than warm')).toMatch(/maior que/);
	expect(scoringProblemText('scoring.warm', 'must be between -1000 and 1000')).toMatch(
		/Morno.*1000/
	);
	expect(scoringProblemText('scoring.hot', 'must be between -1000 and 1000')).toMatch(
		/Quente.*1000/
	);
	expect(scoringProblemText('layout', 'x')).toBeUndefined();
});
