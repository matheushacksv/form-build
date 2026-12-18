// Flow map of a form: which screens exist, where paths split and join, and
// what a respondent with given answers goes through. Pure logic, no UI.

import { buildPages, evaluateCondition, visibleFieldIds, visiblePages } from './conditions.ts';
import type { Answers, FormPage } from './conditions.ts';
import { computeScore, SCORE_FIELD, type Scoring } from './score.ts';
import { pickEnding, type Ending, type EndingVariant } from './ending.ts';
import {
	fieldTitle,
	isQuestion,
	OPERATORS_BY_TYPE,
	conditionSummary,
	isChoice,
	type Condition,
	type Field,
	type Operator,
	type Rule
} from './forms.ts';

export interface FlowPage {
	/** Node id, e.g. "page:etapa_2" (the implicit first page is "page:"). */
	nodeId: string;
	/** Position among the form pages (buildPages order). */
	index: number;
	/** The page's real condition (including an automatic "not on an ended path" exclusion). */
	condition?: Condition;
	/** Key of the condition shown on the map (without the exclusion); pages with the same key share a lane. */
	laneKey: string;
	/** Tooltip hint for pages that only exclude paths that already ended. */
	note: string;
	/** Page marker id, or '' for the implicit first page. */
	key: string;
	number: number;
	title: string;
	questionCount: number;
	/** Questions plus content blocks. */
	itemCount: number;
	labels: string[];
	conditional: boolean;
	someQuestionConditional: boolean;
	/** "Se Plano é igual a Premium" or ''. */
	edgeLabel: string;
	/** Just the answers ("Grátis ou Premium") when the condition is a simple option check, else ''. */
	answerLabel: string;
}

export type FlowRow =
	| { kind: 'single'; page: FlowPage }
	| {
			kind: 'branch';
			pages: FlowPage[];
			/** Pages grouped by identical condition: each lane is one column on the map. */
			lanes: FlowPage[][];
			/** False when the paths provably cover every case. */
			canSkip: boolean;
			/** Per lane: index of the conditional ending that ends the lane here, or -1. */
			laneEndings: number[];
			/** The question all lanes are decided by, when they share one (labels then show only answers). */
			question?: string;
	  };

export interface FlowEnding {
	nodeId: string;
	/** Index in the conditional endings, or -1 for the default one. */
	index: number;
	title: string;
	redirectHost: string;
	edgeLabel: string;
	answerLabel: string;
	/** Drawn under the branch it ends instead of in the bottom row. */
	inline: boolean;
}

export interface FlowModel {
	rows: FlowRow[];
	/** Question shared by all conditional endings, when they share one. */
	endingQuestion?: string;
	/** Number of pages in the form (the "end of the flow" insertion index). */
	pageCount: number;
	endings: FlowEnding[];
}

export interface FlowWarning {
	id: string;
	/** Node to open when the warning is clicked. */
	nodeId: string;
	text: string;
}

export const pageNodeId = (key: string) => `page:${key}`;
export const endingNodeId = (index: number) => (index < 0 ? 'ending:default' : `ending:${index}`);
export const WELCOME_NODE = 'welcome';

const hasRules = (c: Condition | undefined): c is Condition => !!c && c.rules.length > 0;

export const conditionKey = (c: Condition | undefined) =>
	JSON.stringify([c?.logic, (c?.rules ?? []).map((r) => [r.field, r.operator, r.value])]);

const OPPOSITE: Partial<Record<Rule['operator'], Rule['operator']>> = {
	equals: 'not_equals',
	not_equals: 'equals',
	contains: 'not_contains',
	not_contains: 'contains'
};

/** The two rules cannot both be true for the same answers. */
function rulesConflict(r: Rule, s: Rule): boolean {
	if (r.field !== s.field || r.value === undefined || s.value === undefined) return false;
	if (r.operator === 'equals' && s.operator === 'equals') return r.value !== s.value;
	return OPPOSITE[r.operator] === s.operator && r.value === s.value;
}

