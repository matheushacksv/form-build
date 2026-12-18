import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
	biggestLossSentence,
	buildFunnel,
	conversionRates,
	dropOff,
	funnelSummary,
	lossText,
	segmentWidths,
	hasData,
	percent,
	sessionId,
	track,
	type Analytics
} from './analytics.ts';
import type { Condition, Field } from './forms.ts';
import { funnelSteps } from './funnel.ts';

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

function memoryStorage() {
	const m = new Map<string, string>();
	return {
		getItem: (k: string) => m.get(k) ?? null,
		setItem: (k: string, v: string) => void m.set(k, v)
	};
}

describe('percent / dropOff', () => {
	it('handles zero totals', () => {
		expect(percent(5, 0)).toBe(0);
		expect(dropOff(0, 0)).toBe(0);
	});
	it('rounds to one decimal', () => {
		expect(percent(1, 3)).toBe(33.3);
		expect(dropOff(10, 7)).toBe(30);
	});
	it('clamps growth to 0', () => {
		expect(dropOff(5, 8)).toBe(0);
	});
});

const fields: Field[] = [
	{ id: 'a', type: 'short_text', label: 'Nome', required: false },
	{ id: 'p', type: 'page', label: 'Contato', required: false },
	{ id: 'b', type: 'email', label: 'Email', required: false }
];

const formSteps = (f: Field[], one: boolean) => funnelSteps(f, one, {}, []);

describe('funnelSteps', () => {
	it('labels pages', () => {
		expect(formSteps(fields, false)).toEqual([
			{ key: '', label: 'Nome' },
			{ key: 'p', label: 'Contato' }
		]);
	});
	it('labels questions in one-per-screen', () => {
		expect(formSteps(fields, true)).toEqual([
			{ key: ':a', label: 'Nome' },
			{ key: 'p:b', label: 'Contato' }
		]);
	});
});

describe('buildFunnel', () => {
	const data: Analytics = {
		views: 100,
		starts: 80,
		submits: 20,
		steps: [
			{ key: 'p', reached: 40 },
			{ key: '', reached: 70 },
			{ key: 'gone', reached: 99 }
		]
	};
	const steps = formSteps(fields, false);

	it('orders stages, drops unknown keys and computes rates', () => {
		const f = buildFunnel(data, steps);
		expect(f.map((s) => [s.id, s.count])).toEqual([
			['view', 100],
			['start', 80],
			['step:', 70],
			['step:p', 40],
			['submit', 20]
		]);
		expect(f[0].dropOff).toBeNull();
		expect(f[1].pctOfViews).toBe(80);
		expect(f[3].dropOff).toBe(42.9);
	});
	it('marks the worst step drop-off', () => {
		const f = buildFunnel(data, steps);
		expect(f.filter((s) => s.worst).map((s) => s.id)).toEqual(['submit']);
	});
	it('does not mark anything without drop-off', () => {
		const f = buildFunnel({ views: 2, starts: 2, submits: 2, steps: [] }, []);
		expect(f.some((s) => s.worst)).toBe(false);
	});
	it('is safe with no views', () => {
		const f = buildFunnel({ views: 0, starts: 0, submits: 0, steps: [] }, steps);
		expect(f.every((s) => s.pctOfViews === 0 && !s.worst)).toBe(true);
	});
});

describe('conversionRates / hasData', () => {
	it('computes both rates', () => {
		expect(conversionRates({ views: 200, starts: 50, submits: 25, steps: [] })).toEqual({
			completion: 12.5,
			startToSubmit: 50
		});
		expect(conversionRates({ views: 0, starts: 0, submits: 0, steps: [] }).completion).toBe(0);
	});
	it('detects empty', () => {
		expect(hasData({ views: 0, starts: 0, submits: 0, steps: [] })).toBe(false);
		expect(hasData({ views: 1, starts: 0, submits: 0, steps: [] })).toBe(true);
	});
});

