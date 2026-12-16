// Client-side port of app/internal/models/answers.go (EvaluateCondition).
// Keep both in sync: the API is the source of truth when responses are submitted.

import type { Condition, Field, Rule } from './forms.ts';

export type Answer = string | number | boolean | string[] | null | undefined;
export type Answers = Record<string, Answer>;

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export function isEmptyAnswer(v: Answer): boolean {
	return (
		v === undefined || v === null || v === '' || v === false || (Array.isArray(v) && v.length === 0)
	);
}

function evaluateRule(r: Rule, answers: Answers): boolean {
	let a = answers[r.field];
	const empty = isEmptyAnswer(a);

	if (r.operator === 'is_empty') return empty;
	if (r.operator === 'is_not_empty') return !empty;

	// A missing checkbox counts as unchecked.
	if (typeof r.value === 'boolean' && (a === undefined || a === null)) a = false;

	switch (r.operator) {
		case 'equals':
		case 'not_equals': {
			if (typeof a !== 'string' && typeof a !== 'number' && typeof a !== 'boolean') {
				return r.operator === 'not_equals' && empty;
			}
			const equal = typeof a === typeof r.value && a === r.value;
			return r.operator === 'equals' ? equal : !equal;
		}
		case 'contains':
		case 'not_contains': {
			if (empty && r.operator === 'not_contains') return true;
			if (typeof r.value !== 'string') return false;
			let matched: boolean;
			if (typeof a === 'string') matched = a.toLowerCase().includes(r.value.toLowerCase());
			else if (Array.isArray(a)) matched = a.includes(r.value);
			else return false;
			return r.operator === 'contains' ? matched : !matched;
		}
		case 'greater_than':
		case 'less_than': {
			if (empty) return false;
			if (typeof a === 'number' && typeof r.value === 'number') {
				return r.operator === 'greater_than' ? a > r.value : a < r.value;
			}
			if (typeof a === 'string' && typeof r.value === 'string') {
				if (!DATE_RE.test(a) || !DATE_RE.test(r.value)) return false;
				// YYYY-MM-DD compares correctly as a string.
				return r.operator === 'greater_than' ? a > r.value : a < r.value;
			}
			return false;
		}
	}
	return false;
}

/** Whether a field with this condition is visible. No condition means visible. */
export function evaluateCondition(c: Condition | undefined, answers: Answers): boolean {
	if (!c || c.rules.length === 0) return true;
	if (c.logic === 'all') return c.rules.every((r) => evaluateRule(r, answers));
	if (c.logic === 'any') return c.rules.some((r) => evaluateRule(r, answers));
	return false;
}

/**
 * Walks fields in order like ValidateAnswers: a field is visible when its condition
 * holds against the answers of earlier visible fields. Hidden fields count as empty.
 * Hidden-type fields are always visible. Page markers are included when the page is visible; questions on a hidden page are hidden.
 */
export function visibleFieldIds(fields: Field[], answers: Answers): Set<string> {
	const visible = new Set<string>();
	const cleaned: Answers = {};
	let pageVisible = true;
	for (const f of fields) {
		if (f.type === 'page') {
			pageVisible = evaluateCondition(f.condition, cleaned);
			if (pageVisible) visible.add(f.id);
			continue;
		}
		if (f.type === 'hidden') {
			// Hidden fields (filled from the URL) are always part of the submission.
			visible.add(f.id);
			if (!isEmptyAnswer(answers[f.id])) cleaned[f.id] = answers[f.id];
			continue;
		}
		if (!pageVisible || !evaluateCondition(f.condition, cleaned)) continue;
		visible.add(f.id);
		const a = answers[f.id];
		if (!isEmptyAnswer(a)) cleaned[f.id] = a;
	}
	return visible;
}

export interface FormPage {
	/** Page marker id, or '' for the implicit first page. */
	key: string;
	marker?: Field;
	questions: Field[];
}

/** Splits the flat field list into pages at each page marker. */
export function buildPages(fields: Field[]): FormPage[] {
	const pages: FormPage[] = [];
	let current: FormPage = { key: '', questions: [] };
	for (const f of fields) {
		if (f.type === 'page') {
			if (current.marker || current.questions.length) pages.push(current);
			current = { key: f.id, marker: f, questions: [] };
		} else if (f.type !== 'hidden') {
			current.questions.push(f);
		}
	}
	if (current.marker || current.questions.length) pages.push(current);
	return pages;
}

/** Pages the respondent goes through: visible marker and at least one visible question. */
export function visiblePages(pages: FormPage[], visible: Set<string>): FormPage[] {
	return pages.filter(
		(p) => (!p.marker || visible.has(p.marker.id)) && p.questions.some((q) => visible.has(q.id))
	);
}
