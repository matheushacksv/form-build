import { describe, expect, it } from 'vitest';
import type { Field } from './forms.ts';
import { csvCell, csvFileName, responsesCsv, toCsv } from './csv.ts';
import type { FormResponse } from './responses.ts';

describe('csvCell', () => {
	it('quotes separators, quotes and line breaks', () => {
		expect(csvCell('simples')).toBe('simples');
		expect(csvCell('a;b')).toBe('"a;b"');
		expect(csvCell('diz "oi"')).toBe('"diz ""oi"""');
		expect(csvCell('linha\nnova')).toBe('"linha\nnova"');
	});
	it('defuses formulas (CSV injection)', () => {
		expect(csvCell('=HYPERLINK("x")')).toBe(`"'=HYPERLINK(""x"")"`);
		expect(csvCell('+5511999')).toBe("'+5511999");
		expect(csvCell('-1+cmd')).toBe("'-1+cmd");
		expect(csvCell('-15')).toBe('-15'); // plain negative number (lead score)
	});
});

it('toCsv adds BOM, ";" and CRLF', () => {
	expect(
		toCsv([
			['a', 'b'],
			['1', '2']
		])
	).toBe('\uFEFFa;b\r\n1;2\r\n');
});

it('csvFileName slugs the title', () => {
	expect(csvFileName('Aplicação: Mentoria 2026!', 3)).toBe(
		'aplicacao-mentoria-2026-v3-respostas.csv'
	);
	expect(csvFileName('', 1)).toBe('formulario-v1-respostas.csv');
});

describe('responsesCsv', () => {
	const questions = [
		{ id: 'n', type: 'short_text', label: 'Nome' },
		{ id: 't', type: 'phone', label: 'WhatsApp' },
		{
			id: 'c',
			type: 'single_choice',
			label: 'Faturamento',
			options: [{ value: 'op_a', label: 'Até 20 mil' }]
		}
	] as Field[];
	const responses: FormResponse[] = [
		{
			id: 'r1',
			form_id: 'f',
			version: 1,
			submitted_at: '2026-12-17T15:04:00',
			answers: { n: 'Maria', t: '+5511999998888', c: 'op_a' },
			meta: { utm_source: 'meta' },
			deliveries: [
				{ id: 'd1', integration_id: 'i1', kind: 'pipedrive', status: 'success', attempts: 1 },
				{
					id: 'd2',
					integration_id: 'i2',
					kind: 'meta',
					status: 'failed',
					attempts: 1,
					last_error: 'meta returned HTTP 400: Invalid OAuth access token.'
				}
			]
		},
		{ id: 'r2', form_id: 'f', version: 1, submitted_at: '2026-12-17T16:00:00', answers: {} }
	];

	it('has the table columns plus one per integration used', () => {
		const lines = responsesCsv(questions, responses, ['utm_source']).slice(1).split('\r\n');
		expect(lines[0]).toBe('Enviada em;Nome;WhatsApp;Faturamento;Origem;Pipedrive;Meta Ads');
		expect(lines[1]).toBe(
			'17/12/2026 15:04;Maria;55 (11) 99999-8888;Até 20 mil;meta;Enviado;Falhou: Token da Meta inválido ou expirado'
		);
		expect(lines[2]).toBe('17/12/2026 16:00;;;;;;');
	});

	it('adds score columns after the date only when some response has a score', () => {
		const scored = [
			{ ...responses[1], score: { points: 80, level: 'hot' as const } },
			{ ...responses[1], id: 'r3', score: { points: 10, level: 'cold' as const } },
			responses[1]
		];
		const lines = responsesCsv(questions, scored, []).slice(1).split('\r\n');
		expect(lines[0]).toBe('Enviada em;Pontuação;Temperatura;Nome;WhatsApp;Faturamento');
		expect(lines[1]).toBe('17/12/2026 16:00;80;Quente;;;');
		expect(lines[2]).toBe('17/12/2026 16:00;10;Frio;;;');
		expect(lines[3]).toBe('17/12/2026 16:00;;;;;');
	});
});

describe('responsesCsv booking columns', () => {
	const q: Field[] = [{ id: 'nome', type: 'short_text', label: 'Nome', required: false }];
	const base = { id: '1', form_id: 'f', version: 1, answers: { nome: 'Ana' } };
	it('adds Reunião and Atendente only when some response has a booking', () => {
		const none = responsesCsv(q, [{ ...base, submitted_at: '2026-12-18T12:00:00Z' }], []);
		expect(none).not.toContain('Reunião');
		const some = responsesCsv(
			q,
			[
				{
					...base,
					submitted_at: '2026-12-18T12:00:00Z',
					booking: {
						start_at: '2026-12-21T12:30:00Z',
						end_at: '2026-12-21T13:00:00Z',
						seller: 'Bia',
						status: 'failed'
					}
				},
				{ ...base, id: '2', submitted_at: '2026-12-18T12:00:00Z' }
			],
			[]
		);
		expect(some).toContain(';Reunião;Atendente\r\n');
		expect(some).toContain('21/12 às 09:30 (falhou no Pipedrive);Bia');
	});
});
