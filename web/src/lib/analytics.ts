import { fieldTitle, isQuestion, type Field } from './forms.ts';

export type EventKind = 'view' | 'start' | 'step';

/** Raw funnel payload of GET /forms/:id/analytics; steps are in no particular order. */
export interface Analytics {
	views: number;
	starts: number;
	submits: number;
	steps: { key: string; reached: number }[];
}

const SESSION_PREFIX = 'fb-session:';

function randomId(): string {
	if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function')
		return crypto.randomUUID();
	// Insecure contexts have no randomUUID: build a v4 uuid from getRandomValues/Math.random.
	const bytes = new Uint8Array(16);
	if (typeof crypto !== 'undefined' && crypto.getRandomValues) crypto.getRandomValues(bytes);
	else for (let i = 0; i < 16; i++) bytes[i] = Math.floor(Math.random() * 256);
	bytes[6] = (bytes[6] & 0x0f) | 0x40;
	bytes[8] = (bytes[8] & 0x3f) | 0x80;
	const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
	return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

/**
 * Anonymous session id of this tab for a form; lives in sessionStorage. During an A/B
 * test it is separate per test, so a session from before the test does not hide the visit.
 */
export function sessionId(formId: string, experimentId?: string): string {
	const key = SESSION_PREFIX + formId + (experimentId ? `:${experimentId}` : '');
	try {
		const saved = sessionStorage.getItem(key);
		if (saved) return saved;
		const id = randomId();
		sessionStorage.setItem(key, id);
		return id;
	} catch {
		return randomId();
	}
}

/**
 * Fire-and-forget funnel event. Never throws and never waits: uses sendBeacon and
 * falls back to a keepalive fetch.
 */
export function track(
	formId: string,
	kind: EventKind,
	stepKey = '',
	experiment?: { id: string; variant: 'a' | 'b' }
): void {
	try {
		const url = `/api/public/forms/${encodeURIComponent(formId)}/events`;
		const body = JSON.stringify({
			session_id: sessionId(formId, experiment?.id),
			kind,
			step_key: stepKey,
			...(experiment ? { experiment: experiment.id, variant: experiment.variant } : {})
		});
		if (typeof navigator !== 'undefined' && typeof navigator.sendBeacon === 'function') {
			// A Blob with an explicit type makes the beacon a JSON request.
			if (navigator.sendBeacon(url, new Blob([body], { type: 'application/json' }))) return;
		}
		void fetch(url, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body,
			keepalive: true
		}).catch(() => {});
	} catch {
		// Analytics must never break the form.
	}
}

/** One of the alternative ways through a branch of the form. */
export interface FunnelPath {
	/** Who goes this way, e.g. the picked option. */
	label: string;
	steps: { key: string; label: string }[];
	/** The path has its own final screen instead of joining the others again. */
	ends: boolean;
}

/** A step everybody goes through or, with `paths`, a point where people split up. */
export interface FunnelStep {
	key: string;
	label: string;
	paths?: FunnelPath[];
	/** Everybody who goes on takes one of the paths; otherwise some just skip them. */
	everyone?: boolean;
}

export interface StagePath {
	label: string;
	count: number;
	steps: { label: string; count: number }[];
	/** The people who took none of the paths. */
	others?: boolean;
}

export interface FunnelStage {
	/** 'view' | 'start' | 'submit' or the step key prefixed with 'step:'. */
	id: string;
	label: string;
	kind: 'view' | 'start' | 'step' | 'branch' | 'submit';
	count: number;
	/** The alternative paths of a branch, side by side. */
	paths?: StagePath[];
	/** People still on the way here; more than `count` when some skip the stage. */
	onTheWay: number;
	/** The stage the loss is measured from: the last one everybody here went through. */
	from: { label: string; count: number } | null;
	/** Share of views, 0-100 (0 when there are no views). */
	pctOfViews: number;
	/** Share lost since `from`, 0-100; null when there is nothing to compare. */
	dropOff: number | null;
	/** Largest drop-off between steps (and into submit). */
	worst: boolean;
}

/** Percentage of part over total, rounded to one decimal; 0 when total is 0. */
export function percent(part: number, total: number): number {
	if (total <= 0) return 0;
	return Math.round((part / total) * 1000) / 10;
}

/** Share lost going from `prev` to `count`, clamped to 0-100. */
export function dropOff(prev: number, count: number): number {
	if (prev <= 0) return 0;
	return Math.min(100, Math.max(0, percent(prev - count, prev)));
}

/** Label of a navigation step: page title (or first question) / the question. */
export function stepLabel(step: { marker?: Field; questions: Field[] }, index: number): string {
	const named = step.questions.find(isQuestion) ?? step.questions[0];
	const text = step.marker?.label?.trim() || (named && fieldTitle(named));
	return text || `Etapa ${index + 1}`;
}

/**
 * Funnel rows: views, starts, each current step in form order, then submits. Alternative
 * paths share one row: taking one of them is not giving up on the others. Step keys the
 * form no longer has are dropped; steps nobody reached count 0.
 */
