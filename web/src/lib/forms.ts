// Types and helpers mirroring the Go API (app/internal/models/form.go).

import { blockLabel, cleanBlock, isBlock, type Block } from './blocks.ts';
import { cleanEffect, type Effect } from './effects.ts';
import { MAX_POINTS, SCORE_FIELD, SCORE_QUESTION } from './score.ts';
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
	| 'page'
	/** Not a question: content shown between questions (Field.block). */
	| 'block';

/** How a number question is answered; missing means typing it. */
export type NumberDisplay = 'stars' | 'nps' | 'faces' | 'slider';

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
	/** Picture of the choice card: http(s) link or "/files/<id>". Wins over the icon. */
	image_url?: string;
	/** An emoji shown before the label. */
	icon?: string;
	/** Plays when the option is picked. */
	effect?: Effect;
	/** single_choice only: short message shown after picking it, before moving on (max 80). */
	reaction?: string;
	/** Added to the lead score when picked (Settings.scoring). */
	points?: number;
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
	/** Number only; min and max are required with it. */
	display?: NumberDisplay;
	/** Slider only: distance between values (missing means 1). */
	step?: number;
	/** Slider only: text around the value, e.g. "R$ " and " mil". */
	prefix?: string;
	suffix?: string;
	/** Phone only: ISO code preselected in the country picker (e.g. "BR"). */
	default_country?: string;
	condition?: Condition;
	/** Type 'block' only. */
	block?: Block;
	/** Type 'page' only: plays when the stage opens. */
	effect?: Effect;
}

export type FormStatus = 'draft' | 'published' | 'closed';

