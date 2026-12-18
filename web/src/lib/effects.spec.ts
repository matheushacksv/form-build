import { describe, expect, it } from 'vitest';
import {
	burstPlan,
	cleanEffect,
	fallPlan,
	MAX_DURATION_MS,
	MAX_PIECES,
	MAX_SPARKS,
	playEffect
} from './effects.ts';

const seeded =
	(seed = 1) =>
	() => {
		seed = (seed * 16807) % 2147483647;
		return seed / 2147483647;
	};

describe('fallPlan', () => {
	it('caps the number of pieces', () => {
		expect(fallPlan(500, seeded())).toHaveLength(MAX_PIECES);
		expect(fallPlan(-3)).toHaveLength(0);
	});
	it('ends within the time limit', () => {
		for (const p of fallPlan(45, seeded(7))) {
			expect((p.delay + p.duration) * 1000).toBeLessThanOrEqual(MAX_DURATION_MS);
			expect(p.left).toBeGreaterThanOrEqual(0);
			expect(p.left).toBeLessThan(100);
		}
	});
});

describe('burstPlan', () => {
	it('has 4 or 5 bursts and at most MAX_SPARKS particles', () => {
		for (let s = 1; s < 20; s++) {
			const bursts = burstPlan(seeded(s));
			expect([4, 5]).toContain(bursts.length);
			expect(bursts.reduce((n, b) => n + b.particles.length, 0)).toBeLessThanOrEqual(MAX_SPARKS);
			expect(new Set(bursts.map((b) => b.delay)).size).toBe(bursts.length);
		}
	});
});

describe('playEffect', () => {
	it('does nothing on the server', () => {
		expect(() => playEffect({ kind: 'confetti' })).not.toThrow();
		expect(() => playEffect(undefined)).not.toThrow();
	});
	it('cleanEffect keeps the emoji only for kind emoji', () => {
		expect(cleanEffect({ kind: 'money', emoji: 'x' })).toEqual({ kind: 'money' });
	});
});
