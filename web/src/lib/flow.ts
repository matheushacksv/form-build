// Flow map of a form: which screens exist, where paths split and join, and
// what a respondent with given answers goes through. Pure logic, no UI.

import { buildPages, evaluateCondition, visibleFieldIds, visiblePages } from './conditions.ts';
import type { Answers, FormPage } from './conditions.ts';
import { pickEnding, type Ending, type EndingVariant } from './ending.ts';
import { conditionSummary, isChoice, type Condition, type Field } from './forms.ts';

export interface FlowPage {
	/** Node id, e.g. "page:etapa_2" (the implicit first page is "page:"). */
	nodeId: string;
	/** Page marker id, or '' for the implicit first page. */
	key: string;
	number: number;
	title: string;
	questionCount: number;
	labels: string[];
	conditional: boolean;
	someQuestionConditional: boolean;
	/** "Se Plano é igual a Premium" or ''. */
	edgeLabel: string;
}

export type FlowRow =
	| { kind: 'single'; page: FlowPage }
	| {
			kind: 'branch';
			pages: FlowPage[];
			/** False when the paths provably cover every case. */
			canSkip: boolean;
	  };

export interface FlowEnding {
	nodeId: string;
	/** Index in the conditional endings, or -1 for the default one. */
	index: number;
	title: string;
	redirectHost: string;
	edgeLabel: string;
}

export interface FlowModel {
	rows: FlowRow[];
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

function pageTitle(p: FormPage, number: number): string {
	return p.marker?.label.trim() || `Etapa ${number}`;
}

function toFlowPage(p: FormPage, number: number, fields: Field[]): FlowPage {
	const conditional = hasRules(p.marker?.condition);
	return {
		nodeId: pageNodeId(p.key),
		key: p.key,
		number,
		title: pageTitle(p, number),
		questionCount: p.questions.length,
		labels: p.questions.slice(0, 3).map((q) => q.label.trim() || 'Pergunta sem título'),
		conditional,
		someQuestionConditional: p.questions.some((q) => hasRules(q.condition)),
		edgeLabel: conditional ? `Se ${conditionSummary(p.marker?.condition, fields)}` : ''
	};
}

/** True when the pages' conditions are single "equals" rules that together list every option of one choice. */
export function pathsCoverAllCases(pages: FormPage[], fields: Field[]): boolean {
	let target: Field | undefined;
	const seen = new Set<string>();
	for (const p of pages) {
		const c = p.marker?.condition;
		if (!c || c.rules.length !== 1) return false;
		const r = c.rules[0];
		if (r.operator !== 'equals' || typeof r.value !== 'string') return false;
		const f = fields.find((x) => x.id === r.field);
		if (!f || f.type !== 'single_choice') return false;
		if (target && target.id !== f.id) return false;
		target = f;
		seen.add(r.value);
	}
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

/** Rows (top to bottom) and endings. Consecutive conditional pages become one branch. */
export function buildFlow(fields: Field[], ending: Ending, variants: EndingVariant[]): FlowModel {
	const pages = buildPages(fields);
	const rows: FlowRow[] = [];
	let group: FormPage[] = [];
	let groupStart = 0;
	const flush = () => {
		if (!group.length) return;
		const start = groupStart;
		rows.push({
			kind: 'branch',
			pages: group.map((p, i) => toFlowPage(p, start + i + 1, fields)),
			canSkip: !pathsCoverAllCases(group, fields)
		});
		group = [];
	};
	pages.forEach((p, i) => {
		if (hasRules(p.marker?.condition)) {
			if (!group.length) groupStart = i;
			group.push(p);
			return;
		}
		flush();
		rows.push({ kind: 'single', page: toFlowPage(p, i + 1, fields) });
	});
	flush();

	const endings: FlowEnding[] = variants.map((v, i) => ({
		nodeId: endingNodeId(i),
		index: i,
		title: endingTitle(v.ending),
		redirectHost: redirectHost(v.ending),
		edgeLabel: v.condition ? `Se ${conditionSummary(v.condition, fields)}` : 'Sem condição'
	}));
	endings.push({
		nodeId: endingNodeId(-1),
		index: -1,
		title: endingTitle(ending),
		redirectHost: redirectHost(ending),
		edgeLabel: variants.length ? 'Para todos os outros' : 'Para todos'
	});
	return { rows, endings };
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
	answers: Answers
): Simulation {
	const visible = visibleFieldIds(fields, answers);
	const seen = visiblePages(buildPages(fields), visible);
	const picked = pickEnding(ending, variants, fields, answers);
	return {
		pages: new Set(seen.map((p) => pageNodeId(p.key))),
		endingIndex: variants.findIndex((v) => v.ending === picked)
	};
}

/** Questions used in any page, question or ending condition, in form order. */
export function conditionFields(fields: Field[], variants: EndingVariant[]): Field[] {
	const used = new Set<string>();
	const add = (c: Condition | undefined) => c?.rules.forEach((r) => used.add(r.field));
	for (const f of fields) add(f.condition);
	for (const v of variants) add(v.condition);
	return fields.filter((f) => used.has(f.id) && f.type !== 'page');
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
	const idx = fields.findIndex((f) => f.id === r.field);
	const target = idx >= 0 ? fields[idx] : undefined;
	if (!target || target.type === 'page' || idx >= ownerIndex) {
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
		return idx >= ownerIndex && fields[idx]?.type !== 'page' && idx >= 0;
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
					text: `A condição da pergunta "${q.label.trim() || q.id}" (em ${name}) usa uma pergunta que vem depois dela.`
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