/** "any" is a list of alternatives; "all" is one set of rules that must hold together. */
const clauses = (c: Condition): Rule[][] =>
	c.logic === 'any' ? c.rules.map((r) => [r]) : [c.rules];

/** True when the conditions provably never hold together (e.g. "Plano é Grátis" and "Plano é Premium"). */
export function conditionsExclusive(a: Condition | undefined, b: Condition | undefined): boolean {
	if (!hasRules(a) || !hasRules(b)) return false;
	return clauses(a).every((ka) =>
		clauses(b).every((kb) => ka.some((r) => kb.some((s) => rulesConflict(r, s))))
	);
}

export interface RowPlan {
	/** Page indexes of the row, in order. */
	indices: number[];
	branch: boolean;
}

/**
 * Splits the pages into map rows. Conditional pages that follow each other share a
 * branch while each one has the same condition as, or excludes, the others in it;
 * a conditional page that can also be seen together with them starts its own row.
 */
export function rowPlan(conds: (Condition | undefined)[]): RowPlan[] {
	const rows: RowPlan[] = [];
	let group: number[] | null = null;
	for (let i = 0; i < conds.length; i++) {
		const c = conds[i];
		if (!hasRules(c)) {
			group = null;
			rows.push({ indices: [i], branch: false });
			continue;
		}
		if (
			group &&
			!group.every(
				(j) => conditionKey(conds[j]) === conditionKey(c) || conditionsExclusive(conds[j], c)
			)
		)
			group = null;
		if (!group) {
			group = [];
			rows.push({ indices: group, branch: true });
		}
		group.push(i);
	}
	return rows;
}

function pageTitle(p: FormPage, number: number): string {
	return p.marker?.label.trim() || `Etapa ${number}`;
}

function toFlowPage(
	p: FormPage,
	number: number,
	fields: Field[],
	real: Condition | undefined,
	stripped: boolean
): FlowPage {
	const shown = p.marker?.condition;
	const conditional = hasRules(shown);
	return {
		nodeId: pageNodeId(p.key),
		index: number - 1,
		condition: hasRules(real) ? real : undefined,
		laneKey: conditionKey(shown),
		note: stripped ? 'Só para quem não encerrou antes.' : '',
		key: p.key,
		number,
		title: pageTitle(p, number),
		questionCount: p.questions.filter(isQuestion).length,
		itemCount: p.questions.length,
		labels: p.questions.slice(0, 3).map((q) => fieldTitle(q) || 'Pergunta sem título'),
		conditional,
		someQuestionConditional: p.questions.some((q) => hasRules(q.condition)),
		edgeLabel: conditional ? `Se ${conditionSummary(shown, fields)}` : '',
		answerLabel: choiceCheck(shown, fields)?.answers.join(' ou ') ?? ''
	};
}

/** A condition that only checks which option of one choice question was picked. */
interface ChoiceCheck {
	field: Field;
	/** Option labels ("Sim"/"Não" for yes/no questions). */
	answers: string[];
	/** Raw option values (stringified booleans for yes/no), only for "equals" checks. */
	values: string[];
	/** Every rule is an "equals" on a single choice or yes/no question. */
	exact: boolean;
}

/**
 * Simple option check: one rule, or several joined by "any", all on the same choice
 * question. Anything else (several rules joined by "all", other operators or other
 * questions) is not simple.
 */
