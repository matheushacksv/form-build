// Types and helpers mirroring the Go API (app/internal/models/form.go).

import type { Theme, Welcome, Settings } from './design.ts';
import type { Ending, EndingVariant } from './ending.ts';

export type FieldType =
	| 'short_text'
	| 'long_text'
	| 'email'
	/** Answer in E.164: "+5511999998888". */
	| 'phone'
	| 'number'
	| 'date'
	| 'single_choice'
	| 'multiple_choice'
	| 'checkbox'
	/** Never shown: filled from the public page URL (?<id>=value). */
	| 'hidden'
	/** Not a question: starts a new page (step). See FieldPage in the Go models. */
	| 'page';

export type Operator =
	| 'equals'
	| 'not_equals'
	| 'contains'
	| 'not_contains'
	| 'greater_than'
	| 'less_than'
	| 'is_empty'
	| 'is_not_empty';

export type RuleValue = string | number | boolean;

export interface Option {
	value: string;
	label: string;
}

export interface Rule {
	field: string;
	operator: Operator;
	value?: RuleValue;
}

export interface Condition {
	logic: 'all' | 'any';
	rules: Rule[];
}

export interface Field {
	id: string;
	type: FieldType;
	label: string;
	description?: string;
	placeholder?: string;
	required: boolean;
	options?: Option[];
	min_length?: number;
	max_length?: number;
	min?: number;
	max?: number;
	/** Phone only: ISO code preselected in the country picker (e.g. "BR"). */
	default_country?: string;
	condition?: Condition;
}

export type FormStatus = 'draft' | 'published' | 'closed';

export interface Form {
	id: string;
	owner_id: string | null;
	company_id: string;
	title: string;
	description: string;
	fields: Field[];
	ending: Ending;
	theme: Theme;
	welcome: Welcome;
	settings: Settings;
	endings: EndingVariant[];
	status: FormStatus;
	published_at: string | null;
	/** Latest published version; null if never published. */
	published_version: number | null;
	/** Working copy differs from the published version. */
	has_unpublished_changes: boolean;
	/** What must be fixed before publishing; drafts may be saved with problems. */
	problems: string[];
	created_at: string;
	updated_at: string;
}

/** Immutable snapshot created on each publish. */
export interface FormVersion {
	form_id: string;
	version: number;
	title: string;
	description: string;
	fields: Field[];
	ending: Ending;
	theme: Theme;
	welcome: Welcome;
	settings: Settings;
	endings: EndingVariant[];
	published_at: string;
	response_count: number;
}

export interface FormSummary {
	created_by: string;
	id: string;
	title: string;
	description: string;
	field_count: number;
	response_count: number;
	status: FormStatus;
	created_at: string;
	updated_at: string;
}

export const FIELD_TYPES: { type: FieldType; label: string }[] = [
	{ type: 'short_text', label: 'Texto curto' },
	{ type: 'long_text', label: 'Texto longo' },
	{ type: 'email', label: 'Email' },
	{ type: 'phone', label: 'Telefone' },
	{ type: 'number', label: 'Número' },
	{ type: 'date', label: 'Data' },
	{ type: 'single_choice', label: 'Escolha única' },
	{ type: 'multiple_choice', label: 'Múltipla escolha' },
	{ type: 'checkbox', label: 'Caixa de seleção' },
	{ type: 'hidden', label: 'Campo oculto' }
];

export const typeLabel = (t: FieldType) =>
	t === 'page' ? 'Etapa' : (FIELD_TYPES.find((f) => f.type === t)?.label ?? t);

export const isPage = (f: Pick<Field, 'type'>) => f.type === 'page';

export const STATUS_LABEL: Record<FormStatus, string> = {
	draft: 'Rascunho',
	published: 'Publicado',
	closed: 'Encerrado'
};

/** Same table as operatorsByType in app/internal/models/form_validate.go. */
export const OPERATORS_BY_TYPE: Record<FieldType, Operator[]> = {
	short_text: ['equals', 'not_equals', 'contains', 'not_contains', 'is_empty', 'is_not_empty'],
	long_text: ['equals', 'not_equals', 'contains', 'not_contains', 'is_empty', 'is_not_empty'],
	email: ['equals', 'not_equals', 'contains', 'not_contains', 'is_empty', 'is_not_empty'],
	phone: ['equals', 'not_equals', 'contains', 'not_contains', 'is_empty', 'is_not_empty'],
	number: ['equals', 'not_equals', 'greater_than', 'less_than', 'is_empty', 'is_not_empty'],
	date: ['equals', 'not_equals', 'greater_than', 'less_than', 'is_empty', 'is_not_empty'],
	single_choice: ['equals', 'not_equals', 'is_empty', 'is_not_empty'],
	multiple_choice: ['contains', 'not_contains', 'is_empty', 'is_not_empty'],
	checkbox: ['equals', 'not_equals'],
	hidden: ['equals', 'not_equals', 'contains', 'not_contains', 'is_empty', 'is_not_empty'],
	page: []
};

