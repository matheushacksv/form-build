import { isQuestion, type Field, type FieldType } from './forms.ts';

export type IntegrationKind = 'webhook' | 'pipedrive' | 'meta';
export type Integration = {
	id: string;
	kind: IntegrationKind;
	enabled: boolean;
	config: Record<string, unknown>;
	account_connected?: boolean;
	owner_next_user_id?: number | null;
	owner_next_position?: number | null;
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
	if (lower.startsWith('meta returned http')) {
		const detail = msg.replace(/^meta returned http \d{3}:?\s*/i, '');
		if (/access token|oauth/i.test(detail)) return 'Token da Meta inválido ou expirado';
		return detail ? `A Meta recusou: ${detail}` : `A Meta respondeu HTTP ${http}`;
	}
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
	const ok = fields.filter((f) => isQuestion(f) && f.type !== 'hidden');
	const want = COMPATIBLE[slot];
	return [...ok.filter((f) => f.type === want), ...ok.filter((f) => f.type !== want)];
}

// ---- Pipedrive field mapping & lead distribution ----

export type Mapping = { field_id: string; target: string };
export type OwnerMode = 'none' | 'single' | 'round_robin';
export type OwnerConfig = { mode: OwnerMode; user_ids: number[]; weights?: number[] };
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
	{ id: 'meta.referrer', label: 'Página de referência' },
	{ id: 'score.points', label: 'Pontuação do lead' },
	{ id: 'score.level', label: 'Temperatura do lead (Quente, Morno, Frio)' }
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
export const mappableQuestions = (fields: Field[]): Field[] => fields.filter(isQuestion);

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
	const o = config.owner as { mode?: unknown; user_ids?: unknown; weights?: unknown } | undefined;
	const mode: OwnerMode = o?.mode === 'single' || o?.mode === 'round_robin' ? o.mode : 'none';
	const ids = Array.isArray(o?.user_ids)
		? (o.user_ids as unknown[]).filter((x): x is number => typeof x === 'number')
		: [];
	const w = o?.weights;
	if (
		mode === 'round_robin' &&
		Array.isArray(w) &&
		w.length === ids.length &&
		w.every((x) => typeof x === 'number')
	)
		return { mode, user_ids: ids, weights: w };
	return { mode, user_ids: ids };
}

/** Parses a percentage typed by the user ("37,5" or "37.5"); NaN when invalid. */
export function parsePercent(text: string): number {
	const t = text.trim().replace('%', '').replace(',', '.');
	return /^\d+(\.\d+)?$/.test(t) ? Number(t) : NaN;
}

/** Percentage as pt-BR text: 37.5 -> "37,5". */
export const formatPercent = (n: number): string =>
	String(Math.round(n * 100) / 100).replace('.', ',');

/** Equal split in cents of a percent; the last one absorbs the rounding (33.33, 33.33, 33.34). */
export function equalWeights(n: number): number[] {
	if (n <= 0) return [];
	const base = Math.floor(10000 / n) / 100;
	const out = Array<number>(n).fill(base);
	out[n - 1] = Math.round((100 - base * (n - 1)) * 100) / 100;
	return out;
}

export const weightsTotal = (weights: number[]): number =>
	Math.round(weights.reduce((a, b) => a + (Number.isFinite(b) ? b : 0), 0) * 100) / 100;

/** Error text for a list of percentages, or '' when valid (sum 100 within 0.01). */
export function validateWeights(weights: number[]): string {
	if (weights.some((w) => !Number.isFinite(w) || w <= 0))
		return 'Informe uma porcentagem maior que zero para cada usuário.';
	if (weights.some((w) => Math.abs(w * 100 - Math.round(w * 100)) > 1e-6))
		return 'Use no máximo 2 casas decimais.';
	if (Math.abs(weightsTotal(weights) - 100) > 0.01)
		return 'A soma das porcentagens precisa ser 100%.';
	return '';
}

/**
 * Smooth weighted round-robin (nginx), identical to the Go backend: weights are
 * scaled by 100, rounded and divided by their GCD; returns user indexes per slot.
 * Without (valid) weights it is an equal split.
 */
export function weightedCycle(weights: number[] | undefined, n: number): number[] {
	if (n <= 0) return [];
	let shares = Array<number>(n).fill(1);
	if (weights && weights.length === n) {
		const scaled = weights.map((w) => Math.round(w * 100));
		if (scaled.every((x) => x > 0)) shares = scaled;
	}
	const gcd = (a: number, b: number): number => (b ? gcd(b, a % b) : a);
	const g = shares.reduce(gcd, 0);
	shares = shares.map((x) => x / g);
	const total = shares.reduce((a, b) => a + b, 0);
	const current = Array<number>(n).fill(0);
	const cycle: number[] = [];
	for (let k = 0; k < total; k++) {
		let best = 0;
		for (let i = 0; i < n; i++) {
			current[i] += shares[i];
			if (current[i] > current[best]) best = i;
		}
		current[best] -= total;
		cycle.push(best);
	}
	return cycle;
}

