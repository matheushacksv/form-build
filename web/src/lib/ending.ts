// Confirmation screen shown after submitting (models.Ending in app/internal/models/ending.go).

import type { EndingBooking } from './booking.ts';
import type { Answers } from './conditions.ts';
import { cleanEffect, type Effect } from './effects.ts';
import { isQuestion, needsValue, type Condition, type Field } from './forms.ts';
import { evaluateCondition, visibleFieldIds } from './conditions.ts';
import { SCORE_FIELD, SCORE_QUESTION, type Score } from './score.ts';

export type EndingType = 'message' | 'redirect';

export interface Ending {
	/** Missing means 'message' (the platform screen). */
	type?: EndingType;
	title?: string;
	/** Plain text; line breaks are kept. */
	message?: string;
	image_url?: string;
	/** YouTube, Vimeo or Panda Video link, or a direct .mp4/.webm/.ogg file. */
	video_url?: string;
	button_label?: string;
	button_url?: string;
	/** WhatsApp button: E.164 number ("+5511999998888"), opening message and button text. */
	whatsapp_number?: string;
	/** Accepts {field_id}; filled before being URL-encoded. */
	whatsapp_message?: string;
	whatsapp_label?: string;
	/** Older way of saying effect = confetti; still read, no longer written by the editor. */
	confetti?: boolean;
	/** Plays when the screen opens. */
	effect?: Effect;
	/** Calendar on this screen (message endings only). */
	booking?: EndingBooking;
	hide_submit_another?: boolean;
	redirect_url?: string;
}

/** Conditional confirmation screen (models.EndingVariant): first matching variant wins. */
export interface EndingVariant {
	condition: Condition | undefined;
	ending: Ending;
}

/**
 * The ending to show for these answers: the first variant whose condition
 * matches, else the default ending. The lead temperature counts as the answer of
 * the pseudo question SCORE_FIELD.
 */
export function pickEnding(
	defaultEnding: Ending,
	variants: EndingVariant[],
	fields: Field[],
	answers: Answers,
	score?: Score
): Ending {
	const visible = visibleFieldIds(fields, answers);
	const cleanAnswers: Answers = {};
	for (const field of fields)
		if (visible.has(field.id) && answers[field.id] !== undefined)
			cleanAnswers[field.id] = answers[field.id];
	if (score) cleanAnswers[SCORE_FIELD] = score.level;
	for (const variant of variants)
		if (variant.condition && evaluateCondition(variant.condition, cleanAnswers))
			return variant.ending;
	return defaultEnding;
}

/**
 * Questions a condition of a conditional ending may use. The lead temperature comes first
 * while scoring is on, and stays while a rule still uses it, so the rule keeps its name.
 */
export function endingCandidates(
	fields: Field[],
	scoring: boolean,
	condition?: Condition
): Field[] {
	const usesScore = condition?.rules.some((r) => r.field === SCORE_FIELD);
	return [...(scoring || usesScore ? [SCORE_QUESTION] : []), ...fields.filter(isQuestion)];
}

/** API payload for conditional endings. */
export function cleanEndingVariants(variants: EndingVariant[]): EndingVariant[] {
	return variants.map((v) => ({
		condition:
			v.condition && v.condition.rules.length
				? {
						logic: v.condition.logic,
						rules: v.condition.rules
							.filter((r) => !!r.field)
							.map((r) =>
								needsValue(r.operator)
									? { field: r.field, operator: r.operator, value: r.value }
									: { field: r.field, operator: r.operator }
							)
					}
				: undefined,
		ending: cleanEnding(v.ending)
	}));
}

/** Builds the API payload: trims text and drops what the chosen type does not use. */
export function cleanEnding(e: Ending): Ending {
	if (e.type === 'redirect') {
		const url = e.redirect_url?.trim();
		return { type: 'redirect', ...(url ? { redirect_url: url } : {}) };
	}
	const out: Ending = {};
	for (const key of [
		'title',
		'message',
		'image_url',
		'video_url',
		'button_label',
		'button_url',
		'whatsapp_number',
		'whatsapp_message',
		'whatsapp_label'
	] as const) {
		const v = e[key]?.trim();
		if (v) out[key] = v;
	}
	const effect = cleanEffect(e.effect);
	if (effect) out.effect = effect;
	else if (e.confetti) out.confetti = true;
	if (e.hide_submit_another) out.hide_submit_another = true;
	if (e.booking) {
		const title = e.booking.title?.trim();
		out.booking = {
			...(e.booking.show ? { show: e.booking.show } : {}),
			...(title ? { title } : {})
		};
	}
	return out;
}