function choiceCheck(c: Condition | undefined, fields: Field[]): ChoiceCheck | null {
	if (!hasRules(c) || (c.rules.length > 1 && c.logic !== 'any')) return null;
	let field: Field | undefined;
	const answers: string[] = [];
	const values: string[] = [];
	let exact = true;
	for (const r of c.rules) {
		const f = fields.find((x) => x.id === r.field);
		if (!f || (field && field.id !== f.id)) return null;
		field = f;
		const optionLabel = (v: string) => f.options?.find((o) => o.value === v)?.label || v;
		if (f.type === 'single_choice' && r.operator === 'equals' && typeof r.value === 'string') {
			answers.push(optionLabel(r.value));
			values.push(r.value);
		} else if (f.type === 'checkbox' && r.operator === 'equals' && typeof r.value === 'boolean') {
			answers.push(r.value ? 'Sim' : 'Não');
			values.push(String(r.value));
		} else if (
			f.type === 'multiple_choice' &&
			r.operator === 'contains' &&
			typeof r.value === 'string'
		) {
			answers.push(optionLabel(r.value));
			exact = false;
		} else return null;
	}
	return field ? { field, answers, values, exact } : null;
}

/** Label of the question every condition is about, or undefined when they differ. */
function sharedQuestion(conds: (Condition | undefined)[], fields: Field[]): string | undefined {
	const checks = conds.map((c) => choiceCheck(c, fields));
	const first = checks[0];
	if (!first || checks.some((c) => !c || c.field.id !== first.field.id)) return undefined;
	return first.field.label.trim() || first.field.id;
}

/**
 * True when the pages' conditions are simple option checks on one question that
 * together list every option (several options in one page, joined by "any", count).
 */
export function pathsCoverAllCases(pages: FormPage[], fields: Field[]): boolean {
	let target: Field | undefined;
	const seen = new Set<string>();
	for (const p of pages) {
		const check = choiceCheck(p.marker?.condition, fields);
		if (!check?.exact) return false;
		if (target && target.id !== check.field.id) return false;
		target = check.field;
		for (const v of check.values) seen.add(v);
	}
	if (target?.type === 'checkbox') return seen.has('true') && seen.has('false');
	if (!target?.options?.length) return false;
	return target.options.every((o) => seen.has(o.value));
}

function redirectHost(e: Ending): string {
	if (e.type !== 'redirect' || !e.redirect_url) return '';
	try {
		return new URL(e.redirect_url).hostname.replace(/^www\./, '');
	} catch {
		return '';
	}
}

function endingTitle(e: Ending): string {
	if (e.type === 'redirect') return 'Redirecionamento';
	return e.title?.trim() || 'Tela final padrão';
}

/** Pages with the same condition share a lane (they stack in one column). */
function groupLanes(pages: FlowPage[]): FlowPage[][] {
	const lanes = new Map<string, FlowPage[]>();
	for (const p of pages) {
		const k = p.laneKey;
		lanes.set(k, [...(lanes.get(k) ?? []), p]);
	}
	return [...lanes.values()];
}

const NEGATION: Partial<Record<Operator, Operator>> = {
	equals: 'not_equals',
	not_equals: 'equals',
	contains: 'not_contains',
	not_contains: 'contains',
	is_empty: 'is_not_empty',
	is_not_empty: 'is_empty'
};

/** The opposite rule, or null when the operators cannot express it. */
export function negateRule(r: Rule, fields: Field[]): Rule | null {
	const op = NEGATION[r.operator];
	const target = fields.find((f) => f.id === r.field);
	if (!op || !target || !OPERATORS_BY_TYPE[target.type].includes(op)) return null;
	return r.value === undefined ? { field: r.field, operator: op } : { ...r, operator: op };
}

export const sameRule = (a: Rule, b: Rule) =>
	a.field === b.field && a.operator === b.operator && a.value === b.value;

/** NOT branch as a condition: NOT (a AND b) = NOT a OR NOT b; NOT (a OR b) = NOT a AND NOT b. */
export function exclusionCondition(branch: Condition, fields: Field[]): Condition | null {
	const rules: Rule[] = [];
	for (const r of branch.rules) {
		const n = negateRule(r, fields);
		if (!n) return null;
		rules.push(n);
	}
	return { logic: rules.length > 1 && branch.logic === 'all' ? 'any' : 'all', rules };
}

