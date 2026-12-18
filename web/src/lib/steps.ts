import { isBlock, isLoading } from './blocks.ts';
import { buildPages, visiblePages, type FormPage } from './conditions.ts';
import { assetUrl } from './ending.ts';
import type { Field } from './forms.ts';

export interface FormStep extends FormPage {
	/** A loading screen: alone on its step, moves on by itself. */
	loading?: Field;
}

/**
 * Builds visible navigation steps while preserving page markers and question order.
 * A loading block always gets a step of its own, splitting its page when needed.
 */
export function buildSteps(fields: Field[], onePerScreen: boolean): FormStep[] {
	// Every step keeps its page marker: the page title shows above each of its
	// questions, and the page condition still hides all of them.
	return buildPages(fields).flatMap((page) => {
		const steps: FormStep[] = [];
		let current: Field[] = [];
		let pageKeyUsed = false;
		const close = () => {
			if (!current.length) return;
			// Keys identify steps in the funnel: a page without loading keeps its own key,
			// and one question per screen uses the question's.
			const anchor = current.find((f) => !isBlock(f)) ?? current[0];
			const key = onePerScreen || pageKeyUsed ? `${page.key}:${anchor.id}` : page.key;
			pageKeyUsed = true;
			steps.push({ key, marker: page.marker, questions: current });
			current = [];
		};
		for (const f of page.questions) {
			if (isLoading(f)) {
				close();
				steps.push({
					key: `${page.key}:${f.id}`,
					marker: page.marker,
					questions: [f],
					loading: f
				});
				continue;
			}
			current.push(f);
			// Content blocks share the screen of the question that follows them.
			if (onePerScreen && !isBlock(f)) close();
		}
		close();
		return steps.length || onePerScreen ? steps : [page];
	});
}

/** Steps with something visible (visiblePages keeps the objects, so `loading` survives). */
export const visibleSteps = (steps: FormStep[], visible: Set<string>) =>
	visiblePages(steps, visible) as FormStep[];

/** Steps the respondent navigates: loading screens after the last real step are dropped. */
export function navigableSteps<T extends { loading?: Field }>(steps: T[]): T[] {
	let end = steps.length;
	while (end > 0 && steps[end - 1].loading) end--;
	return steps.slice(0, end);
}

/** The loading screen shown between sending and the ending: the last of the trailing ones. */
export function trailingLoading(steps: { loading?: Field }[]): Field | undefined {
	return steps.at(-1)?.loading;
}

/**
 * Images of the step after `index`, to fetch while the person is still answering. A
 * loading screen has none, so the step behind it counts.
 */
export function nextImages(steps: FormStep[], index: number, visible: Set<string>): string[] {
	const next = steps.slice(index + 1).find((s) => !s.loading);
	const urls = (next?.questions ?? [])
		.filter((f) => visible.has(f.id))
		.flatMap((f) => [f.block?.image_url, ...(f.options ?? []).map((o) => o.image_url)])
		.map(assetUrl);
	return [...new Set(urls.filter((u) => u !== undefined))];
}
