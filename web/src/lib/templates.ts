// Ready-made forms ("Modelos prontos") offered when creating a form.
// Plain data in the same shape as the create API (POST /forms). Ids and option
// values are fixed and readable; the theme is left empty so the brand default applies.

import type { Ending, EndingVariant } from './ending.ts';
import type { Settings, Theme, Welcome } from './design.ts';
import { buildPages } from './conditions.ts';
import { DEMO_TEMPLATE } from './demo-template.ts';
import { conditionSummary, fieldTitle, type Condition, type Field, type Option } from './forms.ts';

export interface FormPayload {
	title: string;
	fields: Field[];
	welcome: Welcome;
	ending: Ending;
	endings: EndingVariant[];
	settings: Settings;
	theme: Theme;
}

export interface FormTemplate {
	id: string;
	name: string;
	description: string;
	payload: FormPayload;
}

// ---------- small builders ----------

const page = (id: string, label: string, condition?: Condition, description?: string): Field => ({
	id,
	type: 'page',
	label,
	required: false,
	...(description ? { description } : {}),
	...(condition ? { condition } : {})
});

const opts = (...pairs: [string, string][]): Option[] =>
	pairs.map(([value, label]) => ({ value, label }));

const q = (id: string, type: Field['type'], label: string, extra: Partial<Field> = {}): Field => ({
	id,
	type,
	label,
	required: true,
	...extra
});

const eq = (field: string, value: string): Condition => ({
	logic: 'all',
	rules: [{ field, operator: 'equals', value }]
});

const anyOf = (field: string, values: string[]): Condition => ({
	logic: 'any',
	rules: values.map((value) => ({ field, operator: 'equals' as const, value }))
});

const nome = () =>
	q('nome', 'short_text', 'Qual é o seu nome?', { placeholder: 'Nome e sobrenome' });
const email = () => q('email', 'email', 'Qual é o seu melhor e-mail?');
const whatsapp = () => q('whatsapp', 'phone', 'Qual é o seu WhatsApp?', { default_country: 'BR' });
const empresa = (required = true) =>
	q('empresa', 'short_text', 'Qual é o nome da sua empresa?', { required });

const BLANK_PAYLOAD: FormPayload = {
	title: 'Formulário sem título',
	fields: [],
	welcome: {},
	ending: {},
	endings: [],
	settings: {},
	theme: {}
};

// ---------- templates ----------

const NOTAS: [string, string][] = Array.from({ length: 11 }, (_, n) => [String(n), String(n)]);