export interface Form {
	id: string;
	owner_id: string | null;
	company_id: string;
	/** Set on the hidden form that holds version B of an A/B test: the form under test. */
	variant_of?: string | null;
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
	/** It was version B of an A/B test. */
	variant_b?: boolean;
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
	t === 'page'
		? 'Etapa'
		: t === 'block'
			? 'Conteúdo'
			: (FIELD_TYPES.find((f) => f.type === t)?.label ?? t);

export const isPage = (f: Pick<Field, 'type'>) => f.type === 'page';

/** Has an answer: everything but page markers and content blocks (hidden fields included). */
export const isQuestion = (f: Pick<Field, 'type'>) => !isPage(f) && !isBlock(f);

/** Text that names a field in the editor and the funnel; '' for an untitled question. */
export function fieldTitle(f: Field): string {
	if (!f.block) return f.label.trim();
	const b = f.block;
	return b.title?.trim() || b.author?.trim() || b.items?.[0]?.title.trim() || blockLabel(b.kind);
}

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
	page: [],
	block: []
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

function cleanCondition(c: Condition | undefined): { condition?: Condition } {
	if (!c || c.rules.length === 0) return {};
	return {
		condition: {
			logic: c.logic,
			rules: c.rules.map((r) =>
				needsValue(r.operator)
					? { field: r.field, operator: r.operator, value: r.value }
					: { field: r.field, operator: r.operator }
			)
		}
	};
}

/** Builds the API payload: drops editor-only props, empty strings and settings that do not apply to the type. */
export function cleanField(f: Field): Field {
	if (f.type === 'block')
		return {
			id: f.id,
			type: f.type,
			label: '',
			required: false,
			...(f.block ? { block: cleanBlock(f.block) } : {}),
			...cleanCondition(f.condition)
		};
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
		out.options = (f.options ?? []).map((o) => ({
			value: o.value,
			label: o.label.trim(),
			...(o.image_url?.trim() ? { image_url: o.image_url.trim() } : {}),
			...(o.icon?.trim() ? { icon: o.icon.trim() } : {}),
			...(cleanEffect(o.effect) ? { effect: cleanEffect(o.effect) } : {}),
			...(f.type === 'single_choice' && o.reaction?.trim() ? { reaction: o.reaction.trim() } : {}),
			...(Number.isInteger(o.points) && o.points ? { points: o.points } : {})
		}));
	if (isText(f.type)) {
		if (isNum(f.min_length)) out.min_length = f.min_length;
		if (isNum(f.max_length)) out.max_length = f.max_length;
	}
	if (f.type === 'page' && cleanEffect(f.effect)) out.effect = cleanEffect(f.effect);
	if (f.type === 'phone' && f.default_country) out.default_country = f.default_country;
	if (f.type === 'number') {
		if (isNum(f.min)) out.min = f.min;
		if (isNum(f.max)) out.max = f.max;
		if (f.display) out.display = f.display;
		if (f.display === 'slider') {
			if (isNum(f.step)) out.step = f.step;
			// Not trimmed: the space in "R$ " is part of the text.
			if (f.prefix?.trim()) out.prefix = f.prefix;
			if (f.suffix?.trim()) out.suffix = f.suffix;
		}
	}
	if (f.type !== 'hidden') Object.assign(out, cleanCondition(f.condition));
	return out;
}

const BLOCK_PROP_NAME: Record<string, string> = {
	title: 'título',
	text: 'texto',
	author: 'nome de quem falou',
	author_role: 'cargo ou cidade',
	image_url: 'imagem',
	video_url: 'link do vídeo',
	items: 'itens',
	prefix: 'texto antes do número',
	suffix: 'texto depois do número'
};

const where = (i: string | undefined) =>
	i === undefined ? 'Efeito: ' : `Opção ${Number(i) + 1}: `;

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
		() => 'Esta etapa não tem perguntas nem conteúdos. Adicione algo depois dela ou remova a etapa.'
	],
	[/^$/, /a hidden field only accepts/, () => 'Campos ocultos aceitam só identificador e nome.'],
	[/^$/, /a page only accepts/, () => 'Etapas aceitam só título, descrição e condição.'],
	[
		/^condition\.rules\[(\d+)\]\.field$/,
		/is a page/,
		(_, p) => `Regra ${Number(p[1]) + 1}: escolha uma pergunta, não uma etapa.`
	],
	[
		/^condition\.rules\[(\d+)\]\.field$/,
		/is a block/,
		(_, p) => `Regra ${Number(p[1]) + 1}: escolha uma pergunta, não um conteúdo.`
	],
	[
		/^(?:options\[(\d+)\]\.)?effect\.emoji$/,
		/is required/,
		(_, p) => `${where(p[1])}escolha o emoji da chuva.`
	],
	[
		/^(?:options\[(\d+)\]\.)?effect\.emoji$/,
		/at most (\d+)/,
		(m, p) => `${where(p[1])}o emoji aceita no máximo ${m[1]} caracteres.`
	],
	[
		/^(?:options\[(\d+)\]\.)?effect(?:\.kind)?$/,
		/./,
		(_, p) => `${where(p[1])}esse efeito não existe.`
	],
	[
		/^options\[(\d+)\]\.reaction$/,
		/./,
		(_, p) => `Opção ${Number(p[1]) + 1}: a mensagem ao escolher aceita no máximo 80 caracteres.`
	],
	[/^block\.calc$/, /is required/, () => 'Escolha a pergunta que começa a conta.'],
	[
		/^block\.calc\.field$/,
		/./,
		() => 'A conta precisa começar em uma pergunta de número que venha antes desta.'
	],
	[/^block\.calc\.steps$/, /at most (\d+)/, (m) => `Use no máximo ${m[1]} contas.`],
	[
		/^block\.calc\.steps\[(\d+)\]$/,
		/needs a value or a question/,
		(_, p) => `Conta ${Number(p[1]) + 1}: informe um número ou escolha uma pergunta.`
	],
	[
		/^block\.calc\.steps\[(\d+)\]\.op$/,
		/./,
		(_, p) => `Conta ${Number(p[1]) + 1}: escolha o tipo de conta.`
	],
	[
		/^block\.calc\.steps\[(\d+)\]\.field$/,
		/./,
		(_, p) => `Conta ${Number(p[1]) + 1}: a pergunta precisa ser de número e vir antes desta.`
	],
	[
		/^block\.calc\.steps\[(\d+)\]\.value$/,
		/must not be zero/,
		(_, p) => `Conta ${Number(p[1]) + 1}: não dá para dividir por zero.`
	],
	[
		/^block\.calc\.steps\[(\d+)\]\.value$/,
		/./,
		(_, p) => `Conta ${Number(p[1]) + 1}: o número é inválido.`
	],
	[/^block\.play$/, /./, () => 'Escolha como revelar o brinde: raspadinha ou roleta.'],
	[
		/^block\.(prefix|suffix)$/,
		/at most (\d+)/,
		(m, p) =>
			`O texto ${p[1] === 'prefix' ? 'antes' : 'depois'} do número aceita no máximo ${m[1]} caracteres.`
	],
	[/^block$/, /./, () => 'Este conteúdo está incompleto: escolha o tipo e preencha.'],
	[/^block\.items$/, /is required/, () => 'Adicione ao menos um item.'],
	[/^block\.items$/, /at most (\d+)/, (m) => `Use no máximo ${m[1]} itens.`],
	[
		/^block\.items\[(\d+)\]\.(title|text)$/,
		/is required/,
		(_, p) =>
			`Item ${Number(p[1]) + 1}: falta preencher o ${p[2] === 'title' ? 'título' : 'texto'}.`
	],
	[
		/^block\.items\[(\d+)\]\.(title|text)$/,
		/at most (\d+)/,
		(m, p) =>
			`Item ${Number(p[1]) + 1}: o ${p[2] === 'title' ? 'título' : 'texto'} aceita no máximo ${m[1]} caracteres.`
	],
	[/^block\.image_url$/, /is required/, () => 'Envie uma imagem ou cole o link de um vídeo.'],
	[
		/^block\.image_url$/,
		/./,
		() => 'A imagem precisa de um endereço completo, começando com https://.'
	],
	[
		/^block\.video_url$/,
		/is required/,
		() => 'Cole o link do vídeo (YouTube, Vimeo, Panda Video ou arquivo .mp4/.webm).'
	],
	[
		/^block\.video_url$/,
		/./,
		() => 'Use um link do YouTube, Vimeo, Panda Video ou de um arquivo .mp4/.webm.'
	],
	[/^block\.(\w+)$/, /is required/, (_, p) => `Falta preencher: ${BLOCK_PROP_NAME[p[1]] ?? p[1]}.`],
	[
		/^block\.(\w+)$/,
		/at most (\d+) characters/,
		(m, p) => `Em ${BLOCK_PROP_NAME[p[1]] ?? p[1]}, use no máximo ${m[1]} caracteres.`
	],
	[/^block\.stars$/, /between/, () => 'As estrelas vão de 1 a 5.'],
	[/^block\.seconds$/, /between/, () => 'A duração vai de 2 a 10 segundos.'],
	[/^display$/, /needs min and max/, () => 'Defina o valor mínimo e o máximo para este formato.'],
	[/^display$/, /./, () => 'Formato de resposta inválido.'],
	[/^step$/, /at most/, () => 'A régua tem posições demais: aumente o "de quanto em quanto".'],
	[/^step$/, /./, () => 'O passo da régua é inválido: use um número maior que zero.'],
	[/^(prefix|suffix)$/, /./, () => 'O texto antes ou depois do valor é inválido ou longo demais.'],
	[
		/^options\[(\d+)\]\.image_url$/,
		/./,
		(_, p) =>
			`Opção ${Number(p[1]) + 1}: a imagem precisa de um endereço completo, começando com https://.`
	],
	[
		/^options\[(\d+)\]\.points$/,
		/./,
		(_, p) =>
			`Opção ${Number(p[1]) + 1}: a pontuação deve ser um número inteiro de -${MAX_POINTS} a ${MAX_POINTS}.`
	],
	[
		/^options\[(\d+)\]\.icon$/,
		/./,
		(_, p) => `Opção ${Number(p[1]) + 1}: o ícone aceita no máximo 16 caracteres.`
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
		const target =
			fields.find((f) => f.id === r.field) ??
			(r.field === SCORE_FIELD ? SCORE_QUESTION : undefined);
		if (!target) return `(pergunta removida)`;
		const op =
			target === SCORE_QUESTION && r.operator === 'equals'
				? 'é'
				: target === SCORE_QUESTION && r.operator === 'not_equals'
					? 'não é'
					: operatorLabel(r.operator, target.type);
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
