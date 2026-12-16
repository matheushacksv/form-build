import type { Settings, Theme, Welcome } from './design.ts';
import type { Ending, EndingVariant } from './ending.ts';
import type { Field } from './forms.ts';

/** What FormRunner needs to show a form: the public form or the builder's working copy. */
export interface RunnerForm {
	title: string;
	description: string;
	fields: Field[];
	ending: Ending;
	endings: EndingVariant[];
	theme: Theme;
	welcome: Welcome;
	settings: Settings;
}

export type Stage = 'welcome' | 'form' | 'ending';