export const TEMPLATES: FormTemplate[] = [
	{
		id: 'captacao',
		name: 'Captação de lead',
		description:
			'Pega nome, e-mail, WhatsApp e empresa. Rápido, para anúncios e páginas de captura.',
		payload: {
			title: 'Captação de lead',
			welcome: {
				enabled: true,
				title: 'Receba nosso conteúdo gratuito',
				message: 'Deixe seus dados e a gente entra em contato. Leva menos de 1 minuto.',
				button_label: 'Quero receber'
			},
			fields: [page('etapa_contato', 'Seus dados'), nome(), email(), whatsapp(), empresa(false)],
			ending: {
				title: 'Obrigado! Recebemos seus dados.',
				message: 'Em breve você recebe nosso contato por e-mail ou WhatsApp.'
			},
			endings: [],
			settings: {},
			theme: {}
		}
	},
	{
		id: 'qualificacao',
		name: 'Qualificação de lead',
		description:
			'Descobre o faturamento e o desafio do lead e leva cada perfil por um caminho diferente.',
		payload: {
			title: 'Qualificação de lead',
			welcome: {
				enabled: true,
				title: 'Vamos entender o seu momento',
				message:
					'Responda algumas perguntas rápidas para a gente indicar o melhor caminho para o seu negócio.',
				button_label: 'Começar'
			},
			fields: [
				page('etapa_contato', 'Seus dados'),
				nome(),
				email(),
				whatsapp(),
				empresa(),
				page('etapa_negocio', 'Sobre o seu negócio'),
				q('faturamento', 'single_choice', 'Qual é o faturamento mensal da sua empresa?', {
					options: opts(
						['ate_50k', 'Até R$ 50 mil'],
						['de_50k_a_200k', 'De R$ 50 mil a R$ 200 mil'],
						['acima_200k', 'Acima de R$ 200 mil']
					)
				}),
				q('desafio', 'single_choice', 'Qual é o seu principal desafio hoje?', {
					options: opts(
						['atrair_clientes', 'Atrair mais clientes'],
						['vender_mais', 'Vender mais'],
						['organizar_gestao', 'Organizar a gestão'],
						['liderar_equipe', 'Liderar e desenvolver a equipe']
					)
				}),
				page(
					'etapa_especialista',
					'Vamos agilizar o seu atendimento',
					eq('faturamento', 'acima_200k')
				),
				q('equipe', 'single_choice', 'Quantas pessoas trabalham com você?', {
					options: opts(
						['ate_10', 'Até 10 pessoas'],
						['de_11_a_50', 'De 11 a 50 pessoas'],
						['mais_de_50', 'Mais de 50 pessoas']
					)
				}),
				q('horario', 'single_choice', 'Qual o melhor horário para conversarmos?', {
					options: opts(['manha', 'Manhã'], ['tarde', 'Tarde'], ['noite', 'Noite'])
				}),
				page(
					'etapa_materiais',
					'Para você começar bem',
					anyOf('faturamento', ['ate_50k', 'de_50k_a_200k'])
				),
				q('conteudo', 'multiple_choice', 'Que tipo de conteúdo mais ajuda você?', {
					options: opts(
						['guias', 'Guias e e-books'],
						['videos', 'Vídeos curtos'],
						['aulas', 'Aulas ao vivo']
					)
				})
			],
			ending: {
				title: 'Tudo certo! Enviamos materiais para começar.',
				message:
					'Confira seu e-mail: separamos conteúdos para o seu momento. Quando fizer sentido, é só responder a gente.'
			},
			endings: [
				{
					condition: eq('faturamento', 'acima_200k'),
					ending: {
						title: 'Recebemos seu perfil!',
						message:
							'Um especialista vai falar com você em até 24h, pelo WhatsApp que você informou.'
					}
				}
			],
			settings: {},
			theme: {}
		}
	},
	{
		id: 'mentoria',
		name: 'Aplicação para mentoria',
		description:
			'Seleciona quem entra na mentoria: negócio, objetivos e se a pessoa está pronta para investir.',
		payload: {
			title: 'Aplicação para mentoria',
			welcome: {
				enabled: true,
				title: 'Aplicação para a mentoria',
				message:
					'As vagas são limitadas e analisamos cada aplicação com cuidado. Responda com sinceridade: quanto mais a gente souber sobre você, melhor poderemos ajudar.',
				button_label: 'Aplicar agora'
			},
			fields: [
				page('etapa_contato', 'Seus dados'),
				nome(),
				email(),
				whatsapp(),
				page('etapa_negocio', 'Seu negócio'),
				empresa(),
				q('segmento', 'short_text', 'Em qual segmento você atua?'),
				q('tempo_atuacao', 'single_choice', 'Há quanto tempo o negócio existe?', {
					options: opts(
						['menos_1_ano', 'Menos de 1 ano'],
						['de_1_a_3_anos', 'De 1 a 3 anos'],
						['mais_3_anos', 'Mais de 3 anos']
					)
				}),
				q('faturamento', 'single_choice', 'Qual é o faturamento mensal atual?', {
					options: opts(
						['ate_50k', 'Até R$ 50 mil'],
						['de_50k_a_200k', 'De R$ 50 mil a R$ 200 mil'],
						['acima_200k', 'Acima de R$ 200 mil']
					)
				}),
				page('etapa_objetivos', 'Seus objetivos'),
				q('objetivo', 'long_text', 'Onde você quer chegar nos próximos 12 meses?'),
				q('obstaculo', 'long_text', 'O que mais tem travado esse resultado hoje?'),
				page('etapa_compromisso', 'Última pergunta'),
				q('investimento', 'single_choice', 'Está disposto a investir na sua mentoria?', {
					description: 'Falamos de valores com você na conversa, sem compromisso.',
					options: opts(['sim', 'Sim'], ['ainda_nao', 'Ainda não'])
				})
			],
			ending: {
				title: 'Aplicação recebida!',
				message:
					'Nossa equipe vai analisar suas respostas e chamar você no WhatsApp para agendar uma conversa de diagnóstico.'
			},
			endings: [
				{
					condition: eq('investimento', 'ainda_nao'),
					ending: {
						title: 'Obrigado por se candidatar!',
						message:
							'Entendemos que ainda não é o momento. Vamos continuar enviando conteúdos para ajudar o seu negócio a crescer, e a porta fica aberta quando você quiser voltar a conversar.'
					}
				}
			],
			settings: {},
			theme: {}
		}
	},
	{
		id: 'evento',
		name: 'Inscrição em evento',
		description: 'Inscreve participantes e pergunta a cidade só de quem vai presencialmente.',
		payload: {
			title: 'Inscrição em evento',
			welcome: {
				enabled: true,
				title: 'Garanta a sua vaga',
				message:
					'Preencha a inscrição abaixo. Você recebe a confirmação por e-mail. (Edite aqui o nome e a data do evento.)',
				button_label: 'Quero me inscrever'
			},
			fields: [
				page('etapa_contato', 'Seus dados'),
				nome(),
				email(),
				whatsapp(),
				page('etapa_participacao', 'Sobre a sua participação'),
				q('origem', 'single_choice', 'Como ficou sabendo do evento?', {
					options: opts(
						['instagram', 'Instagram'],
						['indicacao', 'Indicação de alguém'],
						['email', 'E-mail'],
						['anuncio', 'Anúncio'],
						['outro', 'Outro']
					)
				}),
				q('modalidade', 'single_choice', 'Você vai participar presencial ou online?', {
					options: opts(['presencial', 'Presencial'], ['online', 'Online'])
				}),
				q('cidade', 'short_text', 'Em qual cidade você mora?', {
					condition: eq('modalidade', 'presencial')
				})
			],
			ending: {
				title: 'Inscrição confirmada!',
				message:
					'Enviamos os detalhes para o seu e-mail.\n\nData e horário: [preencha aqui]\nLocal ou link de acesso: [preencha aqui]'
			},
			endings: [],
			settings: {},
			theme: {}
		}
	},
	{
		id: 'nps',
		name: 'Pesquisa de satisfação (NPS)',
		description:
			'Pergunta a nota de 0 a 10 e faz a pergunta certa para quem critica e para quem elogia.',
		payload: {
			title: 'Pesquisa de satisfação',
			welcome: {
				enabled: true,
				title: 'Sua opinião é muito importante',
				message: 'Leva menos de 1 minuto e ajuda a gente a melhorar.',
				button_label: 'Responder'
			},
			fields: [
				page('etapa_nota', 'Sua avaliação'),
				q(
					'nota',
					'single_choice',
					'De 0 a 10, quanto você recomendaria a gente a um amigo ou colega?',
					{
						description: '0 é "nada provável" e 10 é "com certeza".',
						options: opts(...NOTAS)
					}
				),
				page(
					'etapa_melhorar',
					'Queremos fazer melhor',
					anyOf('nota', ['0', '1', '2', '3', '4', '5', '6'])
				),
				q('melhorar', 'long_text', 'O que podemos melhorar?'),
				page('etapa_depoimento', 'Que bom saber disso!', anyOf('nota', ['9', '10'])),
				q('depoimento', 'long_text', 'Quer contar em poucas palavras o que mais gostou?', {
					required: false,
					description: 'Com a sua autorização, podemos usar o seu depoimento.'
				}),
				q('autoriza_depoimento', 'checkbox', 'Autorizo o uso do meu depoimento', {
					required: false
				})
			],
			ending: {
				title: 'Obrigado pela sua avaliação!',
				message: 'Cada resposta ajuda a gente a melhorar.'
			},
			endings: [
				{
					condition: anyOf('nota', ['0', '1', '2', '3', '4', '5', '6']),
					ending: {
						title: 'Obrigado pela sinceridade',
						message:
							'Sentimos muito que a experiência não tenha sido a ideal. Vamos analisar o seu retorno com atenção.'
					}
				},
				{
					condition: anyOf('nota', ['9', '10']),
					ending: {
						title: 'Que alegria ter você com a gente!',
						message: 'Obrigado pelo carinho. Isso motiva muito o nosso time.'
					}
				}
			],
			settings: {},
			theme: {}
		}
	},
	DEMO_TEMPLATE
];

