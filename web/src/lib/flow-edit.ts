// Edit operations behind the editable flow map. Pure: they take the form's fields
// (and conditional endings) and return new ones, never touching their arguments.
// Existing field objects are kept (spread copies keep editor-only props such as
// `_key`), so the builder state can simply assign the result.

import { calcFields, type Calc } from './calc.ts';
import { buildPages } from './conditions.ts';
import type { EndingVariant } from './ending.ts';
import {
	branchLabel,
	conditionKey,
	conditionsExclusive,
	exclusionCondition,
	rowPlan,
	shownPages,
	sameRule
} from './flow.ts';
import { isQuestion, slugify, uniqueId, type Condition, type Field, type Rule } from './forms.ts';

/** A spot on the map: "before page N" (N = page count means the end of the flow). */
export interface FlowPoint {
	/** Index among the form pages (same order as buildFlow / buildPages). */
	before: number;
	/** Condition of the path the spot is on (a branch); undefined = shared by everyone. */
	condition?: Condition;
}

export type EditResult<T> = ({ ok: true } & T) | { ok: false; error: string };

export interface PageRange<T extends Field = Field> {
	/** Page marker id, or '' for the implicit first page. */
	key: string;
	marker?: T;
	/** First index in `fields` (the marker itself, or 0 for the implicit page). */
	start: number;
	/** One past the last index of the page's block. */
	end: number;
}

const hasRules = (c: Condition | undefined): c is Condition => !!c && c.rules.length > 0;
const cloneCondition = (c: Condition): Condition => ({
	logic: c.logic,
	rules: c.rules.map((r) => ({ ...r }))
});
/** Index ranges of each page in the flat list; same pages as buildPages(). */
export function pageRanges<T extends Field>(fields: T[]): PageRange<T>[] {
	const out: PageRange<T>[] = [];
	let cur: { key: string; marker?: T; start: number; questions: number } = {
		key: '',
		start: 0,
		questions: 0
	};
	const close = (end: number) => {
		if (cur.marker || cur.questions > 0)
			out.push({ key: cur.key, marker: cur.marker, start: cur.start, end });
	};
	fields.forEach((f, i) => {
		if (f.type === 'page') {
			close(i);
			cur = { key: f.id, marker: f, start: i, questions: 0 };
		} else if (f.type !== 'hidden') cur.questions++;
	});
	close(fields.length);
	return out;
}

const takenIds = (fields: Field[]) => new Set(fields.map((f) => f.id));

function newMarker(taken: Set<string>, condition?: Condition): Field {
	const id = uniqueId('etapa', taken);
	taken.add(id);
	return {
		id,
		type: 'page',
		label: '',
		required: false,
		...(hasRules(condition) ? { condition: cloneCondition(condition) } : {})
	};
}

function newQuestion(taken: Set<string>): Field {
	const id = uniqueId(slugify('Nova pergunta'), taken);
	taken.add(id);
	return { id, type: 'short_text', label: 'Nova pergunta', required: false };
}

/** Where a new page goes in `fields`; `implicit` when that spot starts the unmarked first page. */
function insertionIndex(fields: Field[], before: number): { index: number; implicit: boolean } {
	const ranges = pageRanges(fields);
	if (before >= ranges.length) return { index: fields.length, implicit: false };
	const r = ranges[Math.max(0, before)];
	return { index: r.start, implicit: !r.marker };
}

/** Puts `blocks` at the spot. The unmarked first page gets its own marker first, or the new pages would swallow its questions. */
function insertBlocks(fields: Field[], before: number, blocks: Field[], taken: Set<string>) {
	const { index, implicit } = insertionIndex(fields, before);
	const add = [...blocks];
	if (implicit) add.push(newMarker(taken));
	const out = fields.slice();
	out.splice(index, 0, ...add);
	return out;
}

// ---------- insert ----------

/** New page (with one empty question) at the spot; inside a branch it inherits the branch condition. */
export function insertPage(
	fields: Field[],
	at: FlowPoint
): { fields: Field[]; pageKey: string; questionId: string } {
	const taken = takenIds(fields);
	const marker = newMarker(taken, at.condition);
	const question = newQuestion(taken);
	return {
		fields: insertBlocks(fields, at.before, [marker, question], taken),
		pageKey: marker.id,
		questionId: question.id
	};
}

// ---------- split ----------