/**
 * The condition without the "not on this branch" part that "Encerrar aqui" adds:
 * undefined when nothing else is left, null when the condition has no such part.
 */
export function stripExclusion(
	c: Condition,
	branch: Condition,
	fields: Field[]
): Condition | undefined | null {
	const ex = exclusionCondition(branch, fields);
	if (!ex) return null;
	if (ex.logic === 'any') return conditionKey(c) === conditionKey(ex) ? undefined : null;
	if (c.logic === 'any' && c.rules.length > 1) return null;
	if (!ex.rules.every((n) => c.rules.some((r) => sameRule(r, n)))) return null;
	const rest = c.rules.filter((r) => !ex.rules.some((n) => sameRule(r, n)));
	return rest.length ? { logic: 'all', rules: rest } : undefined;
}

interface EndedBranch {
	key: string;
	condition: Condition;
	/** Index of the branch's last page. */
	last: number;
	variant: number;
}

/**
 * Branches that end by themselves: a conditional ending with the same condition as a
 * branch, while every later page either excludes that branch or never meets it.
 */
function endedBranches(
	pages: FormPage[],
	variants: EndingVariant[],
	fields: Field[]
): EndedBranch[] {
	const out: EndedBranch[] = [];
	variants.forEach((v, variant) => {
		const condition = v.condition;
		if (!hasRules(condition)) return;
		const key = conditionKey(condition);
		if (out.some((e) => e.key === key)) return;
		const last = pages.findLastIndex((p) => conditionKey(p.marker?.condition) === key);
		if (last < 0) return;
		const free = pages.slice(last + 1).every((p) => {
			const c = p.marker?.condition;
			return (
				hasRules(c) &&
				(stripExclusion(c, condition, fields) !== null || conditionsExclusive(c, condition))
			);
		});
		if (free) out.push({ key, condition, last, variant });
	});
	return out;
}

/** Pages as the map shows them: without the "not on an ended branch" exclusion in their conditions. */
export function shownPages(pages: FormPage[], variants: EndingVariant[], fields: Field[]) {
	const ended = endedBranches(pages, variants, fields);
	const stripped: boolean[] = [];
	const shown: FormPage[] = pages.map((p, i) => {
		let c = p.marker?.condition;
		let did = false;
		for (const e of ended) {
			if (!hasRules(c) || e.last >= i) continue;
			const next = stripExclusion(c, e.condition, fields);
			if (next !== null) {
				c = next;
				did = true;
			}
		}
		stripped[i] = did;
		return did && p.marker ? { ...p, marker: { ...p.marker, condition: c } } : p;
	});
	return { shown, stripped, ended };
}

