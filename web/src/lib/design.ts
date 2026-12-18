// Presentation settings mirroring app/internal/models/theme.go and settings.go.

import type { Scoring } from './score.ts';

export type ThemeMode = 'dark' | 'light';
export type ThemeTransition = 'up' | 'side' | 'fade' | 'zoom' | 'none';

export interface Theme {
	/** Missing means 'dark'. */
	mode?: ThemeMode;
	/** "#RRGGBB" */
	primary_color?: string;
	/** "#RRGGBB" */
	background_color?: string;
	/** "#RRGGBB"; missing follows the mode. Muted text is derived from it. */
	text_color?: string;
	/** Step and screen changes; missing means 'up'. */
	transition?: ThemeTransition;
	font?: string;
	radius?: string;
	/** http(s) link or uploaded file path "/files/<id>" (see assetUrl in ending.ts). */
	logo_url?: string;
	cover_url?: string;
}

export interface Welcome {
	enabled?: boolean;
	title?: string;
	message?: string;
	image_url?: string;
	button_label?: string;
}

export type Layout = '' | 'one_per_screen';

export interface Settings {
	/** '' or missing: one page at a time; 'one_per_screen': one question at a time. */
	layout?: Layout;
	next_label?: string;
	back_label?: string;
	submit_label?: string;
	hide_progress?: boolean;
	/** '' or missing: plain bar; 'runner': an emoji walks to the finish; 'piggy': a piggy bank fills up. */
	progress_style?: '' | 'runner' | 'piggy';
	/** 'runner' only; missing means 🚀. */
	progress_emoji?: string;
	/** Cheerful lines along the way ("Metade já foi!"). */
	progress_phrases?: boolean;
	/** Trust badge under the submit button; shown unless hidden. */
	hide_trust_badge?: boolean;
	/** Replaces the default trust sentence (max 160). */
	trust_text?: string;
	/** Lead scoring; missing means off. */
	scoring?: Scoring;
}

/** Copy without empty strings and false flags, so unchanged settings stay '{}'. */
function compact<T extends object>(o: T): T {
	const out: Record<string, unknown> = {};
	for (const [k, v] of Object.entries(o as Record<string, unknown>)) {
		const value = typeof v === 'string' ? v.trim() : v;
		if (value !== '' && value !== false && value !== undefined && value !== null) out[k] = value;
	}
	return out as T;
}

/** Default trust badge sentence under the submit button. */
export const TRUST_TEXT = 'Seus dados estão seguros e protegidos pela LGPD.';

// API payload builders. Workers may add type-specific rules.
export const cleanTheme = (t: Theme): Theme => compact(t);
export const cleanWelcome = (w: Welcome): Welcome => (w.enabled ? compact(w) : {});
export const cleanSettings = (s: Settings): Settings =>
	compact({
		...s,
		// The API only takes whole numbers; a box being retyped counts as 0.
		scoring: s.scoring && {
			warm: Math.trunc(s.scoring.warm) || 0,
			hot: Math.trunc(s.scoring.hot) || 0
		}
	});