export const canSplitBy = (f: Field) =>
	f.type === 'single_choice' || f.type === 'multiple_choice' || f.type === 'checkbox';

/** Choice and yes/no questions that come before the spot and are not already used by its path. */
export function splitCandidates(fields: Field[], at: FlowPoint): Field[] {
	const { index } = insertionIndex(fields, at.before);
	const used = new Set((at.condition?.rules ?? []).map((r) => r.field));
	return fields.slice(0, index).filter((f) => canSplitBy(f) && !used.has(f.id));
}

/** Options to offer when splitting by a question; yes/no questions use "true"/"false". */
export function splitOptions(field: Field): { value: string; label: string }[] {
	if (field.type === 'checkbox')
		return [
			{ value: 'true', label: 'Sim (marcada)' },
			{ value: 'false', label: 'Não (desmarcada)' }
		];
	return (field.options ?? []).map((o) => ({ value: o.value, label: o.label || o.value }));
}

/** True when the path's condition can take one more "and" rule. */
const canAddRule = (c: Condition | undefined) =>
	!hasRules(c) || c.logic === 'all' || c.rules.length === 1;

const SPLIT_BLOCKED =
	'Este caminho usa uma condição do tipo "ou" e não dá para dividi-lo automaticamente. Ajuste a condição da etapa na Lista.';

/** One conditional page per chosen option, side by side at the spot. */
export function splitPath(
	fields: Field[],
	at: FlowPoint,
	questionId: string,
	optionValues: string[]
): EditResult<{ fields: Field[]; pageKeys: string[] }> {
	if (!canAddRule(at.condition)) return { ok: false, error: SPLIT_BLOCKED };
	const target = splitCandidates(fields, at).find((f) => f.id === questionId);
	if (!target)
		return { ok: false, error: 'Escolha uma pergunta de escolha que venha antes deste ponto.' };
	const chosen = new Set(optionValues);
	const options = splitOptions(target).filter((o) => chosen.has(o.value));
	if (options.length === 0) return { ok: false, error: 'Marque ao menos um caminho para criar.' };

	const taken = takenIds(fields);
	const base = at.condition?.rules ?? [];
	const blocks: Field[] = [];
	const pageKeys: string[] = [];
	for (const o of options) {
		const rule: Rule =
			target.type === 'multiple_choice'
				? { field: target.id, operator: 'contains', value: o.value }
				: {
						field: target.id,
						operator: 'equals',
						value: target.type === 'checkbox' ? o.value === 'true' : o.value
					};
		const marker = newMarker(taken, { logic: 'all', rules: [...base, rule] });
		blocks.push(marker, newQuestion(taken));
		pageKeys.push(marker.id);
	}
	return { ok: true, fields: insertBlocks(fields, at.before, blocks, taken), pageKeys };
}

// ---------- one path per option, from the question itself ----------

/** Questions that offer "one path per option" in their own editor. */
export const canCreatePaths = (f: Field) => f.type === 'single_choice' || f.type === 'checkbox';

/** Options that can get a path: only the ones with text (yes/no always has both). */
export function pathOptions(field: Field): { value: string; label: string }[] {
	if (!canCreatePaths(field)) return [];
	if (field.type === 'checkbox') return splitOptions(field);
	return splitOptions({
		...field,
		options: (field.options ?? []).filter((o) => o.label.trim() !== '')
	});
}

/** The spot right after the page that holds the question, on that page's own path. */
export function pointAfterQuestion(fields: Field[], questionId: string): FlowPoint | null {
	const at = fields.findIndex((f) => f.id === questionId && isQuestion(f));
	if (at < 0) return null;
	const ranges = pageRanges(fields);
	const i = ranges.findIndex((r) => at >= r.start && at < r.end);
	if (i < 0) return null;
	const condition = ranges[i].marker?.condition;
	return {
		before: i + 1,
		...(hasRules(condition) ? { condition: cloneCondition(condition) } : {})
	};
}

/** Option values of the question that already have a path right after its page. */
export function existingPathValues(fields: Field[], questionId: string): string[] {
	const point = pointAfterQuestion(fields, questionId);
	if (!point) return [];
	const ranges = pageRanges(fields);
	const values: string[] = [];
	for (let i = point.before; i < ranges.length; i++) {
		const rule = ranges[i].marker?.condition?.rules.find(
			(r) => r.field === questionId && (r.operator === 'equals' || r.operator === 'contains')
		);
		if (!rule) break;
		values.push(String(rule.value));
	}
	return values;
}