export function operatorLabel(op: Operator, type: FieldType): string {
	if (type === 'date' && op === 'greater_than') return 'é depois de';
	if (type === 'date' && op === 'less_than') return 'é antes de';
	if (type === 'multiple_choice' && op === 'contains') return 'inclui';
	if (type === 'multiple_choice' && op === 'not_contains') return 'não inclui';
	return {
		equals: 'é igual a',
		not_equals: 'é diferente de',
		contains: 'contém',
		not_contains: 'não contém',
		greater_than: 'é maior que',
		less_than: 'é menor que',
		is_empty: 'está vazio',
		is_not_empty: 'está preenchido'
	}[op];
}

export const isChoice = (t: FieldType) => t === 'single_choice' || t === 'multiple_choice';
export const isText = (t: FieldType) => t === 'short_text' || t === 'long_text' || t === 'email';
export const needsValue = (op: Operator) => op !== 'is_empty' && op !== 'is_not_empty';

/** Default rule value for a target field, so a new rule is valid right away. */
export function defaultRuleValue(target: Field): RuleValue {
	switch (target.type) {
		case 'number':
			return 0;
		case 'checkbox':
			return true;
		case 'date':
			return new Date().toISOString().slice(0, 10);
		case 'single_choice':
		case 'multiple_choice':
			return target.options?.[0]?.value ?? '';
		default:
			return '';
	}
}

// ---------- ids ----------

const ID_MAX = 64;

/** Turns a label into a valid field id: ^[a-z][a-z0-9_]{0,63}$ */
export function slugify(label: string): string {
	let s = label
		.normalize('NFD')
		.replace(/[̀-ͯ]/g, '')
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '_')
		.replace(/^_+|_+$/g, '');
	if (!/^[a-z]/.test(s)) s = 'campo_' + s;
	return s.replace(/_+$/, '').slice(0, ID_MAX);
}

/** Appends _2, _3… until the id is not in `taken`. */
export function uniqueId(base: string, taken: Set<string>): string {
	if (!taken.has(base)) return base;
	for (let n = 2; ; n++) {
		const suffix = `_${n}`;
		const id = base.slice(0, ID_MAX - suffix.length) + suffix;
		if (!taken.has(id)) return id;
	}
}

export function randomKey(prefix = ''): string {
	return prefix + Math.random().toString(36).slice(2, 8);
}

// ---------- serialization ----------

const isNum = (v: unknown): v is number => typeof v === 'number' && Number.isFinite(v);

/** Builds the API payload: drops editor-only props, empty strings and settings that do not apply to the type. */
export function cleanField(f: Field): Field {
	const out: Field = {
		id: f.id,
		type: f.type,
		label: f.label.trim(),
		required: f.type === 'page' || f.type === 'hidden' ? false : f.required
	};
	if (f.type !== 'hidden' && f.description?.trim()) out.description = f.description.trim();
	if (f.placeholder?.trim() && (isText(f.type) || f.type === 'number'))
		out.placeholder = f.placeholder.trim();
	if (isChoice(f.type))
		out.options = (f.options ?? []).map((o) => ({ value: o.value, label: o.label.trim() }));
	if (isText(f.type)) {
		if (isNum(f.min_length)) out.min_length = f.min_length;
		if (isNum(f.max_length)) out.max_length = f.max_length;
	}
	if (f.type === 'phone' && f.default_country) out.default_country = f.default_country;
	if (f.type === 'number') {
		if (isNum(f.min)) out.min = f.min;
		if (isNum(f.max)) out.max = f.max;
	}
	if (f.type !== 'hidden' && f.condition && f.condition.rules.length > 0) {
		out.condition = {
			logic: f.condition.logic,
			rules: f.condition.rules.map((r) =>
				needsValue(r.operator)
					? { field: r.field, operator: r.operator, value: r.value }
					: { field: r.field, operator: r.operator }
			)
		};
	}
	return out;
}

