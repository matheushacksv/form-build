import { describe, expect, it } from 'vitest';
import { cleanEnding } from './ending.ts';
import { flowWarnings } from './flow.ts';
import {
	OPERATORS_BY_TYPE,
	fieldTitle,
	isChoice,
	needsValue,
	type Condition,
	type Field
} from './forms.ts';
import { SCORE_FIELD, SCORE_QUESTION } from './score.ts';
import { cleanTheme, cleanWelcome } from './design.ts';
import { simulate } from './flow.ts';
import {
	BLANK_TEMPLATE,
	TEMPLATES,
	templateOutline,
	templateTags,
	type FormPayload
} from './templates.ts';

const ID = /^[a-z][a-z0-9_]{0,63}$/;
const ALLOWED_TYPES = [
	'short_text',
	'long_text',
	'email',
	'phone',
	'number',
	'date',
	'single_choice',
	'multiple_choice',
	'checkbox',
	'hidden',
	'page',
	'block'
];

/** Same rules as ValidateFields in app/internal/models/form_validate.go. */
function problems(fields: Field[]): string[] {
	const out: string[] = [];
	const earlier = new Map<string, Field>();
	const checkCondition = (c: Condition, where: string) => {
		if (c.logic !== 'all' && c.logic !== 'any') out.push(`${where}: bad logic`);
		if (c.rules.length === 0 || c.rules.length > 20) out.push(`${where}: rule count`);
		for (const r of c.rules) {
			const target = earlier.get(r.field);
			if (!target) return out.push(`${where}: ${r.field} is not an earlier field`);
			if (target.type === 'page' || target.type === 'block')
				return out.push(`${where}: ${r.field} is not a question`);
			if (!OPERATORS_BY_TYPE[target.type].includes(r.operator))
				return out.push(`${where}: operator ${r.operator} on ${target.type}`);
			if (!needsValue(r.operator)) continue;
			if (isChoice(target.type)) {
				if (!target.options?.some((o) => o.value === r.value))
					out.push(`${where}: ${String(r.value)} is not an option of ${target.id}`);
			} else if (target.type === 'checkbox') {
				if (typeof r.value !== 'boolean') out.push(`${where}: needs boolean`);
			} else if (target.type === 'number') {
				if (typeof r.value !== 'number') out.push(`${where}: needs number`);
			} else if (typeof r.value !== 'string' || r.value === '') out.push(`${where}: needs text`);
		}
	};
	fields.forEach((f, i) => {
		const p = `fields[${i}] (${f.id})`;
		if (!ID.test(f.id) && f.id !== SCORE_FIELD) out.push(`${p}: bad id`);
		if (earlier.has(f.id)) out.push(`${p}: duplicate id`);
		if (!ALLOWED_TYPES.includes(f.type)) out.push(`${p}: unknown type`);
		if (!fieldTitle(f)) out.push(`${p}: no label`);
		if ((f.type === 'block') !== !!f.block) out.push(`${p}: block without content`);
		if (f.type === 'page') {
			if (f.required || f.options?.length) out.push(`${p}: page has question settings`);
			if (i + 1 === fields.length || fields[i + 1].type === 'page')
				out.push(`${p}: page has no questions`);
		}
		if (isChoice(f.type)) {
			if (!f.options?.length) out.push(`${p}: no options`);
			const seen = new Set<string>();
			for (const o of f.options ?? []) {
				if (!o.value || !o.label.trim()) out.push(`${p}: empty option`);
				if (seen.has(o.value)) out.push(`${p}: duplicate option ${o.value}`);
				seen.add(o.value);
			}
		} else if (f.options?.length) out.push(`${p}: options on non-choice`);
		if (f.default_country && f.type !== 'phone') out.push(`${p}: default_country`);
		if (f.condition) checkCondition(f.condition, p);
		earlier.set(f.id, f);
	});
	return out;
}

/** Same limits as ValidateEnding / ValidateWelcome in Go. */
function textProblems(p: FormPayload): string[] {
	const out: string[] = [];
	for (const e of [p.ending, ...p.endings.map((v) => v.ending)]) {
		if ((e.title ?? '').length > 200) out.push('ending title too long');
		if ((e.message ?? '').length > 5000) out.push('ending message too long');
		if (!!e.button_label !== !!e.button_url) out.push('ending button needs label and link');
		if (e.type === 'redirect' && !e.redirect_url) out.push('redirect without url');
	}
	if ((p.welcome.title ?? '').length > 200) out.push('welcome title too long');
	if ((p.welcome.message ?? '').length > 5000) out.push('welcome message too long');
	if ((p.welcome.button_label ?? '').length > 60) out.push('welcome button too long');
	return out;
}