/**
 * One path per chosen option, right after the page of the question; optionally each
 * path also gets its own ending. Built from splitPath and endPathHere, and all or nothing.
 */
export function createPathsForQuestion(
	fields: Field[],
	endings: EndingVariant[],
	questionId: string,
	optionValues: string[],
	withEndings: boolean
): EditResult<{ fields: Field[]; endings: EndingVariant[]; pageKeys: string[] }> {
	const point = pointAfterQuestion(fields, questionId);
	if (!point) return { ok: false, error: 'Não encontramos esta pergunta.' };
	const split = splitPath(fields, point, questionId, optionValues);
	if (!split.ok) return split;
	let nextFields = split.fields;
	let nextEndings = endings;
	if (withEndings) {
		for (const key of split.pageKeys) {
			const i = pageRanges(nextFields).findIndex((r) => r.key === key);
			const condition = nextFields.find((f) => f.id === key)?.condition;
			const r = endPathHere(nextFields, nextEndings, { before: i + 1, condition });
			if (!r.ok) return r;
			nextFields = r.fields;
			nextEndings = r.endings;
		}
	}
	return { ok: true, fields: nextFields, endings: nextEndings, pageKeys: split.pageKeys };
}

// ---------- end the path here ----------

/** `existing AND NOT branch` as one condition, or null when the available operators cannot express it. */
function andNot(
	existing: Condition | undefined,
	branch: Condition,
	fields: Field[]
): Condition | null {
	const ex = exclusionCondition(branch, fields);
	if (!ex) return null;
	if (!hasRules(existing)) return ex;
	if (ex.logic === 'any') return null;
	if (existing.logic === 'any' && existing.rules.length > 1) return null;
	const rules = [...existing.rules];
	for (const n of ex.rules) if (!rules.some((r) => sameRule(r, n))) rules.push(n);
	return { logic: 'all', rules };
}

/**
 * Conditional ending for everyone on the path, plus a condition on every later page
 * that keeps those people from seeing it. Fails (changing nothing) when a later page's
 * condition cannot be combined, or the path already has its own ending.
 */
export function endPathHere(
	fields: Field[],
	endings: EndingVariant[],
	at: FlowPoint
): EditResult<{ fields: Field[]; endings: EndingVariant[]; changedPages: string[] }> {
	const branch = at.condition;
	if (!hasRules(branch)) return { ok: false, error: 'Este ponto não está em um caminho.' };
	if (endings.some((v) => conditionKey(v.condition) === conditionKey(branch)))
		return { ok: false, error: 'Este caminho já tem uma tela final própria.' };

	const out = fields.slice();
	const changedPages: string[] = [];
	const ranges = pageRanges(fields);
	for (let i = Math.max(0, at.before); i < ranges.length; i++) {
		const r = ranges[i];
		const name = r.marker?.label.trim() || `Etapa ${i + 1}`;
		if (!r.marker) return { ok: false, error: `Não foi possível ajustar a etapa "${name}".` };
		if (conditionsExclusive(r.marker.condition, branch)) continue;
		const next = andNot(r.marker.condition, branch, fields);
		if (!next)
			return {
				ok: false,
				error: `Não dá para fazer quem está neste caminho pular a etapa "${name}" automaticamente: a condição dela não combina com esta. Ajuste a condição dessa etapa na Lista e tente de novo.`
			};
		if (conditionKey(next) === conditionKey(r.marker.condition)) continue;
		out[r.start] = { ...r.marker, condition: next };
		changedPages.push(name);
	}
	return {
		ok: true,
		fields: out,
		endings: [
			{
				condition: cloneCondition(branch),
				ending: { title: `Final — ${branchLabel(branch, fields)}` }
			},
			...endings
		],
		changedPages
	};
}

// ---------- delete ----------

const idsOf = (fields: Field[], range: PageRange) =>
	new Set(
		fields
			.slice(range.start, range.end)
			.filter(isQuestion)
			.map((f) => f.id)
	);

const usesAny = (c: Condition | undefined, ids: Set<string>) =>
	!!c && c.rules.some((r) => ids.has(r.field));

const calcUsesAny = (f: Field, ids: Set<string>) =>
	calcFields(f.block?.calc).some((x) => ids.has(x));