/** True if the link is a full http(s) URL (same rule as the API). */
export function isHttpUrl(raw: string | undefined): raw is string {
	if (!raw) return false;
	try {
		const u = new URL(raw);
		return (u.protocol === 'http:' || u.protocol === 'https:') && u.host !== '';
	} catch {
		return false;
	}
}

/** Files uploaded to the API ("/files/<id>"), same pattern as UploadPathPattern in Go. */
const UPLOAD_PATH = /^\/files\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export const isUploadPath = (raw: string | undefined): raw is string =>
	!!raw && UPLOAD_PATH.test(raw);

/** Browser URL for an image: uploaded files go through the /api proxy, links stay as they are. */
export function assetUrl(raw: string | undefined): string | undefined {
	if (isUploadPath(raw)) return `/api${raw}`;
	return isHttpUrl(raw) ? raw : undefined;
}

export type VideoEmbed = { kind: 'iframe'; src: string } | { kind: 'file'; src: string };

/**
 * People often paste the whole embed code (Panda Video only offers that): keeps just the
 * address of its <iframe>. Anything else is returned as typed.
 */
export function videoLink(raw: string): string {
	const src = /<iframe[^>]*\ssrc\s*=\s*["']([^"']+)["']/i.exec(raw)?.[1];
	return src ? src.replaceAll('&amp;', '&').replace(/^\/\//, 'https://') : raw;
}

/** Turns a YouTube/Vimeo/Panda Video link into an embeddable player URL, or accepts a video file. */
export function videoEmbed(raw: string | undefined): VideoEmbed | null {
	if (!isHttpUrl(raw)) return null;
	const u = new URL(raw);
	const host = u.hostname.toLowerCase().replace(/^(www|m)\./, '');
	const parts = u.pathname.split('/').filter(Boolean);
	let youTubeId: string | undefined;
	if (host === 'youtu.be') youTubeId = parts[0];
	else if (host === 'youtube.com' || host === 'youtube-nocookie.com') {
		youTubeId =
			parts[0] === 'watch'
				? (u.searchParams.get('v') ?? undefined)
				: ['embed', 'shorts', 'live'].includes(parts[0])
					? parts[1]
					: undefined;
	}
	if (youTubeId && /^[\w-]+$/.test(youTubeId))
		return { kind: 'iframe', src: `https://www.youtube-nocookie.com/embed/${youTubeId}` };

	if (host === 'vimeo.com' || host === 'player.vimeo.com') {
		const id = parts.find((p) => /^\d+$/.test(p));
		if (id) return { kind: 'iframe', src: `https://player.vimeo.com/video/${id}` };
	}
	// Each Panda Video account has its own player subdomain; the query also carries player options.
	if (/^player-vz-[a-z0-9-]+\.tv\.pandavideo\.com(\.br)?$/.test(host)) {
		const ok = parts.join('/') === 'embed' && /^[\w-]+$/.test(u.searchParams.get('v') ?? '');
		return ok ? { kind: 'iframe', src: `https://${u.host}/embed/${u.search}` } : null;
	}
	if (/\.(mp4|webm|ogg)$/i.test(u.pathname)) return { kind: 'file', src: u.href };
	return null;
}

// Messages produced by ValidateEnding, keyed by "ending.<field>".
const ENDING_ERROR_TEXT: Record<string, string> = {
	title: 'O título da tela final é longo demais.',
	message: 'A mensagem da tela final é longa demais.',
	image_url:
		'Imagem inválida: envie um arquivo ou use um endereço completo, começando com https://.',
	video_url:
		'Link do vídeo inválido: use um link do YouTube, Vimeo, Panda Video ou de um arquivo .mp4/.webm.',
	button: 'Preencha o texto e o link do botão (ou deixe os dois vazios).',
	button_url: 'Link do botão inválido: use um endereço completo, começando com https://.',
	button_label: 'O texto do botão é longo demais.',
	whatsapp_number: 'Informe um telefone com código do país para o botão do WhatsApp.',
	whatsapp_message: 'A mensagem do WhatsApp é longa demais.',
	whatsapp_label: 'O texto do botão do WhatsApp é longo demais.',
	redirect_url: 'Informe um endereço completo para o redirecionamento, começando com https://.',
	type: 'Tipo de tela final inválido.',
	effect: 'Efeito da tela final inválido.',
	'effect.kind': 'Esse efeito não existe.',
	'effect.emoji': 'Escolha o emoji da chuva (no máximo 16 caracteres).',
	'booking.show': 'Escolha quem vê a agenda: todos, mornos e quentes ou só quentes.',
	'booking.title': 'O título da agenda é longo demais (máximo 120 caracteres).',
	booking: 'A agenda só funciona em tela final do tipo mensagem.'
};

const NEEDS_SCORING_TEXT =
	'Esta agenda depende da pontuação do lead, que está desligada. Ligue em Aparência ou mostre a agenda para todos.';
const bookingScoringText = (path: string, message: string) =>
	path === 'booking.show' && message.includes('needs lead scoring')
		? NEEDS_SCORING_TEXT
		: undefined;

/** Splits API problems into ending ones (translated) and the rest. */
export function splitEndingProblems(details: string[]): { ending: string[]; other: string[] } {
	const ending: string[] = [];
	const other: string[] = [];
	for (const d of details) {
		const m = /^ending\.([a-z_.]+): (.*)$/.exec(d);
		if (m)
			ending.push(bookingScoringText(m[1], m[2]) ?? ENDING_ERROR_TEXT[m[1]] ?? `${m[1]}: ${m[2]}`);
		else other.push(d);
	}
	return { ending, other };
}

/** Translates the API problems of conditional ending `index` ("endings[0].condition...") for the user. */
export function variantEndingErrors(problems: string[], index: number): string[] {
	return problems
		.filter((problem) => problem.startsWith(`endings[${index}].`))
		.map((problem) => {
			const match = /^endings\[\d+\]\.(?:ending\.)?([^:]+): (.*)$/.exec(problem);
			if (!match) return problem;
			const [, path, message] = match;
			if (path.startsWith('condition')) {
				if (message === 'at least one rule is required')
					return 'Adicione ao menos uma regra à condição.';
				if (message.includes('a page, not a question'))
					return 'Escolha uma pergunta, não uma etapa.';
				if (message.includes('defined before this one')) return 'A pergunta da regra não existe.';
				if (message.includes('not supported for'))
					return 'O operador não combina com o tipo da pergunta.';
				if (message.includes('option values')) return 'Escolha uma opção válida da pergunta.';
				if (message.includes('non-empty string')) return 'Informe um texto para a regra.';
				if (message.includes('must be a number')) return 'Informe um número para a regra.';
				if (message.includes('date string')) return 'Informe uma data válida para a regra.';
				if (message.includes('must be true or false')) return 'Escolha marcada ou desmarcada.';
				if (message.includes('must be omitted')) return 'Remova o valor desta regra.';
				if (message.includes('must be "all" or "any"')) return 'Escolha como combinar as regras.';
				if (message.includes('lead scoring is off'))
					return 'A pontuação do lead está desligada. Ligue em Aparência ou troque esta regra.';
				if (message.includes('at most')) return 'A condição excede o limite de regras.';
				return 'Revise a condição desta tela.';
			}
			return (
				bookingScoringText(path, message) ??
				(
					{
						redirect_url: 'Informe um endereço completo para o redirecionamento.',
						button_url: 'Link do botão inválido.',
						button: 'Preencha o texto e o link do botão ou deixe ambos vazios.',
						whatsapp_number: 'Informe um telefone com código do país para o WhatsApp.',
						whatsapp_message: 'A mensagem do WhatsApp é longa demais.',
						whatsapp_label: 'O texto do botão do WhatsApp é longo demais.',
						image_url: 'Imagem inválida.',
						video_url: 'Link do vídeo inválido.',
						title: 'O título da tela final é longo demais.',
						message: 'A mensagem da tela final é longa demais.',
						effect: 'Efeito da tela final inválido.',
						'effect.kind': 'Esse efeito não existe.',
						'effect.emoji': 'Escolha o emoji da chuva (no máximo 16 caracteres).',
						'booking.show': 'Escolha quem vê a agenda: todos, mornos e quentes ou só quentes.',
						'booking.title': 'O título da agenda é longo demais (máximo 120 caracteres).',
						booking: 'A agenda só funciona em tela final do tipo mensagem.'
					} as Record<string, string>
				)[path] ??
				`${path}: ${message}`
			);
		});
}

/** WhatsApp link for an ending whose message already has its {id} values filled in. */
export function whatsappUrl(ending: Ending): string | undefined {
	const digits = ending.whatsapp_number?.replace(/\D/g, '');
	if (!digits || digits.length < 8 || digits.length > 15) return undefined;
	const message = ending.whatsapp_message?.trim();
	return `https://wa.me/${digits}${message ? `?text=${encodeURIComponent(message)}` : ''}`;
}
