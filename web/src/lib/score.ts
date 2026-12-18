// Lead score (models.ComputeScore in app/internal/models/score.go). Keep both in sync:
// the API computes the stored score, this one picks the ending screen and the preview.

import { visibleFieldIds, type Answers } from './conditions.ts';
import type { Field } from './forms.ts';

export type ScoreLevel = 'cold' | 'warm' | 'hot';

/** Turns scoring on. A total >= hot is hot, >= warm is warm, else cold. */
export interface Scoring {
	warm: number;
	hot: number;
}

export interface Score {
	points: number;
	level: ScoreLevel;
}

export const SCORE_LEVELS: { level: ScoreLevel; label: string; icon: string }[] = [
	{ level: 'hot', label: 'Quente', icon: '🔥' },
	{ level: 'warm', label: 'Morno', icon: '🌤️' },
	{ level: 'cold', label: 'Frio', icon: '❄️' }
];

export const MAX_POINTS = 1000;

/** Id of the pseudo question below. Real ids start with a letter, so it never clashes. */
export const SCORE_FIELD = '_score';

/** Lets conditions of ending screens use the level like any single choice answer. */
export const SCORE_QUESTION: Field = {
	id: SCORE_FIELD,
	type: 'single_choice',
	label: 'Temperatura do lead',
	required: false,
	options: SCORE_LEVELS.map((l) => ({ value: l.level, label: l.label }))
};

/** Adds the points of the options picked in visible questions. undefined without scoring. */
export function computeScore(
	scoring: Scoring | undefined,
	fields: Field[],
	answers: Answers
): Score | undefined {
	if (!scoring) return undefined;
	const visible = visibleFieldIds(fields, answers);
	let points = 0;
	for (const f of fields) {
		if ((f.type !== 'single_choice' && f.type !== 'multiple_choice') || !visible.has(f.id))
			continue;
		const a = answers[f.id];
		for (const o of f.options ?? [])
			if (a === o.value || (Array.isArray(a) && a.includes(o.value))) points += o.points ?? 0;
	}
	return {
		points,
		level: points >= scoring.hot ? 'hot' : points >= scoring.warm ? 'warm' : 'cold'
	};
}

/** Highest total possible: best option of each single choice, positive options of each multiple choice. */
export function maxScore(fields: Field[]): number {
	let total = 0;
	for (const f of fields) {
		const points = (f.options ?? []).map((o) => o.points ?? 0);
		if (f.type === 'single_choice') total += Math.max(0, ...points);
		else if (f.type === 'multiple_choice')
			total += points.filter((p) => p > 0).reduce((a, b) => a + b, 0);
	}
	return total;
}

/** Looks up the label and icon of a level. */
export const levelInfo = (level: ScoreLevel) => SCORE_LEVELS.find((l) => l.level === level)!;

/** Translates an API problem under "settings.scoring." (path after "settings."). */
export function scoringProblemText(path: string, message: string): string | undefined {
	if (path === 'scoring.hot' && message.includes('greater than warm'))
		return '"Quente a partir de" precisa ser maior que "Morno a partir de".';
	if (path === 'scoring.warm' || path === 'scoring.hot')
		return `${path === 'scoring.warm' ? 'Morno' : 'Quente'} a partir de: use um número inteiro de -100000 a 100000.`;
	return undefined;
}
