import { describe, expect, it } from 'vitest';
import { chanceBWins, conversion, verdict, type VariantStats } from './experiment.ts';

const s = (views: number, submits: number): VariantStats => ({
	views,
	submits,
	starts: views,
	hot: 0,
	meetings: 0
});

describe('experiment', () => {
	it('converts responses to a rate that never passes 100%', () => {
		expect(conversion(s(200, 50))).toBe(25);
		expect(conversion(s(0, 0))).toBe(0);
		expect(conversion(s(2, 5))).toBe(100);
	});
	it('is even when the versions are equal and symmetric otherwise', () => {
		expect(chanceBWins(s(500, 50), s(500, 50))).toBeCloseTo(0.5, 5);
		const up = chanceBWins(s(500, 50), s(500, 70));
		expect(up).toBeGreaterThan(0.95);
		expect(chanceBWins(s(500, 70), s(500, 50))).toBeCloseTo(1 - up, 5);
	});
	it('waits for enough visitors and responses', () => {
		expect(verdict(s(40, 4), s(500, 100))).toEqual({ kind: 'early', missing: 60 });
		expect(verdict(s(300, 2), s(300, 5))).toEqual({ kind: 'early', missing: 0 });
	});
	it('calls a tie or a winner', () => {
		expect(verdict(s(500, 50), s(500, 55))).toEqual({ kind: 'tie' });
		expect(verdict(s(1000, 100), s(1000, 150))).toEqual({
			kind: 'winner',
			variant: 'b',
			lift: 50,
			confidence: 99
		});
		expect(verdict(s(1000, 150), s(1000, 100))).toMatchObject({ variant: 'a', lift: 50 });
		expect(verdict(s(500, 0), s(500, 30))).toMatchObject({ variant: 'b', lift: null });
	});
});

import {
	barWidth,
	compareRows,
	durationTip,
	experimentError,
	splitText,
	verdictText,
	winnerText
} from './experiment.ts';

describe('experiment texts', () => {
	it('reads the split', () => {
		expect(splitText(50)).toBe('50% veem a versão A, 50% veem a versão B');
		expect(splitText(30)).toBe('70% veem a versão A, 30% veem a versão B');
	});
	it('words the verdict', () => {
		expect(verdictText({ kind: 'early', missing: 40 })).toContain('faltam 40 visitantes');
		expect(verdictText({ kind: 'early', missing: 1 })).toContain('faltam 1 visitante ');
		expect(verdictText({ kind: 'early', missing: 0 })).toContain('poucas respostas');
		expect(verdictText({ kind: 'tie' })).toBe('Até agora as duas convertem de forma parecida.');
		expect(verdictText({ kind: 'winner', variant: 'b', lift: 50, confidence: 99 })).toBe(
			'A versão B converte 50% mais. 99% de confiança.'
		);
		expect(verdictText({ kind: 'winner', variant: 'a', lift: null, confidence: 95 })).toBe(
			'A versão A converte mais. 95% de confiança.'
		);
	});
	it('suggests 7 days only for young tests', () => {
		const now = Date.parse('2026-12-18T12:00:00Z');
		expect(durationTip('2026-12-16T12:00:00Z', now)).toContain('7 dias');
		expect(durationTip('2026-12-10T12:00:00Z', now)).toBeNull();
	});
	it('shows optional rows only when they apply', () => {
		const z = { views: 10, starts: 5, submits: 2, hot: 0, meetings: 0 };
		const ids = (o: { scoring: boolean; booking: boolean }) =>
			compareRows(z, z, o).map((r) => r.id);
		expect(ids({ scoring: false, booking: false })).toEqual(['views', 'starts', 'submits']);
		expect(ids({ scoring: true, booking: true })).toHaveLength(5);
		expect(
			compareRows(z, { ...z, meetings: 1 }, { scoring: false, booking: false }).map((r) => r.id)
		).toContain('meetings');
	});
	it('sizes bars', () => {
		expect(barWidth(0, 10)).toBe(0);
		expect(barWidth(10, 10)).toBe(100);
		expect(barWidth(1, 1000)).toBe(2);
	});
	it('words errors and winners', () => {
		expect(experimentError(409, 'no_changes')).toContain('igual à A');
		expect(experimentError(422, 'invalid form definition')).toContain('itens para corrigir');
		expect(winnerText('b')).toBe('Ficou a versão B');
	});
});