export function buildFunnel(data: Analytics, steps: FunnelStep[]): FunnelStage[] {
	const reached = new Map(data.steps.map((s) => [s.key, s.reached]));
	const stages: FunnelStage[] = [];
	let from: FunnelStage['from'] = null;
	/** People who already reached the final screen of a path of their own. */
	let finished = 0;

	const add = (
		stage: Pick<FunnelStage, 'id' | 'label' | 'kind' | 'count' | 'paths'>,
		compare = true,
		onTheWay = stage.count
	) => {
		const base = compare ? from : null;
		stages.push({
			...stage,
			onTheWay,
			from: base,
			pctOfViews: percent(stage.count, data.views),
			dropOff: base && dropOff(base.count, stage.count),
			worst: false
		});
	};
	const trunk = (id: string, label: string, kind: FunnelStage['kind'], count: number) => {
		add({ id, label, kind, count });
		from = { label, count };
	};

	trunk('view', 'Visualizaram', 'view', data.views);
	trunk('start', 'Iniciaram', 'start', data.starts);
	for (const s of steps) {
		const id = `step:${s.key}`;
		if (!s.paths) {
			trunk(id, s.label, 'step', reached.get(s.key) ?? 0);
			continue;
		}
		const before: number = from!.count;
		const taken = s.paths.map((p) => {
			const own = p.steps.map((x) => ({ label: x.label, count: reached.get(x.key) ?? 0 }));
			return { label: p.label, ends: p.ends, count: own[0].count, steps: own };
		});
		const sum = (list: typeof taken) => list.reduce((n, p) => n + p.count, 0);
		const count = sum(taken);
		const paths: StagePath[] = taken.map(({ label, count, steps }) => ({ label, count, steps }));
		const leaving = taken.filter((p) => p.ends);
		finished += leaving.reduce((n, p) => n + p.steps[p.steps.length - 1].count, 0);
		if (s.everyone) {
			add({ id, label: s.label, kind: 'branch', count, paths });
			from = { label: s.label, count: count - sum(leaving) };
		} else {
			// Who is missing here may have skipped it: the next step tells who left.
			const others = Math.max(0, before - count);
			if (others)
				paths.push({ label: 'Não passaram por aqui', count: others, steps: [], others: true });
			add({ id, label: s.label, kind: 'branch', count, paths }, false, Math.max(before, count));
			from = { label: from!.label, count: Math.max(0, before - sum(leaving)) };
		}
	}
	from = { label: from!.label, count: from!.count + finished };
	trunk('submit', 'Enviaram', 'submit', data.submits);

	// Worst point of the journey: biggest loss from a step (or into submit).
	let worst = -1;
	for (let i = 2; i < stages.length; i++) {
		const d = stages[i].dropOff ?? 0;
		if (d > 0 && d > (worst < 0 ? 0 : (stages[worst].dropOff ?? 0))) worst = i;
	}
	if (worst >= 0) stages[worst].worst = true;
	return stages;
}

/** Completion rate (submits ÷ views) and start→submit rate, in percent. */
export function conversionRates(data: Analytics): { completion: number; startToSubmit: number } {
	return {
		completion: percent(data.submits, data.views),
		startToSubmit: percent(data.submits, data.starts)
	};
}

/** Smallest funnel segment width (% of the chart) so tiny stages stay visible. */
export const MIN_SEGMENT_WIDTH = 12;

/**
 * Width (0-100) of each funnel segment: proportional to the people still on the way, never
 * below `min`, and never wider than the segment above so the shape only narrows.
 */
export function segmentWidths(stages: FunnelStage[], min = MIN_SEGMENT_WIDTH): number[] {
	const views = stages[0]?.count ?? 0;
	let prev = 100;
	return stages.map((s) => {
		const w = Math.min(prev, Math.max(min, Math.min(100, percent(s.onTheWay, views))));
		prev = w;
		return w;
	});
}

/** People lost going from `prev` to `count` (never negative). */
export function peopleLost(prev: number, count: number): number {
	return Math.max(0, prev - count);
}

function pctText(n: number): string {
	return String(n).replace('.', ',');
}

/** "−12 pessoas (−30%)"; null when nobody was lost. */
export function lossText(prev: number, count: number): string | null {
	const lost = peopleLost(prev, count);
	if (lost <= 0) return null;
	const noun = lost === 1 ? 'pessoa' : 'pessoas';
	return `−${lost.toLocaleString('pt-BR')} ${noun} (−${pctText(dropOff(prev, count))}%)`;
}

/**
 * Plain-language callout: the biggest loss between steps, or a "nobody left" note
 * when views > 0 and there was no loss anywhere. Null otherwise.
 */
export function biggestLossSentence(stages: FunnelStage[]): string | null {
	const s = stages.find((x) => x.worst);
	if (s?.from) {
		return `Maior perda: entre “${s.from.label}” e “${s.label}” — ${pctText(s.dropOff ?? 0)}% desistem aqui.`;
	}
	const views = stages[0]?.count ?? 0;
	if (views > 0 && stages.every((s) => !s.dropOff)) return 'Ninguém desistiu no caminho 🎉';
	return null;
}

/** Text alternative of the whole funnel, for screen readers. */
export function funnelSummary(stages: FunnelStage[]): string {
	const parts = stages.map(
		(s) =>
			`${s.label}: ${s.count.toLocaleString('pt-BR')} (${pctText(s.pctOfViews)}% dos visitantes)` +
			(s.paths?.map((p) => `, ${p.label}: ${p.count.toLocaleString('pt-BR')}`).join('') ?? '')
	);
	return `Funil de conversão. ${parts.join('; ')}.`;
}

export function hasData(data: Analytics): boolean {
	return data.views + data.starts + data.submits > 0 || data.steps.some((s) => s.reached > 0);
}
