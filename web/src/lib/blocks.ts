// Content blocks shown between questions (models.Block in app/internal/models/block.go).
// A block is a field of type 'block': it has a place and a condition like a question,
// but never an answer.

import type { Calc } from './calc.ts';
import type { Field } from './forms.ts';

export type BlockKind =
	| 'text'
	| 'media'
	| 'testimonial'
	| 'stats'
	| 'benefits'
	| 'faq'
	| 'loading'
	| 'result'
	| 'calculator'
	| 'gift';

/**
 * Meaning per kind:
 * - stats: title = the number as written ("+500", "98%"), text = caption ("alunos")
 * - benefits: title = the benefit
 * - faq: title = question, text = answer
 * - loading: title = one phrase of the checklist
 */
export interface BlockItem {
	title: string;
	text?: string;
}

/** Only the properties in BLOCK_PROPS[kind] are used; the rest is dropped when saving. */
export interface Block {
	kind: BlockKind;
	title?: string;
	/** Plain text; line breaks are kept. The quote, in a testimonial. */
	text?: string;
	/** text only: card with the theme color instead of plain text. */
	highlight?: boolean;
	/** http(s) link or "/files/<id>" (see assetUrl in ending.ts). The photo, in a testimonial. */
	image_url?: string;
	/** YouTube, Vimeo, Panda Video or a video file (see videoEmbed in ending.ts). */
	video_url?: string;
	/** testimonial: who said it, and their role or city. */
	author?: string;
	author_role?: string;
	/** testimonial: 1 to 5; missing hides the stars. */
	stars?: number;
	items?: BlockItem[];
	/** loading: how long the screen stays, 2 to 10 (missing means LOADING_SECONDS). */
	seconds?: number;
	/** calculator: how the number is worked out. */
	calc?: Calc;
	/** calculator: text around the number, e.g. "R$ " and " por ano". */
	prefix?: string;
	suffix?: string;
	/** gift: how it is revealed (missing means 'scratch'). `text` is the gift, the same for everyone. */
	play?: 'scratch' | 'wheel';
}

export const LOADING_SECONDS = 4;
export const MAX_BLOCK_ITEMS = 12;

export const BLOCK_KINDS: { kind: BlockKind; label: string; hint: string }[] = [
	{ kind: 'text', label: 'Texto', hint: 'Um título e um parágrafo entre as perguntas.' },
	{ kind: 'media', label: 'Imagem ou vídeo', hint: 'Uma foto ou um vídeo curto.' },
	{ kind: 'testimonial', label: 'Depoimento', hint: 'O que um cliente diz sobre você.' },
	{ kind: 'stats', label: 'Números', hint: 'Números que crescem na tela, como +500 alunos.' },
	{ kind: 'benefits', label: 'Lista de benefícios', hint: 'Itens com ✓ que aparecem um a um.' },
	{ kind: 'faq', label: 'Dúvidas frequentes', hint: 'Perguntas que abrem ao toque.' },
	{ kind: 'loading', label: 'Tela de carregamento', hint: 'Uma espera curta antes de seguir.' },
	{
		kind: 'calculator',
		label: 'Calculadora',
		hint: 'Mostra na hora um valor calculado com as respostas.'
	},
	{ kind: 'gift', label: 'Brinde surpresa', hint: 'Raspadinha ou roleta que revela um brinde.' },
	{ kind: 'result', label: 'Resultado personalizado', hint: 'Uma tela que usa as respostas.' }
];

export const BLOCK_PROPS: Record<BlockKind, (keyof Omit<Block, 'kind'>)[]> = {
	text: ['title', 'text', 'highlight'],
	media: ['title', 'text', 'image_url', 'video_url'],
	testimonial: ['text', 'author', 'author_role', 'stars', 'image_url'],
	stats: ['title', 'items'],
	benefits: ['title', 'items'],
	faq: ['title', 'items'],
	loading: ['title', 'items', 'seconds'],
	result: ['title', 'text', 'image_url'],
	calculator: ['title', 'text', 'calc', 'prefix', 'suffix'],
	gift: ['title', 'text', 'play']
};

export const blockLabel = (k: BlockKind) => BLOCK_KINDS.find((b) => b.kind === k)?.label ?? k;

export const isBlock = (f: Pick<Field, 'type'>) => f.type === 'block';
export const isLoading = (f: Pick<Field, 'type' | 'block'>) =>
	f.type === 'block' && f.block?.kind === 'loading';

/** A new block, already valid where the content does not depend on the author. */
export function newBlock(kind: BlockKind): Block {
	switch (kind) {
		case 'text':
			return { kind, title: 'Por que perguntamos isso?', text: 'Escreva aqui a sua mensagem.' };
		case 'media':
			return { kind };
		case 'testimonial':
			return { kind, stars: 5 };
		case 'stats':
			return { kind, items: [{ title: '', text: '' }] };
		case 'benefits':
			return { kind, title: 'O que você vai receber', items: [{ title: '' }, { title: '' }] };
		case 'faq':
			return { kind, title: 'Dúvidas frequentes', items: [{ title: '', text: '' }] };
		case 'loading':
			return {
				kind,
				title: 'Preparando o seu resultado…',
				items: [
					{ title: 'Lendo as suas respostas' },
					{ title: 'Organizando as informações' },
					{ title: 'Quase pronto' }
				],
				seconds: LOADING_SECONDS
			};
		case 'calculator':
			return { kind, title: 'Você pode economizar', prefix: 'R$ ', suffix: ' por ano' };
		case 'gift':
			return { kind, title: 'Você ganhou um brinde! Descubra qual é', play: 'scratch' };
		case 'result':
			return { kind, title: 'O seu resultado', text: 'Escreva aqui a mensagem do resultado.' };
	}
}

function cleanCalc(c: Calc | undefined): Calc | undefined {
	if (!c?.field) return undefined;
	const steps = (c.steps ?? []).map((s) =>
		s.field
			? { op: s.op, field: s.field }
			: { op: s.op, ...(Number.isFinite(s.value) ? { value: s.value } : {}) }
	);
	return { field: c.field, ...(steps.length ? { steps } : {}) };
}

/** API payload: keeps only what the kind uses, trimmed, without empty values and items. */
export function cleanBlock(b: Block): Block {
	const out: Record<string, unknown> = { kind: b.kind };
	for (const k of BLOCK_PROPS[b.kind] ?? []) {
		const v = b[k];
		if (k === 'calc') {
			const calc = cleanCalc(b.calc);
			if (calc) out[k] = calc;
		} else if (k === 'prefix' || k === 'suffix') {
			// Not trimmed: the space in "R$ " is part of the text.
			if (b[k]?.trim()) out[k] = b[k];
		} else if (typeof v === 'string') {
			if (v.trim()) out[k] = v.trim();
		} else if (typeof v === 'number') {
			if (Number.isFinite(v)) out[k] = v;
		} else if (v === true) out[k] = true;
		else if (Array.isArray(v)) {
			const items = v
				.map((i) => {
					const text = i.text?.trim();
					return { title: i.title.trim(), ...(text ? { text } : {}) };
				})
				.filter((i) => i.title || i.text);
			if (items.length) out[k] = items;
		}
	}
	return out as unknown as Block;
}
