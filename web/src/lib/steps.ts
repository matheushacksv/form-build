import { buildPages, type FormPage } from './conditions.ts';
import type { Field } from './forms.ts';

/** Builds visible navigation steps while preserving page markers and question order. */
export function buildSteps(fields: Field[], onePerScreen: boolean): FormPage[] {
	const pages = buildPages(fields);
	if (!onePerScreen) return pages;
	return pages.flatMap((page) =>
		// Every step keeps its page marker: the page title shows above each of its
		// questions, and the page condition still hides all of them.
		page.questions.map((question) => ({
			key: `${page.key}:${question.id}`,
			marker: page.marker,
			questions: [question]
		}))
	);
}
