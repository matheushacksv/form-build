// Look of the public form: fonts, radius presets and the CSS variables
// (see routes/layout.css). Mirrors app/internal/models/theme.go.

import type { Theme, ThemeMode, ThemeTransition } from './design.ts';

export const MODES: { id: ThemeMode; label: string }[] = [
	{ id: 'dark', label: 'Escuro' },
	{ id: 'light', label: 'Claro' }
];

export const TRANSITIONS: { id: ThemeTransition; label: string }[] = [
	{ id: 'up', label: 'Subir' },
	{ id: 'side', label: 'Deslizar para o lado' },
	{ id: 'fade', label: 'Esmaecer' },
	{ id: 'zoom', label: 'Zoom' },
	{ id: 'none', label: 'Nenhuma' }
];

/** Transition with the default applied. */
export const themeTransition = (theme: Theme): ThemeTransition =>
	TRANSITIONS.some((t) => t.id === theme.transition) ? theme.transition! : 'up';

/** Mode with the default applied. */
export const themeMode = (theme: Theme): ThemeMode => (theme.mode === 'light' ? 'light' : 'dark');

export interface FontOption {
	/** Value stored in Theme.font; keep in sync with ThemeFonts in Go. */
	id: string;
	label: string;
	/** CSS font-family value. */
	family: string;
	/** Loads the self-hosted @font-face rules (only when the font is used). */
	load: () => Promise<unknown>;
}

const SYSTEM = 'ui-sans-serif, system-ui, sans-serif';

export const FONTS: FontOption[] = [
	{
		id: 'inter',
		label: 'Inter',
		family: `'Inter Variable', ${SYSTEM}`,
		load: () => import('@fontsource-variable/inter/index.css')
	},
	{
		id: 'nunito',
		label: 'Nunito',
		family: `'Nunito Variable', ${SYSTEM}`,
		load: () => import('@fontsource-variable/nunito/index.css')
	},
	{
		id: 'lora',
		label: 'Lora (serifada)',
		family: `'Lora Variable', ui-serif, Georgia, serif`,
		load: () => import('@fontsource-variable/lora/index.css')
	},
	{
		id: 'merriweather',
		label: 'Merriweather (serifada)',
		family: `'Merriweather', ui-serif, Georgia, serif`,
		load: () => import('@fontsource/merriweather/index.css')
	},
	{
		id: 'playfair-display',
		label: 'Playfair Display (títulos)',
		family: `'Playfair Display Variable', ui-serif, Georgia, serif`,
		load: () => import('@fontsource-variable/playfair-display/index.css')
	},
	{
		id: 'roboto-mono',
		label: 'Roboto Mono (monoespaçada)',
		family: `'Roboto Mono', ui-monospace, monospace`,
		load: () => import('@fontsource/roboto-mono/index.css')
	}
];

export const findFont = (id: string | undefined) => FONTS.find((f) => f.id === id);

/** Loads the font's CSS once; unknown or empty ids do nothing. */
const loaded = new Set<string>();
export async function loadFont(id: string | undefined): Promise<void> {
	const font = findFont(id);
	if (!font || loaded.has(font.id)) return;
	loaded.add(font.id);
	try {
		await font.load();
	} catch {
		loaded.delete(font.id); // fall back to the system font; retry next time
	}
}

export interface RadiusPreset {
	id: string;
	label: string;
	/** Buttons and inputs. */
	radius: string;
	/** The form card. */
	card: string;
}

export const RADII: RadiusPreset[] = [
	{ id: 'none', label: 'Reto', radius: '0', card: '0' },
	{ id: 'small', label: 'Pequeno', radius: '0.25rem', card: '0.5rem' },
	{ id: 'medium', label: 'Médio', radius: '0.5rem', card: '0.75rem' },
	{ id: 'large', label: 'Grande', radius: '1rem', card: '1.5rem' }
];

export const findRadius = (id: string | undefined) => RADII.find((r) => r.id === id);

const HEX = /^#[0-9a-fA-F]{6}$/;
export const isHexColor = (v: string | undefined): v is string => !!v && HEX.test(v);

function rgb(hex: string): [number, number, number] {
	const n = parseInt(hex.slice(1), 16);
	return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function luminance(hex: string): number {
	const [r, g, b] = rgb(hex).map((c) => {
		const s = c / 255;
		return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** Black or white, whichever reads better on this background. */
export const onColor = (hex: string): string => (luminance(hex) > 0.179 ? '#000000' : '#ffffff');

/** Mixes the color with black (amount 0..1). */
export function darken(hex: string, amount = 0.15): string {
	return (
		'#' +
		rgb(hex)
			.map((c) =>
				Math.round(c * (1 - amount))
					.toString(16)
					.padStart(2, '0')
			)
			.join('')
	);
}

/** Inline style declarations for ThemeFrame; invalid or empty values are skipped. */
export function themeStyle(theme: Theme): string {
	const out: string[] = [];
	if (isHexColor(theme.primary_color)) {
		out.push(
			`--fb-primary:${theme.primary_color}`,
			`--fb-primary-hover:${darken(theme.primary_color)}`,
			`--fb-on-primary:${onColor(theme.primary_color)}`
		);
	}
	if (isHexColor(theme.background_color)) out.push(`--fb-bg:${theme.background_color}`);
	if (isHexColor(theme.text_color)) {
		// Descriptions, hints and placeholders are the same color, faded.
		const c = theme.text_color;
		out.push(
			`--fb-text:${c}`,
			`--fb-muted:color-mix(in srgb,${c} 72%,transparent)`,
			`--fb-subtle:color-mix(in srgb,${c} 52%,transparent)`
		);
	}
	const radius = findRadius(theme.radius);
	if (radius) out.push(`--fb-radius:${radius.radius}`, `--fb-card-radius:${radius.card}`);
	const font = findFont(theme.font);
	if (font) out.push(`--fb-font:${font.family}`);
	return out.join(';');
}

// Instant hints while typing; the API problems are the source of truth.
export const colorHint = (v: string | undefined): string =>
	v && !HEX.test(v) ? 'Use o formato #RRGGBB, por exemplo #17B867.' : '';

// Messages produced by ValidateTheme / ValidateWelcome, keyed by "<section>.<field>".
const PROBLEM_TEXT: Record<string, string> = {
	'theme.primary_color': 'Cor principal inválida: use o formato #RRGGBB.',
	'theme.background_color': 'Cor de fundo inválida: use o formato #RRGGBB.',
	'theme.mode': 'Estilo inválido.',
	'theme.text_color': 'Cor do texto inválida: use o formato #RRGGBB.',
	'theme.transition': 'Transição inválida.',
	'theme.font': 'Fonte inválida.',
	'theme.radius': 'Arredondamento inválido.',
	'theme.logo_url': 'Logo inválido: envie um arquivo ou use um endereço completo (https://).',
	'theme.cover_url': 'Capa inválida: envie um arquivo ou use um endereço completo (https://).',
	'welcome.title': 'O título da tela de boas-vindas é longo demais.',
	'welcome.message': 'A mensagem da tela de boas-vindas é longa demais.',
	'welcome.button_label': 'O texto do botão é longo demais.',
	'welcome.image_url': 'Imagem inválida: envie um arquivo ou use um endereço completo (https://).'
};

/** Translates "theme.x: ..." / "welcome.x: ..." API problems; others pass through. */
export function translateDesignProblem(raw: string): string {
	const m = /^((?:theme|welcome)\.[a-z_]+): /.exec(raw);
	return (m && PROBLEM_TEXT[m[1]]) || raw;
}