/** Rows (top to bottom) and endings. Consecutive conditional pages become one branch. */
export function buildFlow(fields: Field[], ending: Ending, variants: EndingVariant[]): FlowModel {
	const pages = buildPages(fields);
	const { shown, stripped, ended } = shownPages(pages, variants, fields);
	const rows: FlowRow[] = [];
	const inline = new Set<number>();
	const toPage = (i: number) =>
		toFlowPage(shown[i], i + 1, fields, pages[i].marker?.condition, stripped[i]);
	for (const plan of rowPlan(shown.map((p) => p.marker?.condition))) {
		if (!plan.branch) {
			rows.push({ kind: 'single', page: toPage(plan.indices[0]) });
			continue;
		}
		const group = plan.indices.map((i) => shown[i]);
		const flowPages = plan.indices.map(toPage);
		const lanes = groupLanes(flowPages);
		const laneEndings = lanes.map((lane) => {
			const e = ended.find(
				(x) => x.key === lane[0].laneKey && lane[lane.length - 1].index === x.last
			);
			if (!e) return -1;
			inline.add(e.variant);
			return e.variant;
		});
		rows.push({
			kind: 'branch',
			pages: flowPages,
			lanes,
			laneEndings,
			canSkip: !pathsCoverAllCases(group, fields),
			question: sharedQuestion(
				group.map((p) => p.marker?.condition),
				fields
			)
		});
	}

	const endings: FlowEnding[] = variants.map((v, i) => ({
		nodeId: endingNodeId(i),
		index: i,
		title: endingTitle(v.ending),
		redirectHost: redirectHost(v.ending),
		edgeLabel: v.condition ? `Se ${conditionSummary(v.condition, fields)}` : 'Sem condição',
		answerLabel: choiceCheck(v.condition, fields)?.answers.join(' ou ') ?? '',
		inline: inline.has(i)
	}));
	endings.push({
		nodeId: endingNodeId(-1),
		index: -1,
		title: endingTitle(ending),
		redirectHost: redirectHost(ending),
		edgeLabel: variants.length ? 'Para todos os outros' : 'Para todos',
		answerLabel: '',
		inline: false
	});
	return {
		rows,
		pageCount: pages.length,
		endingQuestion: variants.some((_, i) => !inline.has(i))
			? sharedQuestion(
					variants.filter((_, i) => !inline.has(i)).map((v) => v.condition),
					fields
				)
			: undefined,
		endings
	};
}

// ---------- simulation ----------

export interface Simulation {
	/** Node ids of the pages this respondent sees. */
	pages: Set<string>;
	/** Index of the conditional ending reached, or -1 for the default one. */
	endingIndex: number;
}

/** Uses the same evaluation as the runner: page/question visibility, then pickEnding. */
export function simulate(
	fields: Field[],
	ending: Ending,
	variants: EndingVariant[],
	answers: Answers,
	scoring?: Scoring
): Simulation {
	const visible = visibleFieldIds(fields, answers);
	const seen = visiblePages(buildPages(fields), visible);
	const picked = pickEnding(
		ending,
		variants,
		fields,
		answers,
		computeScore(scoring, fields, answers)
	);
	return {
		pages: new Set(seen.map((p) => pageNodeId(p.key))),
		endingIndex: variants.findIndex((v) => v.ending === picked)
	};
}

/**
 * Questions used in any page, question or ending condition, in form order. When an
 * ending looks at the score, the questions that give points decide it too.
 */
export function conditionFields(
	fields: Field[],
	variants: EndingVariant[],
	scoring?: Scoring
): Field[] {
	const used = new Set<string>();
	const add = (c: Condition | undefined) => c?.rules.forEach((r) => used.add(r.field));
	for (const f of fields) add(f.condition);
	for (const v of variants) add(v.condition);
	const points = (f: Field) =>
		!!scoring && used.has(SCORE_FIELD) && !!f.options?.some((o) => o.points);
	return fields.filter((f) => isQuestion(f) && (used.has(f.id) || points(f)));
}

// ---------- warnings ----------

/**
 * A rule that can never hold: the question does not exist, comes later (so is always
 * empty when this condition runs) and the operator needs an answer, or the option
 * it compares with was deleted.
 */
function ruleImpossible(
	r: Condition['rules'][number],
	fields: Field[],
	ownerIndex: number
): boolean {
	// The lead temperature is only known after sending: never call it impossible.
	if (r.field === SCORE_FIELD) return false;
	const idx = fields.findIndex((f) => f.id === r.field);
	const target = idx >= 0 ? fields[idx] : undefined;
	if (!target || !isQuestion(target) || idx >= ownerIndex) {
		return !evaluateCondition({ logic: 'all', rules: [r] }, {});
	}
	if (
		isChoice(target.type) &&
		(r.operator === 'equals' || r.operator === 'contains') &&
		typeof r.value === 'string'
	) {
		return !(target.options ?? []).some((o) => o.value === r.value);
	}
	return false;
}

