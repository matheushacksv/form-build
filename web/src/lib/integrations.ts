import type { Field, FieldType } from './forms.ts';

export type IntegrationKind = 'webhook' | 'pipedrive';
export type Integration = {
	id: string;
	kind: IntegrationKind;
	enabled: boolean;
	config: Record<string, unknown>;
	api_token_set?: boolean;
	api_token_last4?: string;
	owner_next_user_id?: number | null;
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

// ---- Pipedrive field mapping & lead distribution ----

export type Mapping = { field_id: string; target: string };
export type OwnerMode = 'none' | 'single' | 'round_robin';
export type OwnerConfig = { mode: OwnerMode; user_ids: number[] };
export type PdOption = { id: number; label: string };
export type PdField = { key: string; name: string; field_type: string; options?: PdOption[] };
export type PdFields = { person: PdField[]; deal: PdField[]; organization: PdField[] };
export type PdUser = { id: number; name: string; email: string };
export type TargetGroup = 'person' | 'deal' | 'organization';

export const LEAD_SOURCES: { id: string; label: string }[] = [
	{ id: 'meta.utm_source', label: 'Origem (utm_source)' },
	{ id: 'meta.utm_medium', label: 'Mídia' },
	{ id: 'meta.utm_campaign', label: 'Campanha' },
	{ id: 'meta.utm_term', label: 'Termo' },
	{ id: 'meta.utm_content', label: 'Conteúdo' },
	{ id: 'meta.utm_id', label: 'ID da campanha' },
	{ id: 'meta.fbclid', label: 'fbclid' },
	{ id: 'meta.gclid', label: 'gclid' },
	{ id: 'meta.ttclid', label: 'ttclid' },
	{ id: 'meta.referrer', label: 'Página de referência' }
];

export const STANDARD_TARGETS: { group: TargetGroup; target: string; label: string }[] = [
	{ group: 'person', target: 'person.name', label: 'Nome (obrigatório)' },
	{ group: 'person', target: 'person.email', label: 'E-mail' },
	{ group: 'person', target: 'person.phone', label: 'Telefone' },
	{ group: 'organization', target: 'organization.name', label: 'Nome da empresa' },
	{ group: 'deal', target: 'deal.value', label: 'Valor' }
];

export const GROUP_LABEL: Record<TargetGroup, string> = {
	person: 'Pessoa',
	deal: 'Negócio',
	organization: 'Organização'
};

export const NAME_TARGET = 'person.name';

/** Form questions that can feed Pipedrive (hidden allowed, pages not). */
export const mappableQuestions = (fields: Field[]): Field[] =>
	fields.filter((f) => f.type !== 'page');

export function sourceLabel(fieldId: string, fields: Field[]): string {
	return (
		LEAD_SOURCES.find((s) => s.id === fieldId)?.label ??
		fields.find((f) => f.id === fieldId)?.label ??
		fieldId
	);
}

/** Human label for a target ("Pessoa · Nome"), using loaded custom fields when known. */
export function targetLabel(target: string, pd?: PdFields | null): string {
	const std = STANDARD_TARGETS.find((t) => t.target === target);
	if (std) return `${GROUP_LABEL[std.group]} · ${std.label.replace(' (obrigatório)', '')}`;
	const m = /^(person|deal|organization)\.custom:(.+)$/.exec(target);
	if (!m) return target;
	const group = m[1] as TargetGroup;
	const f = pd?.[group]?.find((x) => x.key === m[2]);
	return `${GROUP_LABEL[group]} · ${f?.name ?? 'Campo personalizado'}`;
}

/** Finds the Pipedrive custom field a target points to. */
export function targetField(target: string, pd?: PdFields | null): PdField | undefined {
	const m = /^(person|deal|organization)\.custom:(.+)$/.exec(target);
	return m ? pd?.[m[1] as TargetGroup]?.find((x) => x.key === m[2]) : undefined;
}

/** "opções: A, B, C" hint for option fields, '' otherwise. */
export function optionsHint(f?: PdField): string {
	return f?.options?.length ? `opções: ${f.options.map((o) => o.label).join(', ')}` : '';
}

/** True when a choice question has options and none match a Pipedrive option label. */
export function optionMismatch(field: Field | undefined, pd?: PdField): boolean {
	if (!field || !pd?.options?.length || !field.options?.length) return false;
	const labels = new Set(pd.options.map((o) => o.label.trim().toLowerCase()));
	return !field.options.some(
		(o) => labels.has(o.label.trim().toLowerCase()) || labels.has(o.value.trim().toLowerCase())
	);
}

/** Converts legacy name_field/email_field/phone_field into mappings. */
export function legacyToMappings(config: Record<string, unknown>): Mapping[] {
	const out: Mapping[] = [];
	for (const [key, target] of [
		['name_field', 'person.name'],
		['email_field', 'person.email'],
		['phone_field', 'person.phone']
	] as const) {
		const id = configText(config[key]);
		if (id) out.push({ field_id: id, target });
	}
	return out;
}

/** Mappings from config: new format when present, else converted legacy fields. */
export function configMappings(config: Record<string, unknown>): Mapping[] {
	if (Array.isArray(config.mappings)) {
		return (config.mappings as unknown[]).flatMap((m) => {
			const r = m as Partial<Mapping> | null;
			return r && typeof r.field_id === 'string' && typeof r.target === 'string'
				? [{ field_id: r.field_id, target: r.target }]
				: [];
		});
	}
	return legacyToMappings(config);
}

/** First-setup suggestions: email → E-mail, phone → Telefone, first short_text → Nome. */
export function suggestMappings(fields: Field[]): Mapping[] {
	const q = mappableQuestions(fields).filter((f) => f.type !== 'hidden');
	const out: Mapping[] = [];
	const name = q.find((f) => f.type === 'short_text');
	const email = q.find((f) => f.type === 'email');
	const phone = q.find((f) => f.type === 'phone');
	if (name) out.push({ field_id: name.id, target: 'person.name' });
	if (email) out.push({ field_id: email.id, target: 'person.email' });
	if (phone) out.push({ field_id: phone.id, target: 'person.phone' });
	return out;
}

/** Per-row errors (index → message) plus a general one for the missing name. */
export function validateMappings(
	rows: Mapping[],
	pd?: PdFields | null
): { rows: Record<number, string>; general: string } {
	const errs: Record<number, string> = {};
	const seen = new Map<string, number>();
	rows.forEach((r, i) => {
		if (!r.field_id && !r.target) return;
		if (!r.field_id) errs[i] = 'Escolha o campo do formulário.';
		else if (!r.target) errs[i] = 'Escolha o campo do Pipedrive.';
		else if (seen.has(r.target))
			errs[i] = `"${targetLabel(r.target, pd)}" já está sendo usado em outra linha.`;
		if (r.target && !seen.has(r.target)) seen.set(r.target, i);
	});
	const names = rows.filter((r) => r.target === NAME_TARGET && r.field_id).length;
	return {
		rows: errs,
		general: names === 0 ? 'Escolha qual resposta vai para o Nome da pessoa (obrigatório).' : ''
	};
}

export const mappingsValid = (rows: Mapping[], pd?: PdFields | null): boolean => {
	const v = validateMappings(rows, pd);
	return !v.general && !Object.keys(v.rows).length;
};

/** Drops fully empty rows before saving. */
export const cleanMappings = (rows: Mapping[]): Mapping[] =>
	rows
		.filter((r) => r.field_id && r.target)
		.map((r) => ({ field_id: r.field_id, target: r.target }));

/** Moves item at index by delta (±1); out-of-range returns a copy unchanged. */
export function moveItem<T>(list: T[], index: number, delta: number): T[] {
	const to = index + delta;
	const out = [...list];
	if (index < 0 || index >= list.length || to < 0 || to >= list.length) return out;
	[out[index], out[to]] = [out[to], out[index]];
	return out;
}

/** Toggles a user in the queue: appended at the end when added. */
export const toggleUser = (ids: number[], id: number): number[] =>
	ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id];

