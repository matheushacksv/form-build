// Calculator block (models.Calc in app/internal/models/block.go): starts from the answer
// of a number question and applies a few steps in order, like a pocket calculator.

import type { Answers } from './conditions.ts';

/** 'percent' keeps that percentage of the running value (20 → value × 0.20). */
export type CalcOp = 'multiply' | 'divide' | 'add' | 'subtract' | 'percent';

/** Uses either a fixed value or the answer of another number question. */
export interface CalcStep {
	op: CalcOp;
	value?: number;
	field?: string;
}

export interface Calc {
	/** Id of the number question it starts from. */
	field: string;
	steps?: CalcStep[];
}

export const MAX_CALC_STEPS = 6;

/** Ids of the questions a calculation reads. */
export const calcFields = (c: Calc | undefined): string[] =>
	c ? [c.field, ...(c.steps ?? []).map((s) => s.field)].filter((f): f is string => !!f) : [];

/** The result, or undefined while an answer is missing or the result is not a finite number. */
export function calculate(c: Calc | undefined, answers: Answers): number | undefined {
	if (!c) return undefined;
	const num = (field?: string): number | undefined => {
		const v = field ? answers[field] : undefined;
		return typeof v === 'number' && Number.isFinite(v) ? v : undefined;
	};
	let acc = num(c.field);
	for (const s of c.steps ?? []) {
		if (acc === undefined) return undefined;
		const n = s.value ?? num(s.field);
		if (typeof n !== 'number' || !Number.isFinite(n)) return undefined;
		switch (s.op) {
			case 'multiply':
				acc *= n;
				break;
			case 'divide':
				if (n === 0) return undefined;
				acc /= n;
				break;
			case 'add':
				acc += n;
				break;
			case 'subtract':
				acc -= n;
				break;
			case 'percent':
				acc = (acc * n) / 100;
				break;
			default:
				return undefined;
		}
	}
	return acc !== undefined && Number.isFinite(acc) ? acc : undefined;
}
