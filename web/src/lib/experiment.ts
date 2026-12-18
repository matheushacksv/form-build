// A/B test of a form (models in app/internal/models/experiment.go).

import { percent } from './analytics.ts';

export type Variant = 'a' | 'b';

export interface VariantStats {
	views: number;
	starts: number;
	submits: number;
	/** Responses scored as hot leads. */
	hot: number;
	/** Responses that booked a meeting. */
	meetings: number;
}

export interface Experiment {
	id: string;
	status: 'draft' | 'running' | 'ended';
	/** Hidden form where version B is edited; null once the test started. */
	draft_form_id: string | null;
	a_version: number | null;
	b_version: number | null;
	/** Share of visitors who get version B, in percent (10 to 90). */
	split: number;
	winner: Variant | null;
	created_at: string;
	started_at: string | null;
	ended_at: string | null;
	results: Record<Variant, VariantStats>;
	/** Draft only: questions an enabled integration uses and version B no longer has. */
	missing_fields: string[];
}

/** GET /forms/:id/experiment. */
export interface Experiments {
	/** The test being prepared or running. */
	current: Experiment | null;
	/** Ended tests, newest first. */
	past: Experiment[];
}

/** Each version needs this many visitors before a result is worth reading. */
export const MIN_VISITORS = 100;
/** Both versions together need this many responses. */
export const MIN_SUBMITS = 10;

/** Responses per visitor, 0 to 1. */
const rate = (s: VariantStats): number => (s.views ? Math.min(1, s.submits / s.views) : 0);

/** Responses per 100 visitors, one decimal. */
export const conversion = (s: VariantStats): number => Math.min(100, percent(s.submits, s.views));

/** Standard normal cumulative distribution (Abramowitz and Stegun 26.2.17). */
function normalCdf(z: number): number {
	const t = 1 / (1 + 0.2316419 * Math.abs(z));
	const d = Math.exp((-z * z) / 2) / Math.sqrt(2 * Math.PI);
	const tail =
		d *
		t *
		(0.31938153 + t * (-0.356563782 + t * (1.781477937 + t * (-1.821255978 + t * 1.330274429))));
	return z >= 0 ? 1 - tail : tail;
}

/** Chance (0 to 1) that version B really converts more than A. */
export function chanceBWins(a: VariantStats, b: VariantStats): number {
	// One success and one failure added to each side keep small samples away from 0 and 1.
	const est = (s: VariantStats) => {
		const n = s.views + 2;
		const p = (Math.min(s.submits, s.views) + 1) / n;
		return { p, v: (p * (1 - p)) / n };
	};
	const x = est(a);
	const y = est(b);
	return normalCdf((y.p - x.p) / Math.sqrt(x.v + y.v));
}

export type Verdict =
	| { kind: 'early'; /** Visitors still missing on the version with fewer. */ missing: number }
	| { kind: 'tie' }
	| {
			kind: 'winner';
			variant: Variant;
			/** How much more it converts, in percent; null when the other has no responses. */
			lift: number | null;
			/** 95 to 99. */
			confidence: number;
	  };

/** What the numbers say so far. A winner needs 95% confidence. */
export function verdict(a: VariantStats, b: VariantStats): Verdict {
	const fewer = Math.min(a.views, b.views);
	if (fewer < MIN_VISITORS || a.submits + b.submits < MIN_SUBMITS)
		return { kind: 'early', missing: Math.max(0, MIN_VISITORS - fewer) };
	const chance = chanceBWins(a, b);
	const sure = Math.max(chance, 1 - chance);
	if (sure < 0.95) return { kind: 'tie' };
	const variant: Variant = chance > 0.5 ? 'b' : 'a';
	const [win, lose] = variant === 'b' ? [rate(b), rate(a)] : [rate(a), rate(b)];
	return {
		kind: 'winner',
		variant,
		lift: lose > 0 ? Math.round((win / lose - 1) * 100) : null,
		confidence: Math.min(99, Math.floor(sure * 100))
	};
}

