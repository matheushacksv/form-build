import { buildPages, type FormPage } from './conditions.ts';
import type { Field } from './forms.ts';

/** Builds visible navigation steps while preserving page markers and question order. */
export function buildSteps(fields: Field[], onePerScreen: boolean): FormPage[] {
	const pages = buildPages(fields);
	if (!onePerScreen) return pages;
	return pages.flatMap((page) =>
		page.questions.map((question, index) => ({
			key: `${page.key}:${question.id}`,
			marker: index === 0 ? page.marker : undefined,
			questions: [question]
		}))
	);
}