describe('sessionId / track', () => {
	beforeEach(() => {
		vi.stubGlobal('sessionStorage', memoryStorage());
	});
	afterEach(() => vi.unstubAllGlobals());

	it('is stable per form and different across forms', () => {
		const a = sessionId('f1');
		expect(a).toMatch(UUID);
		expect(sessionId('f1')).toBe(a);
		expect(sessionId('f2')).not.toBe(a);
	});
	it('works without sessionStorage', () => {
		vi.stubGlobal('sessionStorage', {
			getItem() {
				throw new Error('blocked');
			},
			setItem() {
				throw new Error('blocked');
			}
		});
		expect(sessionId('f1')).toMatch(UUID);
	});
	it('sends a beacon', () => {
		const sendBeacon = vi.fn(() => true);
		vi.stubGlobal('navigator', { sendBeacon });
		track('f1', 'step', 'p');
		expect(sendBeacon).toHaveBeenCalledTimes(1);
		const [url] = sendBeacon.mock.calls[0] as unknown as [string];
		expect(url).toBe('/api/public/forms/f1/events');
	});
	it('falls back to keepalive fetch', () => {
		const fetchMock = vi.fn(() => Promise.resolve(new Response(null, { status: 204 })));
		vi.stubGlobal('navigator', { sendBeacon: () => false });
		vi.stubGlobal('fetch', fetchMock);
		track('f1', 'view');
		expect(fetchMock).toHaveBeenCalledTimes(1);
		const init = (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1];
		expect(init.keepalive).toBe(true);
		expect(JSON.parse(init.body as string)).toMatchObject({ kind: 'view', step_key: '' });
	});
	it('never throws', () => {
		vi.stubGlobal('navigator', {
			sendBeacon() {
				throw new Error('boom');
			}
		});
		vi.stubGlobal('fetch', () => Promise.reject(new Error('offline')));
		expect(() => track('f1', 'start')).not.toThrow();
	});
});

describe('funnel presentation helpers', () => {
	const st = (views: number, starts: number, steps: number[], submits: number) =>
		buildFunnel(
			{ views, starts, submits, steps: steps.map((reached, i) => ({ key: `k${i}`, reached })) },
			steps.map((_, i) => ({ key: `k${i}`, label: `Etapa ${i + 1}` }))
		);

	it('segmentWidths keeps a minimum and never widens', () => {
		const f = st(100, 80, [70, 3], 1);
		expect(segmentWidths(f)).toEqual([100, 80, 70, 12, 12]);
		const odd = st(100, 50, [90], 10);
		expect(segmentWidths(odd)).toEqual([100, 50, 50, 12]);
	});

	it('lossText', () => {
		expect(lossText(40, 28)).toBe('−12 pessoas (−30%)');
		expect(lossText(10, 9)).toBe('−1 pessoa (−10%)');
		expect(lossText(3, 3)).toBeNull();
		expect(lossText(3, 5)).toBeNull();
		expect(lossText(1000, 500)).toBe('−500 pessoas (−50%)');
	});

	it('biggestLossSentence names the worst step', () => {
		const f = st(100, 100, [100, 70], 70);
		expect(biggestLossSentence(f)).toBe(
			'Maior perda: entre “Etapa 1” e “Etapa 2” — 30% desistem aqui.'
		);
	});

	it('biggestLossSentence celebrates only with views and no loss', () => {
		expect(biggestLossSentence(st(10, 10, [10], 10))).toBe('Ninguém desistiu no caminho 🎉');
		expect(biggestLossSentence(st(0, 0, [0], 0))).toBeNull();
		// loss only between views and start: no step-level culprit, no celebration
		expect(biggestLossSentence(st(10, 5, [5], 5))).toBeNull();
	});

	it('funnelSummary lists every stage', () => {
		const t = funnelSummary(st(10, 5, [5], 2));
		expect(t).toContain('Visualizaram: 10 (100% dos visitantes)');
		expect(t).toContain('Enviaram: 2 (20% dos visitantes)');
	});
});

