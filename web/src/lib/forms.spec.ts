import { describe, expect, it } from 'vitest';
import { cleanField, conditionSummary, humanizeFieldError, type Field } from './forms.ts';

describe('humanizeFieldError for blocks and display', () => {
	const t = humanizeFieldError;
	it('translates block messages', () => {
		expect(t('block', 'is required')).toMatch(/incompleto/);
		expect(t('block.title', 'is required')).toBe('Falta preencher: título.');
		expect(t('block.items[1].text', 'is required')).toBe('Item 2: falta preencher o texto.');
		expect(t('block.items[0].title', 'must be at most 200 characters')).toMatch(/Item 1.*200/);
		expect(t('block.items', 'at most 12 items allowed')).toBe('Use no máximo 12 itens.');
		expect(t('block.text', 'must be at most 5000 characters')).toBe(
			'Em texto, use no máximo 5000 caracteres.'
		);
		expect(t('block.image_url', 'must be a full http(s) link')).toMatch(/https:\/\//);
		expect(t('block.video_url', 'must be a YouTube link')).toMatch(/YouTube/);
		expect(t('block.stars', 'must be between 1 and 5')).toBe('As estrelas vão de 1 a 5.');
		expect(t('block.seconds', 'must be between 2 and 10')).toMatch(/2 a 10/);
		expect(t('condition.rules[0].field', '"x" is a block, not a question')).toBe(
			'Regra 1: escolha uma pergunta, não um conteúdo.'
		);
	});
	it('translates display, slider and option messages', () => {
		expect(t('display', 'needs min and max')).toMatch(/mínimo e o máximo/);
		expect(t('display', 'must be one of stars')).toBe('Formato de resposta inválido.');
		expect(t('step', 'must be > 0')).toMatch(/passo/);
		expect(t('step', 'at most 1000 steps allowed')).toMatch(/posições demais/);
		expect(t('block.image_url', 'is required')).toMatch(/Envie uma imagem/);
		expect(t('prefix', 'must be at most 16 characters')).toMatch(/antes ou depois/);
		expect(t('options[2].image_url', 'must be a full http(s) link')).toMatch(/Opção 3/);
		expect(t('options[0].icon', 'must be at most 16 characters')).toMatch(/Opção 1.*16/);
	});
	it('keeps the empty page text', () => {
		expect(t('', 'page has no questions')).toMatch(/perguntas nem conteúdos/);
	});
	it('keeps unknown messages', () => {
		expect(t('foo', 'bar')).toBe('foo: bar');
	});
});

describe('humanizeFieldError for effects, reactions and calculators', () => {
	const t = humanizeFieldError;
	it('translates effects', () => {
		expect(t('effect.kind', 'unknown effect "x"')).toMatch(/não existe/);
		expect(t('effect.emoji', 'is required')).toMatch(/emoji/);
		expect(t('options[1].effect.emoji', 'must be at most 16 characters')).toMatch(/Opção 2.*16/);
		expect(t('options[0].effect.kind', 'unknown effect')).toMatch(/Opção 1/);
		expect(t('options[2].reaction', 'must be at most 80 characters')).toMatch(/Opção 3.*80/);
	});
	it('translates calculator problems', () => {
		expect(t('block.calc', 'is required')).toBe('Escolha a pergunta que começa a conta.');
		expect(t('block.calc.field', 'must be a number question defined before this one')).toMatch(
			/número/
		);
		expect(t('block.calc.steps', 'at most 6 steps allowed')).toBe('Use no máximo 6 contas.');
		expect(t('block.calc.steps[1]', 'needs a value or a question')).toMatch(/Conta 2/);
		expect(t('block.calc.steps[0].op', 'must be one of multiply')).toMatch(/Conta 1/);
		expect(t('block.calc.steps[0].field', 'must be a number question')).toMatch(/Conta 1/);
		expect(t('block.calc.steps[2].value', 'must not be zero')).toMatch(/Conta 3.*zero/);
		expect(t('block.play', 'must be scratch or wheel')).toMatch(/raspadinha/);
		expect(t('block.suffix', 'must be at most 30 characters')).toMatch(/depois.*30/);
		expect(t('block.prefix', 'must be at most 12 characters')).toMatch(/antes.*12/);
	});
});

describe('option points', () => {
	const field = (points: unknown[]): Field => ({
		id: 'q',
		type: 'multiple_choice',
		label: 'Q',
		required: false,
		options: points.map((p, i) => ({ value: `o${i}`, label: `O${i}`, points: p as number }))
	});
	it('keeps integers, drops zero and non numbers', () =>
		expect(
			cleanField(field([30, -10, 0, undefined, NaN, 1.5, '7'])).options?.map((o) => o.points)
		).toEqual([30, -10, undefined, undefined, undefined, undefined, undefined]));
	it('translates the API problem', () =>
		expect(humanizeFieldError('options[2].points', 'must be between -1000 and 1000')).toMatch(
			/Opção 3.*1000/
		));
	it('names the temperature in condition summaries', () => {
		const cond = {
			logic: 'all' as const,
			rules: [{ field: '_score', operator: 'equals' as const, value: 'hot' }]
		};
		expect(conditionSummary(cond, [])).toBe('Temperatura do lead é Quente');
		expect(
			conditionSummary({ ...cond, rules: [{ ...cond.rules[0], operator: 'not_equals' }] }, [])
		).toBe('Temperatura do lead não é Quente');
	});
});