/** The calculation without the removed questions: steps using them are dropped; undefined when it starts from one. */
export function stripCalc(c: Calc | undefined, ids: Set<string>): Calc | undefined {
	if (!c || !calcFields(c).some((x) => ids.has(x))) return c;
	if (ids.has(c.field)) return undefined;
	return { ...c, steps: (c.steps ?? []).filter((s) => !s.field || !ids.has(s.field)) };
}

/** How many other questions, contents and conditional endings use this page's questions (in conditions or calculations). */
export function pageUsage(
	fields: Field[],
	endings: EndingVariant[],
	key: string
): { fields: number; endings: number } {
	const range = pageRanges(fields).find((r) => r.key === key);
	if (!range) return { fields: 0, endings: 0 };
	const ids = idsOf(fields, range);
	return {
		fields: fields.filter(
			(f, i) =>
				(i < range.start || i >= range.end) && (usesAny(f.condition, ids) || calcUsesAny(f, ids))
		).length,
		endings: endings.filter((v) => usesAny(v.condition, ids)).length
	};
}

function stripRules(c: Condition | undefined, ids: Set<string>): Condition | undefined {
	if (!c || !usesAny(c, ids)) return c;
	const rules = c.rules.filter((r) => !ids.has(r.field));
	return rules.length ? { ...c, rules } : undefined;
}

/** Removes the page and its questions; rules that used those questions are dropped. */
export function deletePage(
	fields: Field[],
	endings: EndingVariant[],
	key: string
): { fields: Field[]; endings: EndingVariant[] } {
	const range = pageRanges(fields).find((r) => r.key === key);
	if (!range) return { fields, endings };
	const ids = idsOf(fields, range);
	const rest = [...fields.slice(0, range.start), ...fields.slice(range.end)].map((f) => {
		let out = f;
		if (usesAny(f.condition, ids)) out = { ...out, condition: stripRules(f.condition, ids) };
		if (f.block && calcUsesAny(f, ids))
			out = { ...out, block: { ...f.block, calc: stripCalc(f.block.calc, ids) } };
		return out;
	});
	return {
		fields: rest,
		endings: endings.map((v) =>
			usesAny(v.condition, ids) ? { ...v, condition: stripRules(v.condition, ids) } : v
		)
	};
}

// ---------- move ----------

/** Moves the page one step in its column (conditional pages) or across the next row (shared ones). Same array when it cannot move. */
export function movePage(
	fields: Field[],
	key: string,
	dir: -1 | 1,
	variants: EndingVariant[] = []
): Field[] {
	const ranges = pageRanges(fields);
	const i = ranges.findIndex((r) => r.key === key);
	if (i < 0 || ranges.length < 2) return fields;
	// Same rows as the map shows (an ended branch's exclusion does not make a page a branch).
	const conds = shownPages(buildPages(fields), variants, fields).shown.map(
		(p) => p.marker?.condition
	);
	const plan = rowPlan(conds);
	const rowAt = plan.findIndex((row) => row.indices.includes(i));
	const row = plan[rowAt];

	let to: number | null = null;
	if (row.branch) {
		// Inside a branch a page only moves within its own lane (same condition).
		const k = conditionKey(conds[i]);
		const lane = row.indices.filter((n) => conditionKey(conds[n]) === k);
		const n = lane[lane.indexOf(i) + dir];
		if (n !== undefined) to = dir === -1 ? ranges[n].start : ranges[n].end;
	} else {
		// A shared page crosses the whole neighbouring row (a branch counts as one).
		const next = plan[rowAt + dir];
		if (next) to = dir === -1 ? ranges[next.indices[0]].start : ranges[next.indices.at(-1)!].end;
	}
	if (to === null) return fields;

	// The unmarked first page gets a marker before it moves or gets something put before
	// it; otherwise its questions would join the page that lands in front of them.
	if (!ranges[0].marker && (i === 0 || to === 0)) {
		const marker = newMarker(takenIds(fields));
		const work = [marker, ...fields];
		const moved = movePage(work, i === 0 ? marker.id : key, dir, variants);
		return moved === work ? fields : moved;
	}

	const { start, end } = ranges[i];
	const block = fields.slice(start, end);
	const rest = [...fields.slice(0, start), ...fields.slice(end)];
	rest.splice(to > start ? to - block.length : to, 0, ...block);
	return rest;
}

export const canMovePage = (
	fields: Field[],
	key: string,
	dir: -1 | 1,
	variants: EndingVariant[] = []
) => movePage(fields, key, dir, variants) !== fields;
