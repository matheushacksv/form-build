import type { Variant } from './experiment.ts';
import { isEmptyAnswer, visibleFieldIds, type Answer, type Answers } from './conditions.ts';
import type { Theme, Welcome, Settings } from './design.ts';
import type { Ending, EndingVariant } from './ending.ts';
import type { ResponseBooking } from './booking.ts';
import type { Score } from './score.ts';
import type { Field } from './forms.ts';
import { formatPhone, phoneError } from './phone.ts';
import { META_KEYS, type Meta } from './tracking.ts';

export interface PublicForm {
	id: string;
	version: number;
	title: string;
	description: string;
	fields: Field[];
	ending: Ending;
	theme: Theme;
	welcome: Welcome;
	settings: Settings;
	endings: EndingVariant[];
	/** Set when the form has an active Meta Ads integration. */
	meta_pixel_id?: string;
	/** Event both the Pixel and the Conversions API send (default Lead). */
	meta_event_name?: string;
	/** Set while an A/B test runs: which version this visitor got. */
	experiment?: { id: string; variant: Variant };
}

export interface FormResponse {
	id: string;
	form_id: string;
	version: number;
	answers: Record<string, Answer>;
	submitted_at: string;
	meta?: Meta;
	/** Missing when the form had no scoring. */
	score?: Score;
	/** Meeting picked on the ending screen. */
	booking?: ResponseBooking;
	/** Status of each integration (webhook, Pipedrive, Meta) for this response. */
	deliveries?: ResponseDelivery[];
}

export interface ResponseDelivery {
	id: string;
	integration_id: string;
	kind: 'webhook' | 'pipedrive' | 'meta';
	status: 'pending' | 'success' | 'failed';
	attempts: number;
	last_error?: string | null;
	next_attempt_at?: string | null;
}

export const INTEGRATION_LABELS: Record<ResponseDelivery['kind'], string> = {
	webhook: 'Webhook',
	pipedrive: 'Pipedrive',
	meta: 'Meta Ads'
};

export const META_LABELS: Record<(typeof META_KEYS)[number], string> = {
	utm_source: 'Origem',
	utm_medium: 'Mídia',
	utm_campaign: 'Campanha',
	utm_term: 'Termo',
	utm_content: 'Conteúdo',
	utm_id: 'ID da campanha',
	fbclid: 'Facebook (fbclid)',
	gclid: 'Google (gclid)',
	ttclid: 'TikTok (ttclid)',
	referrer: 'Página de referência'
};

/** Meta keys present in at least one response, in canonical order. */
export function metaColumns(responses: FormResponse[]): (typeof META_KEYS)[number][] {
	return META_KEYS.filter((k) => responses.some((r) => r.meta?.[k]));
}

/** Captured (key, label, value) triples of one response, in canonical order. */
export function metaEntries(r: FormResponse) {
	return META_KEYS.filter((k) => r.meta?.[k]).map((k) => ({
		key: k,
		label: META_LABELS[k],
		value: r.meta![k]!
	}));
}

/** Answers to send: only visible, non-empty ones (the API drops hidden answers anyway). */
export function buildSubmission(fields: Field[], answers: Answers): Answers {
	const visible = visibleFieldIds(fields, answers);
	const out: Answers = {};
	for (const f of fields) {
		if (visible.has(f.id) && !isEmptyAnswer(answers[f.id])) out[f.id] = answers[f.id];
	}
	return out;
}

// Something@domain.tld without spaces. The API (net/mail) has the final say.
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/**
 * Client-side checks for visible fields (required answers, email and phone format), so
 * the user gets instant feedback before the API validates the submission.
 */
export function clientErrors(fields: Field[], answers: Answers): Record<string, string> {
	const visible = visibleFieldIds(fields, answers);
	const errors: Record<string, string> = {};
	for (const f of fields) {
		if (!visible.has(f.id) || f.type === 'hidden') continue;
		const value = answers[f.id];
		if (isEmptyAnswer(value)) {
			if (f.required)
				errors[f.id] =
					f.type === 'checkbox'
						? 'Marque esta opção para continuar.'
						: 'Esta pergunta é obrigatória.';
		} else if (f.type === 'email' && !EMAIL_PATTERN.test(String(value).trim())) {
			errors[f.id] = 'Informe um email válido, como nome@exemplo.com.';
		} else if (f.type === 'phone') {
			const msg = phoneError(String(value));
			if (msg) errors[f.id] = msg;
		}
	}
	return errors;
}

// Messages produced by ValidateAnswers in app/internal/models/answers.go.
const ANSWER_ERROR_TEXT: [RegExp, (m: RegExpExecArray) => string][] = [
	[/^is required$/, () => 'Esta pergunta é obrigatória.'],
	[/^must be >= (.+)$/, (m) => `Informe um valor maior ou igual a ${m[1]}.`],
	[/^must be <= (.+)$/, (m) => `Informe um valor menor ou igual a ${m[1]}.`],
	[/^must be at least (\d+) characters$/, (m) => `Use pelo menos ${m[1]} caracteres.`],
	[/^must be at most (\d+) characters$/, (m) => `Use no máximo ${m[1]} caracteres.`],
	[/^has invalid value$/, () => 'Resposta inválida.']
];

/** Groups API details ("answers.<id>: <message>") by field id, translated. */
export function answerErrors(details: string[]): {
	byField: Record<string, string>;
	other: string[];
} {
	const byField: Record<string, string> = {};
	const other: string[] = [];
	for (const d of details) {
		const m = /^answers\.([^:]+): (.*)$/.exec(d);
		if (!m) {
			other.push(d);
			continue;
		}
		const [, id, msg] = m;
		const rule = ANSWER_ERROR_TEXT.map(([re, text]) => [re.exec(msg), text] as const).find(
			([x]) => x
		);
		byField[id] = rule ? rule[1](rule[0]!) : msg;
	}
	return { byField, other };
}

/** Human-readable answer for the responses table (option labels instead of values). */
export function formatAnswer(field: Field, value: Answer): string {
	if (isEmptyAnswer(value)) return field.type === 'checkbox' && value === false ? 'Não' : '';
	const optionLabel = (v: string) => field.options?.find((o) => o.value === v)?.label ?? v;
	switch (field.type) {
		case 'checkbox':
			return value === true ? 'Sim' : 'Não';
		case 'single_choice':
			return optionLabel(String(value));
		case 'multiple_choice':
			return Array.isArray(value) ? value.map(optionLabel).join(', ') : String(value);
		case 'date': {
			const [y, mo, d] = String(value).split('-');
			return d ? `${d}/${mo}/${y}` : String(value);
		}
		case 'phone':
			return formatPhone(String(value));
		default:
			return String(value);
	}
}
