import { buildSteps } from './steps.ts';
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

export interface FunnelStage {
	/** 'view' | 'start' | 'submit' or the step key prefixed with 'step:'. */
	id: string;
	label: string;
	kind: 'view' | 'start' | 'step' | 'submit';
	count: number;
	/** Share of views, 0-100 (0 when there are no views). */
	pctOfViews: number;
	/** Share lost since the previous stage, 0-100; null for the first stage. */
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

/** Ordered steps of a form with display labels, as the respondent walks them. */
export function formSteps(
	fields: Field[],
	onePerScreen: boolean
): { key: string; label: string }[] {
	// Loading screens pass by themselves: nobody decides to leave there.
	return buildSteps(fields, onePerScreen)
		.filter((s) => !s.loading)
		.map((s, i) => ({ key: s.key, label: stepLabel(s, i) }));
}

/**
 * Funnel rows: views, starts, each current step in form order, then submits.
 * Step keys the form no longer has are dropped; steps nobody reached count 0.
 */
export function buildFunnel(
	data: Analytics,
	steps: { key: string; label: string }[]
): FunnelStage[] {
	const reached = new Map(data.steps.map((s) => [s.key, s.reached]));
	const raw: Omit<FunnelStage, 'pctOfViews' | 'dropOff' | 'worst'>[] = [
		{ id: 'view', label: 'Visualizaram', kind: 'view', count: data.views },
		{ id: 'start', label: 'Iniciaram', kind: 'start', count: data.starts },
		...steps.map((s) => ({
			id: `step:${s.key}`,
			label: s.label,
			kind: 'step' as const,
			count: reached.get(s.key) ?? 0
		})),
		{ id: 'submit', label: 'Enviaram', kind: 'submit', count: data.submits }
	];
	const stages: FunnelStage[] = raw.map((s, i) => ({
		...s,
		pctOfViews: percent(s.count, data.views),
		dropOff: i === 0 ? null : dropOff(raw[i - 1].count, s.count),
		worst: false
	}));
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
 * Width (0-100) of each funnel segment: proportional to its share of views, never
 * below `min`, and never wider than the segment above so the shape only narrows.
 */
export function segmentWidths(stages: FunnelStage[], min = MIN_SEGMENT_WIDTH): number[] {
	let prev = 100;
	return stages.map((s) => {
		const w = Math.min(prev, Math.max(min, Math.min(100, s.pctOfViews)));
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
	const i = stages.findIndex((s) => s.worst);
	if (i > 0) {
		return `Maior perda: entre “${stages[i - 1].label}” e “${stages[i].label}” — ${pctText(stages[i].dropOff ?? 0)}% desistem aqui.`;
	}
	const views = stages[0]?.count ?? 0;
	if (views > 0 && stages.every((s) => !s.dropOff)) return 'Ninguém desistiu no caminho 🎉';
	return null;
}

/** Text alternative of the whole funnel, for screen readers. */
export function funnelSummary(stages: FunnelStage[]): string {
	const parts = stages.map(
		(s) =>
			`${s.label}: ${s.count.toLocaleString('pt-BR')} (${pctText(s.pctOfViews)}% dos visitantes)`
	);
	return `Funil de conversão. ${parts.join('; ')}.`;
}

export function hasData(data: Analytics): boolean {
	return data.views + data.starts + data.submits > 0 || data.steps.some((s) => s.reached > 0);
}
