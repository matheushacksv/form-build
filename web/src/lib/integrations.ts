import type { Field, FieldType } from './forms.ts';

export type IntegrationKind = 'webhook' | 'pipedrive';
export type Integration = {
	id: string;
	kind: IntegrationKind;
	enabled: boolean;
	config: Record<string, unknown>;
	api_token_set?: boolean;
	api_token_last4?: string;
};
export type Delivery = {
	id: string;
	status: 'pending' | 'success' | 'failed';
	attempts: number;
	last_error?: string | null;
	last_status?: number | null;
	next_attempt_at?: string | null;
	created_at: string;
};

/** Config value as text: strings and numbers only, anything else is ''. */
export function configText(v: unknown, fallback = ''): string {
	if (typeof v === 'string') return v;
	if (typeof v === 'number' && Number.isFinite(v)) return String(v);
	return fallback;
}

export function pipeTitle(template: string, values: Record<string, unknown>): string {
	return template.replace(/\{([^{}]+)\}/g, (_, key: string) => configText(values[key]));
}

export function maskToken(token: string): string {
	return token ? `••••${token.slice(-4)}` : '';
}

/** Translates delivery errors from the Go worker into pt-BR. Unknown text is returned as is. */
export function friendlyError(raw?: string | null): string {
	const msg = (raw ?? '').trim();
	if (!msg) return '';
	const lower = msg.toLowerCase();
	const http = /returned http (\d{3})/i.exec(msg)?.[1];
	if (/pipedrive/i.test(msg) && http) {
		if (http === '401' || http === '403') return `Token do Pipedrive inválido (${http})`;
		if (http === '429') return 'Limite de requisições do Pipedrive';
		return `O Pipedrive respondeu HTTP ${http}`;
	}
	if (lower.includes('blocked webhook address') || lower.includes('blocked address'))
		return 'Endereço bloqueado (rede interna)';
	if (lower.includes('context deadline exceeded') || lower.includes('timeout'))
		return 'Tempo esgotado';
	if (lower.startsWith('remote returned http') && http) return `O endereço respondeu HTTP ${http}`;
	if (lower.includes('response deleted') || lower.includes('resposta excluída'))
		return 'resposta excluída';
	return msg;
}

export const attemptsLabel = (n: number) => `${n} ${n === 1 ? 'tentativa' : 'tentativas'}`;

export const deliveryStatusLabel = (s: Delivery['status']) =>
	s === 'success' ? 'Enviado' : s === 'pending' ? 'Pendente' : 'Falhou';

const COMPATIBLE: Record<'name' | 'email' | 'phone', FieldType> = {
	name: 'short_text',
	email: 'email',
	phone: 'phone'
};

/** Mappable fields (no pages/hidden), with the compatible type first. */
export function mappableFields(fields: Field[], slot: keyof typeof COMPATIBLE): Field[] {
	const ok = fields.filter((f) => f.type !== 'page' && f.type !== 'hidden');
	const want = COMPATIBLE[slot];
	return [...ok.filter((f) => f.type === want), ...ok.filter((f) => f.type !== want)];
}

/** Appends {id} to a deal-title template, separated by a space. */
export function insertPlaceholder(title: string, id: string): string {
	const ph = `{${id}}`;
	return title && !/\s$/.test(title) ? `${title} ${ph}` : title + ph;
}