export const BLANK_TEMPLATE: FormTemplate = {
	id: 'blank',
	name: 'Em branco',
	description: 'Comece do zero e monte as perguntas do seu jeito.',
	payload: BLANK_PAYLOAD
};

// ---------- card info ----------

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** Small tags for a template card, e.g. ["3 etapas", "2 caminhos", "2 finais"]. */
export function templateTags(p: FormPayload): string[] {
	const pages = buildPages(p.fields).length;
	const paths = p.fields.filter((f) => f.condition?.rules.length).length;
	const tags = [plural(pages, 'etapa', 'etapas')];
	if (paths > 0) tags.push(plural(paths, 'caminho', 'caminhos'));
	tags.push(plural(p.endings.length + 1, 'final', 'finais'));
	return tags;
}

export interface OutlineStep {
	title: string;
	/** Plain-language condition ("Faturamento é igual a Acima de 200 mil"), if the step is conditional. */
	when: string;
	questions: { label: string; when: string }[];
}

/** Steps with their questions, for the "Ver estrutura" view. */
export function templateOutline(p: FormPayload): {
	steps: OutlineStep[];
	endings: { title: string; when: string }[];
} {
	const steps = buildPages(p.fields).map((pg, i) => ({
		title: pg.marker?.label || `Etapa ${i + 1}`,
		when: conditionSummary(pg.marker?.condition, p.fields),
		questions: pg.questions.map((f) => ({
			label: fieldTitle(f),
			when: conditionSummary(f.condition, p.fields)
		}))
	}));
	const endings = [
		...p.endings.map((v) => ({
			title: v.ending.title ?? 'Tela final',
			when: conditionSummary(v.condition, p.fields)
		})),
		{ title: p.ending.title ?? 'Tela final', when: p.endings.length ? 'Para todos os outros' : '' }
	];
	return { steps, endings };
}