// Messages produced by ValidateFields in app/internal/models/form_validate.go.
const FIELD_ERROR_TEXT: [RegExp, RegExp, (m: RegExpExecArray, p: RegExpExecArray) => string][] = [
	[
		/^id$/,
		/must match/,
		() => 'Identificador inválido: use letras minúsculas, números e _, começando com letra.'
	],
	[
		/^id$/,
		/duplicate id "(.*)"/,
		(m) => `O identificador "${m[1]}" já é usado por outra pergunta.`
	],
	[/^label$/, /is required/, () => 'Escreva o texto da pergunta.'],
	[/^type$/, /unknown type/, () => 'Tipo de pergunta inválido.'],
	[/^default_country$/, /./, () => 'País padrão inválido.'],
	[/^options$/, /at least one/, () => 'Adicione ao menos uma opção.'],
	[/^options$/, /at most (\d+)/, (m) => `Use no máximo ${m[1]} opções.`],
	[
		/^options\[(\d+)\]\.label$/,
		/is required/,
		(_, p) => `A opção ${Number(p[1]) + 1} está sem texto.`
	],
	[
		/^options\[(\d+)\]\.value$/,
		/./,
		(_, p) => `A opção ${Number(p[1]) + 1} tem um valor inválido ou repetido.`
	],
	[
		/^$/,
		/page has no questions/,
		() => 'Esta etapa não tem perguntas. Adicione perguntas depois dela ou remova a etapa.'
	],
	[/^$/, /a hidden field only accepts/, () => 'Campos ocultos aceitam só identificador e nome.'],
	[/^$/, /a page only accepts/, () => 'Etapas aceitam só título, descrição e condição.'],
	[
		/^condition\.rules\[(\d+)\]\.field$/,
		/is a page/,
		(_, p) => `Regra ${Number(p[1]) + 1}: escolha uma pergunta, não uma etapa.`
	],
	[/^$/, /min_length must be <= max_length/, () => 'O mínimo de caracteres é maior que o máximo.'],
	[/^$/, /min must be <= max/, () => 'O valor mínimo é maior que o máximo.'],
	[/^(min|max)_length$/, /./, () => 'Limite de caracteres inválido.'],
	[/^condition\.rules$/, /at least one/, () => 'A condição precisa de ao menos uma regra.'],
	[
		/^condition\.rules\[(\d+)\]\.field$/,
		/defined before/,
		(_, p) => `Regra ${Number(p[1]) + 1}: a pergunta usada precisa vir antes desta.`
	],
	[
		/^condition\.rules\[(\d+)\]\.operator$/,
		/./,
		(_, p) => `Regra ${Number(p[1]) + 1}: o operador não combina com o tipo da pergunta usada.`
	],
	[
		/^condition\.rules\[(\d+)\]\.value$/,
		/option values/,
		(_, p) => `Regra ${Number(p[1]) + 1}: escolha uma das opções da pergunta usada.`
	],
	[
		/^condition\.rules\[(\d+)\]\.value$/,
		/./,
		(_, p) => `Regra ${Number(p[1]) + 1}: valor inválido para o tipo da pergunta usada.`
	]
];

/** Translates a field validation message from the API; unknown ones are kept as is. */
export function humanizeFieldError(path: string, message: string): string {
	for (const [pathRe, msgRe, text] of FIELD_ERROR_TEXT) {
		const p = pathRe.exec(path);
		const m = msgRe.exec(message);
		if (p && m) return text(m, p);
	}
	return path ? `${path}: ${message}` : message;
}

/** Groups API validation details ("fields[2].label: is required") by field index. */
export function groupFieldErrors(details: string[]): {
	byField: Map<number, string[]>;
	other: string[];
} {
	const byField = new Map<number, string[]>();
	const other: string[] = [];
	for (const d of details) {
		const m = /^fields\[(\d+)\]\.?([^:]*): (.*)$/.exec(d);
		if (!m) {
			other.push(d);
			continue;
		}
		const i = Number(m[1]);
		const msg = humanizeFieldError(m[2], m[3]);
		byField.set(i, [...(byField.get(i) ?? []), msg]);
	}
	return { byField, other };
}

// ---------- editor state ----------

/** Field plus editor-only state. cleanField() drops the extra props before saving. */
export type EditorField = Field & {
	/** Stable key for {#each}; ids can change while editing. */
	_key: string;
	/** When true the id follows the label (new fields until the id is edited by hand). */
	_autoId: boolean;
};

export function toEditorField(f: Field, autoId = false): EditorField {
	return { ...structuredClone(f), _key: randomKey('k'), _autoId: autoId };
}

export function newOption(n: number): Option {
	return { value: randomKey('op_'), label: `Opção ${n}` };
}

/** One-line description of a condition, e.g. "Tem pet? é igual a Sim e Idade é maior que 18". */
export function conditionSummary(cond: Condition | undefined, fields: Field[]): string {
	if (!cond || cond.rules.length === 0) return '';
	const parts = cond.rules.map((r) => {
		const target = fields.find((f) => f.id === r.field);
		if (!target) return `(pergunta removida)`;
		const op = operatorLabel(r.operator, target.type);
		if (!needsValue(r.operator)) return `${target.label} ${op}`;
		let value: string;
		if (typeof r.value === 'boolean') value = r.value ? 'marcada' : 'desmarcada';
		else if (isChoice(target.type))
			value = target.options?.find((o) => o.value === r.value)?.label ?? String(r.value);
		else value = String(r.value ?? '');
		return `${target.label} ${op} ${value}`;
	});
	return parts.join(cond.logic === 'all' ? ' e ' : ' ou ');
}