describe('templates', () => {
	it('has at least the 5 expected models with unique ids', () => {
		expect(TEMPLATES.length).toBeGreaterThanOrEqual(5);
		expect(new Set(TEMPLATES.map((t) => t.id)).size).toBe(TEMPLATES.length);
	});

	for (const t of [BLANK_TEMPLATE, ...TEMPLATES]) {
		describe(t.name, () => {
			const { payload: p } = t;

			it('passes the field validation', () => {
				expect(problems(p.fields)).toEqual([]);
				expect(p.title.trim()).not.toBe('');
			});

			it('has valid endings and welcome text', () => {
				expect(textProblems(p)).toEqual([]);
				for (const v of p.endings) expect(v.condition).toBeDefined();
			});

			it('ending conditions use existing questions and option values', () => {
				// Only endings may look at the score, so it joins the questions just here.
				const score: Field[] = p.settings.scoring ? [{ ...SCORE_QUESTION, id: SCORE_FIELD }] : [];
				const probes = p.endings.map((v): Field => ({
					id: 'zz_probe',
					type: 'short_text',
					label: 'x',
					required: false,
					condition: v.condition
				}));
				expect(probes.flatMap((probe) => problems([...p.fields, ...score, probe]))).toEqual([]);
			});

			it('has no flow warnings', () => {
				expect(flowWarnings(p.fields, p.ending, p.endings)).toEqual([]);
			});

			it('keeps the default brand theme and survives cleaning', () => {
				expect(p.theme).toEqual({});
				expect(cleanTheme(p.theme)).toEqual({});
				expect(cleanWelcome(p.welcome).enabled ?? false).toBe(!!p.welcome.enabled);
				for (const e of [p.ending, ...p.endings.map((v) => v.ending)])
					expect(cleanEnding(e)).toEqual(e);
			});

			it('has card tags and an outline', () => {
				expect(templateTags(p)[0]).toMatch(/etapa/);
				const o = templateOutline(p);
				expect(o.endings.length).toBe(p.endings.length + 1);
				expect(o.steps.length > 0).toBe(p.fields.length > 0);
			});
		});
	}
});

describe('template paths', () => {
	const get = (id: string) => TEMPLATES.find((t) => t.id === id)!.payload;

	it('apresentação: one page per area, and an ending per score', () => {
		const p = get('apresentacao');
		const areas = p.fields.find((f) => f.id === 'area')!.options!.map((o) => o.value);
		for (const area of areas) {
			const { pages } = simulate(p.fields, p.ending, p.endings, { area }, p.settings.scoring);
			const seen = areas.filter((a) => pages.has(`page:caminho_${a}`));
			expect(seen).toEqual([area]);
		}
		const ending = (uso: string) =>
			simulate(p.fields, p.ending, p.endings, { uso }, p.settings.scoring).endingIndex;
		expect([ending('agora'), ending('mes'), ending('olhando')]).toEqual([0, 1, -1]);
	});

	it('qualificação: high revenue gets the specialist ending and its own step', () => {
		const p = get('qualificacao');
		const high = simulate(p.fields, p.ending, p.endings, { faturamento: 'acima_200k' });
		expect(high.endingIndex).toBe(0);
		expect(high.pages.has('page:etapa_especialista')).toBe(true);
		expect(high.pages.has('page:etapa_materiais')).toBe(false);
		const low = simulate(p.fields, p.ending, p.endings, { faturamento: 'ate_50k' });
		expect(low.endingIndex).toBe(-1);
		expect(low.pages.has('page:etapa_materiais')).toBe(true);
	});

	it('mentoria: "Ainda não" gets the nurturing ending', () => {
		const p = get('mentoria');
		expect(simulate(p.fields, p.ending, p.endings, { investimento: 'ainda_nao' }).endingIndex).toBe(
			0
		);
		expect(simulate(p.fields, p.ending, p.endings, { investimento: 'sim' }).endingIndex).toBe(-1);
	});

	it('nps: detractors, promoters and neutrals take different paths', () => {
		const p = get('nps');
		const det = simulate(p.fields, p.ending, p.endings, { nota: '4' });
		expect(det.endingIndex).toBe(0);
		expect(det.pages.has('page:etapa_melhorar')).toBe(true);
		const pro = simulate(p.fields, p.ending, p.endings, { nota: '10' });
		expect(pro.endingIndex).toBe(1);
		expect(pro.pages.has('page:etapa_depoimento')).toBe(true);
		const neu = simulate(p.fields, p.ending, p.endings, { nota: '8' });
		expect(neu.endingIndex).toBe(-1);
		expect(neu.pages.has('page:etapa_melhorar')).toBe(false);
	});
});