/** The condition can never be true (every way to satisfy it needs an impossible rule). */
export function conditionNeverTrue(c: Condition, fields: Field[], ownerIndex: number): boolean {
	const imp = c.rules.map((r) => ruleImpossible(r, fields, ownerIndex));
	return c.logic === 'any' ? imp.every(Boolean) : imp.some(Boolean);
}

function usesLaterQuestion(c: Condition, fields: Field[], ownerIndex: number): boolean {
	return c.rules.some((r) => {
		const idx = fields.findIndex((f) => f.id === r.field);
		return idx >= 0 && idx >= ownerIndex && isQuestion(fields[idx]);
	});
}

export function flowWarnings(
	fields: Field[],
	ending: Ending,
	variants: EndingVariant[]
): FlowWarning[] {
	const out: FlowWarning[] = [];
	const pages = buildPages(fields);
	const nameOf = (p: FormPage, n: number) => `"${pageTitle(p, n)}"`;

	pages.forEach((p, i) => {
		const name = nameOf(p, i + 1);
		const node = pageNodeId(p.key);
		const markerIdx = p.marker ? fields.indexOf(p.marker) : -1;
		if (p.marker && p.questions.length === 0) {
			out.push({
				id: `empty:${node}`,
				nodeId: node,
				text: `A etapa ${name} está vazia: adicione perguntas ou remova a etapa.`
			});
		}
		const mc = p.marker?.condition;
		if (p.marker && hasRules(mc)) {
			if (conditionNeverTrue(mc, fields, markerIdx)) {
				out.push({
					id: `never:${node}`,
					nodeId: node,
					text: `Ninguém consegue ver a etapa ${name}: a condição nunca é verdadeira (usa uma pergunta que vem depois, foi removida ou uma opção que não existe mais).`
				});
			} else if (usesLaterQuestion(mc, fields, markerIdx)) {
				out.push({
					id: `later:${node}`,
					nodeId: node,
					text: `A condição da etapa ${name} usa uma pergunta que vem depois dela.`
				});
			}
		}
		for (const q of p.questions) {
			if (!hasRules(q.condition)) continue;
			const qi = fields.indexOf(q);
			if (usesLaterQuestion(q.condition, fields, qi)) {
				out.push({
					id: `later:${q.id}`,
					nodeId: node,
					text: `A condição da pergunta "${fieldTitle(q) || q.id}" (em ${name}) usa uma pergunta que vem depois dela.`
				});
			}
		}
	});

	// pickEnding only considers variants with a condition; empty rules always match.
	let catchAll = -1;
	variants.forEach((v, i) => {
		const node = endingNodeId(i);
		const name = `"${endingTitle(v.ending)}"`;
		if (catchAll >= 0) {
			out.push({
				id: `after:${i}`,
				nodeId: node,
				text: `O final ${name} nunca será usado: um final anterior já vale para todos.`
			});
			return;
		}
		if (!v.condition) {
			out.push({
				id: `nocond:${i}`,
				nodeId: node,
				text: `O final ${name} nunca será usado: ele não tem condição.`
			});
			return;
		}
		if (v.condition.rules.length === 0) {
			catchAll = i;
			return;
		}
		if (conditionNeverTrue(v.condition, fields, fields.length)) {
			out.push({
				id: `never:${node}`,
				nodeId: node,
				text: `O final ${name} nunca será usado: a condição nunca é verdadeira (pergunta ou opção removida).`
			});
		}
	});
	if (catchAll >= 0) {
		out.push({
			id: 'default-unused',
			nodeId: endingNodeId(-1),
			text: `O final "${endingTitle(ending)}" nunca será usado: um final condicional já vale para todos.`
		});
	}
	return out;
}

/** Short name of a path for titles: the answers ("Mais de 50 mil") or the full sentence. */
export function branchLabel(c: Condition, fields: Field[]): string {
	return choiceCheck(c, fields)?.answers.join(' ou ') || conditionSummary(c, fields);
}