describe('funnel with paths', () => {
	const is = (value: string): Condition => ({
		logic: 'all',
		rules: [{ field: 'area', operator: 'equals', value }]
	});
	const page = (id: string, label: string, condition?: Condition): Field => ({
		id,
		type: 'page',
		label,
		required: false,
		condition
	});
	const text = (id: string, condition?: Condition): Field => ({
		id,
		type: 'short_text',
		label: id,
		required: false,
		condition
	});
	const area = (required: boolean): Field => ({
		id: 'area',
		type: 'single_choice',
		label: 'Área',
		required,
		options: [
			{ value: 'm', label: 'Marketing' },
			{ value: 'g', label: 'Gestão' }
		]
	});
	const form = (required = true) => [
		area(required),
		page('pm', 'Para o marketing', is('m')),
		text('x'),
		page('pg', 'Para a gestão', is('g')),
		text('y'),
		page('fim', 'Fim'),
		text('z')
	];
	const data = (steps: Record<string, number>, submits: number): Analytics => ({
		views: 10,
		starts: 10,
		submits,
		steps: Object.entries(steps).map(([key, reached]) => ({ key, reached }))
	});

	it('taking one path is not giving up on the others', () => {
		const f = buildFunnel(data({ '': 10, pg: 10, fim: 10 }, 10), formSteps(form(), false));
		expect(f.map((s) => s.label)).toEqual([
			'Visualizaram',
			'Iniciaram',
			'Área',
			'Caminhos: Área',
			'Fim',
			'Enviaram'
		]);
		expect(f[3].count).toBe(10);
		expect(f[3].paths?.map((p) => [p.label, p.count])).toEqual([
			['Marketing', 0],
			['Gestão', 10]
		]);
		expect(biggestLossSentence(f)).toBe('Ninguém desistiu no caminho 🎉');
		expect(segmentWidths(f)).toEqual([100, 100, 100, 100, 100, 100]);
	});

	it('adds the paths up to find who left before and after them', () => {
		const f = buildFunnel(data({ '': 10, pm: 3, pg: 5, fim: 4 }, 4), formSteps(form(), false));
		expect(f[3].dropOff).toBe(20);
		expect(f[4].dropOff).toBe(50);
		expect(biggestLossSentence(f)).toContain('entre “Caminhos: Área” e “Fim”');
	});

	it('does not call it a loss when the paths can be skipped', () => {
		const f = buildFunnel(data({ '': 10, pm: 1, pg: 2, fim: 9 }, 9), formSteps(form(false), false));
		expect(f[3].dropOff).toBeNull();
		expect(f[3].paths?.at(-1)).toMatchObject({ count: 7, others: true });
		expect(f[4].from).toEqual({ label: 'Área', count: 10 });
		expect(f[4].dropOff).toBe(10);
		expect(segmentWidths(f)[3]).toBe(100);
	});

	it('a single question that depends on an answer works the same way', () => {
		const steps = formSteps([area(true), text('x', is('m')), text('z')], true);
		const f = buildFunnel(data({ ':area': 10, ':x': 2, ':z': 10 }, 10), steps);
		expect(f[3].paths?.[0]).toMatchObject({ label: 'Se Área é igual a Marketing', count: 2 });
		expect(f.every((s) => !s.dropOff)).toBe(true);
	});

	it('people who finish on their own path did not give up', () => {
		const notM: Condition = {
			logic: 'all',
			rules: [{ field: 'area', operator: 'not_equals', value: 'm' }]
		};
		const fields = [
			area(true),
			page('pm', 'Para o marketing', is('m')),
			text('x'),
			page('fim', 'Fim', notM),
			text('z')
		];
		const steps = funnelSteps(fields, false, {}, [{ condition: is('m'), ending: {} }]);
		const f = buildFunnel(data({ '': 10, pm: 4, fim: 6 }, 10), steps);
		expect(f.map((s) => s.id)).toEqual(['view', 'start', 'step:', 'step:pm', 'step:fim', 'submit']);
		expect(f.every((s) => !s.dropOff)).toBe(true);
	});
});