/** How many leads each user gets in one full cycle. */
export function cycleCounts(cycle: number[], n: number): number[] {
	const out = Array<number>(n).fill(0);
	for (const i of cycle) out[i]++;
	return out;
}

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** "A cada 8 leads: Ana recebe 3, Bruno recebe 1 lead." */
export function cycleSummary(cycle: number[], names: string[]): string {
	if (!cycle.length) return '';
	const counts = cycleCounts(cycle, names.length);
	const parts = names.map((n, i) => `${n} recebe ${counts[i] === 1 ? '1 lead' : counts[i]}`);
	return `A cada ${plural(cycle.length, 'lead', 'leads')}: ${parts.join(', ')}.`;
}

/**
 * Names of the next `count` leads, starting at queue position `position`
 * (the backend's rr_cursor). Unknown position: start at the next user's first
 * slot in the cycle, or at 0.
 */
export function nextAssignments(
	cycle: number[],
	names: string[],
	position: number | null | undefined,
	nextIndex: number,
	count: number
): string[] {
	if (!cycle.length) return [];
	let start = 0;
	if (typeof position === 'number' && position >= 0) start = position % cycle.length;
	else if (nextIndex >= 0) start = Math.max(0, cycle.indexOf(nextIndex));
	return Array.from({ length: count }, (_, k) => names[cycle[(start + k) % cycle.length]]);
}

export function validateOwner(o: OwnerConfig): string {
	if (o.mode === 'single' && o.user_ids.length < 1) return 'Escolha o usuário responsável.';
	if (o.mode === 'round_robin' && o.user_ids.length < 2)
		return 'Escolha pelo menos 2 usuários para a fila.';
	if (o.mode === 'round_robin' && o.weights) {
		if (o.weights.length !== o.user_ids.length) return 'Confira as porcentagens.';
		return validateWeights(o.weights);
	}
	return '';
}

/** Owner payload: single keeps only the first user; weights only in porcentagens mode. */
export function ownerPayload(o: OwnerConfig): OwnerConfig {
	if (o.mode === 'none') return { mode: 'none', user_ids: [] };
	if (o.mode === 'single') return { mode: 'single', user_ids: o.user_ids.slice(0, 1) };
	const out: OwnerConfig = { mode: 'round_robin', user_ids: [...o.user_ids] };
	if (o.weights) out.weights = [...o.weights];
	return out;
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

export type PipedriveAccount = {
	connected: boolean;
	token_last4: string | null;
	company_name: string | null;
	user_name: string | null;
	updated_at: string | null;
};

/** Green status line for a connected Pipedrive account. */
export function accountStatusText(a: Pick<PipedriveAccount, 'company_name' | 'user_name'>): string {
	const company = a.company_name?.trim();
	const user = a.user_name?.trim();
	if (company && user) return `Conectado a ${company} como ${user}`;
	if (company) return `Conectado a ${company}`;
	if (user) return `Conectado como ${user}`;
	return 'Conectado';
}

export const tokenTail = (last4?: string | null) => (last4 ? `termina em ${last4}` : '');

/** Plain-language message for a failed connect/replace request. */
export function connectError(err: unknown): string {
	const msg = err instanceof Error ? err.message : '';
	if (msg === 'invalid_token') return 'Token inválido. Confira no Pipedrive e tente de novo.';
	return 'Não foi possível falar com o Pipedrive agora.';
}

/** True when an API error means the form owner has no Pipedrive connection. */
export function isNotConnectedError(err: unknown): boolean {
	return (
		err instanceof Error &&
		(err as { status?: number }).status === 409 &&
		err.message === 'pipedrive_not_connected'
	);
}

// ---- Meta Ads (Pixel + Conversions API) ----

/** Standard events a form can report, with plain pt-BR names. */
export const META_EVENTS: { value: string; label: string }[] = [
	{ value: 'Lead', label: 'Lead (cadastro de interessado)' },
	{ value: 'CompleteRegistration', label: 'Cadastro concluído' },
	{ value: 'SubmitApplication', label: 'Aplicação enviada' },
	{ value: 'Contact', label: 'Contato' },
	{ value: 'Schedule', label: 'Agendamento' }
];

/** Pixel IDs are numbers only (5 to 20 digits). */
export const validPixelId = (v: string) => /^[0-9]{5,20}$/.test(v.trim());