// ---------- plain-language texts for the "Teste A/B" tab ----------

const pt = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 });
const plural = (n: number, one: string, many: string) => `${pt.format(n)} ${n === 1 ? one : many}`;

/** "50% veem a versão A, 50% veem a versão B". */
export function splitText(split: number): string {
	return `${100 - split}% veem a versão A, ${split}% veem a versão B`;
}

/** The sentence that reads the result. Statistics come from `verdict()`. */
export function verdictText(v: Verdict): string {
	if (v.kind === 'early') {
		return v.missing > 0
			? `Ainda é cedo: faltam ${plural(v.missing, 'visitante', 'visitantes')} na versão com menos acessos para confiar no resultado.`
			: 'Ainda é cedo: há poucas respostas para dizer qual é melhor. Continue o teste.';
	}
	if (v.kind === 'tie') return 'Até agora as duas convertem de forma parecida.';
	const name = v.variant === 'b' ? 'B' : 'A';
	const more = v.lift === null ? 'converte mais' : `converte ${pt.format(v.lift)}% mais`;
	return `A versão ${name} ${more}. ${v.confidence}% de confiança.`;
}

/** Days since an ISO date (never negative). */
export function daysSince(iso: string | null, now = Date.now()): number {
	if (!iso) return 0;
	return Math.max(0, Math.floor((now - new Date(iso).getTime()) / 86_400_000));
}

/** Recommended minimum length of a test. */
export const MIN_DAYS = 7;

/** Tip to keep the test running, or null when it already ran long enough. */
export function durationTip(startedAt: string | null, now = Date.now()): string | null {
	if (daysSince(startedAt, now) >= MIN_DAYS) return null;
	return 'Deixe o teste rodar por pelo menos 7 dias. Assim ele pega dias úteis e fins de semana.';
}

export interface CompareRow {
	id: 'views' | 'starts' | 'submits' | 'hot' | 'meetings';
	label: string;
	a: number;
	b: number;
	/** Largest count of the row set, the full width of the bars. */
	max: number;
}

/** Rows of the side-by-side funnel; "Quentes" and "Reunião marcada" only when they make sense. */
export function compareRows(
	a: VariantStats,
	b: VariantStats,
	opts: { scoring: boolean; booking: boolean }
): CompareRow[] {
	const max = Math.max(a.views, b.views, 1);
	const all: [CompareRow['id'], string, keyof VariantStats, boolean][] = [
		['views', 'Visitantes', 'views', true],
		['starts', 'Começaram', 'starts', true],
		['submits', 'Responderam', 'submits', true],
		['hot', 'Quentes', 'hot', opts.scoring],
		['meetings', 'Reunião marcada', 'meetings', opts.booking]
	];
	return all
		.filter(([, , key, on]) => on || a[key] > 0 || b[key] > 0)
		.map(([id, label, key]) => ({ id, label, a: a[key], b: b[key], max }));
}

/** Bar width in percent; a tiny nonzero count stays visible. */
export function barWidth(count: number, max: number): number {
	if (count <= 0 || max <= 0) return 0;
	return Math.max(2, Math.min(100, Math.round((count / max) * 100)));
}

/** Error text for the test actions, in plain pt-BR. */
export function experimentError(status: number, code: string): string {
	if (code === 'not_published') return 'Publique o formulário antes de fazer um teste.';
	if (code === 'experiment_exists') return 'Já existe um teste para este formulário.';
	if (code === 'no_changes')
		return 'A versão B ainda está igual à A. Mude algo nela e tente de novo.';
	if (status === 422) return 'A versão B tem itens para corrigir.';
	if (status === 404) return 'Este teste não existe mais. Atualize a página.';
	return 'Não foi possível concluir. Tente novamente.';
}

/** Result of an ended test, e.g. "Ficou a versão B". */
export function winnerText(winner: Variant | null): string {
	return winner === 'b'
		? 'Ficou a versão B'
		: winner === 'a'
			? 'Ficou a versão A'
			: 'Sem resultado';
}