export function ownerFromConfig(config: Record<string, unknown>): OwnerConfig {
	const o = config.owner as { mode?: unknown; user_ids?: unknown } | undefined;
	const mode: OwnerMode = o?.mode === 'single' || o?.mode === 'round_robin' ? o.mode : 'none';
	const ids = Array.isArray(o?.user_ids)
		? (o.user_ids as unknown[]).filter((x): x is number => typeof x === 'number')
		: [];
	return { mode, user_ids: ids };
}

export function validateOwner(o: OwnerConfig): string {
	if (o.mode === 'single' && o.user_ids.length < 1) return 'Escolha o usuário responsável.';
	if (o.mode === 'round_robin' && o.user_ids.length < 2)
		return 'Escolha pelo menos 2 usuários para a fila.';
	return '';
}

/** Owner payload: single keeps only the first user; none sends none. */
export function ownerPayload(o: OwnerConfig): OwnerConfig {
	if (o.mode === 'none') return { mode: 'none', user_ids: [] };
	if (o.mode === 'single') return { mode: 'single', user_ids: o.user_ids.slice(0, 1) };
	return { mode: 'round_robin', user_ids: [...o.user_ids] };
}

/** Name of who gets the next lead, or '' when unknown. */
export function nextOwnerName(nextId: unknown, users: PdUser[]): string {
	return typeof nextId === 'number' ? (users.find((u) => u.id === nextId)?.name ?? '') : '';
}

/** Appends {id} to a deal-title template, separated by a space. */
export function insertPlaceholder(title: string, id: string): string {
	const ph = `{${id}}`;
	return title && !/\s$/.test(title) ? `${title} ${ph}` : title + ph;
}
