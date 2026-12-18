// The steps of the funnel, with the form's alternative paths put side by side. Uses the
// same branches as the flow map. Apart from analytics.ts because the public form loads that one.

import { stepLabel, type FunnelPath, type FunnelStep } from './analytics.ts';
import type { Ending, EndingVariant } from './ending.ts';
import { buildFlow, type FlowPage } from './flow.ts';
import { conditionSummary, type Field } from './forms.ts';
import { buildSteps, type FormStep } from './steps.ts';

/** When everything on the step depends on an answer, the step is not for everybody. */
function stepCondition(step: FormStep, fields: Field[]): string | null {
	const shown = step.questions.filter((q) => q.type !== 'hidden');
	if (!shown.length || !shown.every((q) => q.condition?.rules.length)) return null;
	return shown.length === 1
		? `Se ${conditionSummary(shown[0].condition, fields)}`
		: 'Conforme as respostas';
}

export function funnelSteps(
	fields: Field[],
	onePerScreen: boolean,
	ending: Ending,
	variants: EndingVariant[]
): FunnelStep[] {
	// Loading screens pass by themselves: nobody decides to leave there.
	const steps = buildSteps(fields, onePerScreen)
		.filter((s) => !s.loading)
		.map((step, i) => ({ step, key: step.key, label: stepLabel(step, i) }));
	const stepsOf = (page: FlowPage) => steps.filter((s) => (s.step.marker?.id ?? '') === page.key);
	const plain = ({ key, label }: { key: string; label: string }) => ({ key, label });

	return buildFlow(fields, ending, variants).rows.flatMap((row): FunnelStep[] => {
		if (row.kind === 'single')
			return stepsOf(row.page).map((s) => {
				const when = stepCondition(s.step, fields);
				if (!when) return plain(s);
				return { ...plain(s), paths: [{ label: when, steps: [plain(s)], ends: false }] };
			});

		const paths: FunnelPath[] = row.lanes
			.map((lane, i) => ({
				label: lane[0].answerLabel || lane[0].edgeLabel,
				steps: lane.flatMap(stepsOf).map(plain),
				ends: row.laneEndings[i] >= 0
			}))
			.filter((p) => p.steps.length);
		if (!paths.length) return [];
		const asked = fields.find((f) => f.label.trim() === row.question);
		return [
			{
				key: paths[0].steps[0].key,
				label:
					paths.length === 1
						? paths[0].steps[0].label
						: row.question
							? `Caminhos: ${row.question}`
							: 'Caminhos diferentes',
				paths,
				// Everybody takes one of the paths only when the question cannot be skipped.
				everyone:
					!row.canSkip &&
					paths.length === row.lanes.length &&
					!!asked?.required &&
					!asked.condition?.rules.length
			}
		];
	});
}
