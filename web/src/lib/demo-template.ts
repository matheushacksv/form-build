// "Apresentação da plataforma": a form that presents the tool by using it. Sent to the
// team as a guided tour, in three acts: what the lead feels, behind the scenes, opinion.
// Screenshots live in static/demo (example data).

import type { Block } from './blocks.ts';
import type { Condition, Field, Option } from './forms.ts';
import type { FormTemplate } from './templates.ts';

/** The API wants full links; tests and builds have no address, so they use production's. */
const ORIGIN =
	typeof location === 'undefined' || !location.origin.startsWith('http')
		? 'https://forms.grupoenriquecedor.com.br'
		: location.origin;
const shot = (name: string) => `${ORIGIN}/demo/${name}.jpg`;

const page = (id: string, label: string, extra: Partial<Field> = {}): Field => ({
	id,
	type: 'page',
	label,
	required: false,
	...extra
});
const ask = (
	id: string,
	type: Field['type'],
	label: string,
	extra: Partial<Field> = {}
): Field => ({
	id,
	type,
	label,
	required: true,
	...extra
});
const block = (id: string, b: Block, condition?: Condition): Field => ({
	id,
	type: 'block',
	label: '',
	required: false,
	block: b,
	...(condition ? { condition } : {})
});
const is = (field: string, value: string): Condition => ({
	logic: 'all',
	rules: [{ field, operator: 'equals', value }]
});
const opt = (value: string, icon: string, label: string, extra: Partial<Option> = {}): Option => ({
	value,
	label,
	icon,
	...extra
});
/** Page of one area: only who picked it gets there. */
const path = (area: string, title: string, items: string[]): Field[] => [
	page(`caminho_${area}`, title, {
		description: 'Só quem escolheu a sua área vê esta tela. Cada resposta pode abrir um caminho.',
		condition: is('area', area)
	}),
	block(`ideias_${area}`, {
		kind: 'benefits',
		title: 'Ideias para você usar já',
		items: items.map((i) => ({ title: i }))
	})
];

export const DEMO_TEMPLATE: FormTemplate = {
	id: 'apresentacao',
	name: 'Apresentação da plataforma',
	description:
		'Um passeio por tudo o que os formulários fazem. Publique e mande o link para a equipe conhecer.',
	payload: {
		title: 'Conheça o nosso criador de formulários',
		welcome: {
			enabled: true,
			title: 'Este formulário vai se apresentar para você',
			message:
				'Em vez de slides, você vai viver a experiência de quem responde. No caminho, mostramos o que acontece nos bastidores.\n\nSão uns 4 minutos. Pode responder à vontade.',
			button_label: 'Começar o passeio'
		},
		fields: [
			ask('origem', 'hidden', 'De onde veio o link', { required: false }),

			// ---------- act 1: what the lead feels ----------
			page('etapa_nome', 'Primeiro, um oi'),
			ask('nome', 'short_text', 'Como a gente te chama?', { placeholder: 'Seu primeiro nome' }),

			page('etapa_area', 'Prazer, {nome}!', {
				description: 'Viu? O formulário já usa o seu nome. Isso vale para qualquer resposta.'
			}),
			ask('area', 'single_choice', 'Qual é a sua área?', {
				description: 'A próxima tela muda conforme a sua escolha.',
				options: [
					opt('marketing', '📣', 'Marketing', { reaction: 'Boa! Então vamos falar de campanhas.' }),
					opt('vendas', '🤝', 'Vendas', { reaction: 'Ótimo! Vamos falar de leads prontos.' }),
					opt('atendimento', '💬', 'Atendimento', {
						reaction: 'Que bom! Vamos falar de ouvir o cliente.'
					}),
					opt('gestao', '📊', 'Gestão ou outra área', {
						reaction: 'Perfeito! Vamos falar de números.'
					})
				]
			}),

			...path('marketing', 'Para o marketing', [
				'Captação para anúncios, com as UTMs salvas sozinhas',
				'Pixel da Meta e API de Conversões contando cada envio',
				'Teste A/B no mesmo link para descobrir o que converte mais'
			]),
			...path('vendas', 'Para vendas', [
				'O lead vira negócio no Pipedrive, já com responsável',
				'Pontuação: você sabe quem está quente antes de ligar',
				'O lead marca a reunião sozinho, com link do Google Meet'
			]),
			...path('atendimento', 'Para o atendimento', [
				'Pesquisa de satisfação com nota, estrelas ou carinhas',
				'Quem deu nota baixa recebe outra pergunta, na hora',
				'Botão que abre o WhatsApp com a mensagem já escrita'
			]),
			...path('gestao', 'Para a gestão', [
				'Funil mostrando em qual tela as pessoas desistem',
				'Respostas em tabela, prontas para baixar em planilha',
				'A equipe toda no mesmo lugar, cada um com o seu acesso'
			]),

			page('etapa_notas', 'Perguntas que dão vontade de tocar', {
				description: 'Quanto menos digitação, mais gente chega até o fim.'
			}),
			ask('sentimento', 'number', 'Como você se sente preenchendo um formulário comum?', {
				display: 'faces',
				min: 1,
				max: 5
			}),
			ask('estrelas', 'number', 'E este aqui, até agora?', { display: 'stars', min: 1, max: 5 }),

			page('etapa_conta', 'Uma conta que se mexe com você', {
				description: 'Arraste as réguas e veja os números mudarem na hora.'
			}),
			ask('visitas', 'number', 'Quantas pessoas abrem a sua página por mês?', {
				display: 'slider',
				min: 500,
				max: 20000,
				step: 500
			}),
			ask('conversao', 'number', 'De cada 100, quantas deixam o contato?', {
				display: 'slider',
				min: 1,
				max: 40,
				step: 1
			}),
			block('leads_hoje', {
				kind: 'calculator',
				title: 'Hoje isso dá',
				calc: { field: 'visitas', steps: [{ op: 'percent', field: 'conversao' }] },
				suffix: ' leads por mês'
			}),
			block('leads_extra', {
				kind: 'calculator',
				title: 'Se mais 5 em cada 100 respondessem, você ganharia',
				calc: { field: 'visitas', steps: [{ op: 'percent', value: 5 }] },
				suffix: ' leads a mais por mês',
				text: 'É uma simulação. Serve para o lead enxergar o valor antes de falar com a gente.'
			}),

			page('etapa_efeitos', 'Agora a parte divertida'),
			ask('efeito', 'single_choice', 'Escolha uma comemoração', {
				description: 'Cada opção pode ter um efeito na tela. Volte e teste as outras!',
				options: [
					opt('confete', '🎊', 'Confete', { effect: { kind: 'confetti' } }),
					opt('dinheiro', '💸', 'Chuva de dinheiro', { effect: { kind: 'money' } }),
					opt('fogos', '🎆', 'Fogos', { effect: { kind: 'fireworks' } }),
					opt('foguetes', '🚀', 'Chuva de foguetes', { effect: { kind: 'emoji', emoji: '🚀' } })
				]
			}),

			page('etapa_campos', 'Campos que ajudam a acertar', {
				description: 'Tudo aqui é opcional. Brinque à vontade.'
			}),
			ask('email', 'email', 'Seu e-mail', {
				required: false,
				description: 'Escreva com erro, como maria@gmial.com. O formulário sugere a correção.'
			}),
			ask('whatsapp', 'phone', 'Seu WhatsApp', {
				required: false,
				default_country: 'BR',
				description: 'O número se formata sozinho, no Brasil e em outros países.'
			}),
			ask('data', 'date', 'Quando você quer colocar o seu primeiro formulário no ar?', {
				required: false
			}),

			page('etapa_confianca', 'Conteúdo entre as perguntas', {
				description: 'Dá para convencer no meio do caminho, sem mandar a pessoa para outra página.'
			}),
			block('porque', {
				kind: 'text',
				title: 'Por que isto ajuda?',
				text: 'Quem entende o valor antes de deixar o contato desiste menos. Este aviso é um bloco de texto em destaque.',
				highlight: true
			}),
			block('numeros', {
				kind: 'stats',
				title: 'O que você tem para montar',
				items: [
					{ title: '14', text: 'tipos de pergunta' },
					{ title: '10', text: 'blocos de conteúdo' },
					{ title: '4', text: 'efeitos na tela' },
					{ title: '4', text: 'transições entre telas' }
				]
			}),
			block('depoimento', {
				kind: 'testimonial',
				text: 'Aqui entra o que um cliente disse sobre vocês, com foto, nome e estrelas.',
				author: 'Depoimento de exemplo',
				author_role: 'Troque pelo de um cliente real',
				stars: 5
			}),

			// ---------- act 2: behind the scenes ----------
			page('etapa_mapa', 'Bastidores: como se monta', {
				description: 'Agora, o que só a nossa equipe vê.'
			}),
			block('mapa', {
				kind: 'media',
				title: 'Um mapa com o caminho de cada pessoa',
				text: 'Você cria etapas, abre caminhos e vê tudo desenhado. Também dá para começar de um modelo pronto. Este passeio é um deles.',
				image_url: shot('mapa')
			}),

			page('etapa_leads', 'Bastidores: cada lead já chega com nota'),
			block('respostas', {
				kind: 'media',
				title: 'Quente, morno ou frio',
				text: 'As suas respostas também estão somando pontos. No fim, você descobre a sua temperatura. Os dados da imagem são de exemplo.',
				image_url: shot('respostas')
			}),
			block('destino', {
				kind: 'benefits',
				title: 'Para onde o lead vai',
				items: [
					{ title: 'Pipedrive: pessoa, negócio, etapa e responsável' },
					{ title: 'Meta Ads: conversão enviada para a campanha' },
					{ title: 'Outros sistemas, por webhook' },
					{ title: 'Planilha, em um clique' }
				]
			}),

			page('etapa_resultados', 'Bastidores: o que funciona e o que não'),
			block('funil', {
				kind: 'media',
				title: 'Onde as pessoas desistem',
				text: 'O funil mostra a tela em que mais gente sai. É ali que vale a pena mexer.',
				image_url: shot('funil')
			}),
			block('teste_ab', {
				kind: 'media',
				title: 'Duas versões, um link',
				text: 'O teste A/B divide as visitas e avisa quando dá para confiar no resultado. Números de exemplo.',
				image_url: shot('teste-ab')
			}),

			page('etapa_duvidas', 'Dúvidas que sempre aparecem'),
			block('duvidas', {
				kind: 'faq',
				title: 'Toque para abrir',
				items: [
					{
						title: 'Preciso saber programar?',
						text: 'Não. Você escreve as perguntas, escolhe as cores e publica. O link sai na hora.'
					},
					{
						title: 'Funciona no celular?',
						text: 'Sim. Foi pensado para o celular primeiro, que é onde a maioria responde.'
					},
					{
						title: 'E se eu mudar o formulário depois de publicar?',
						text: 'As mudanças ficam em rascunho até você publicar de novo. As respostas antigas continuam ligadas à versão que a pessoa viu.'
					},
					{
						title: 'O lead consegue marcar uma reunião?',
						text: 'Sim. Na tela final pode aparecer uma agenda com os horários livres da equipe. A reunião entra no Pipedrive com o link do Google Meet. Dá para mostrar para todos ou só para os mais quentes.'
					}
				]
			}),

			// ---------- act 3: the team's opinion ----------
			page('etapa_brinde', 'Uma surpresa no caminho', { effect: { kind: 'emoji', emoji: '🎁' } }),
			block('brinde', {
				kind: 'gift',
				title: 'Raspe e descubra, {nome}',
				text: 'Você ganhou um modelo pronto: escolha um, troque os textos e publique hoje 🎉',
				play: 'scratch'
			}),

			page('etapa_opiniao', 'Agora é a sua vez, {nome}'),
			ask('favoritos', 'multiple_choice', 'O que você mais gostou?', {
				description: 'Pode marcar mais de uma.',
				options: [
					opt('caminhos', '🔀', 'Caminhos por resposta', { points: 5 }),
					opt('efeitos', '🎊', 'Efeitos e brinde', { points: 5 }),
					opt('calculadora', '🧮', 'Conta ao vivo', { points: 5 }),
					opt('pontuacao', '🔥', 'Pontuação do lead', { points: 10 }),
					opt('agenda', '📅', 'Agenda de reuniões', { points: 10 }),
					opt('teste', '🆚', 'Teste A/B', { points: 10 })
				]
			}),
			ask('uso', 'single_choice', 'Quando você usaria no seu trabalho?', {
				options: [
					opt('agora', '🔥', 'Já tenho uma ideia para esta semana', {
						points: 60,
						reaction: 'É isso! Bora colocar no ar.'
					}),
					opt('mes', '🌤️', 'Neste mês', { points: 30, reaction: 'Combinado!' }),
					opt('olhando', '👀', 'Por enquanto só estou olhando', {
						reaction: 'Tranquilo, o passeio é esse mesmo.'
					})
				]
			}),
			page('etapa_nota', 'Última parte: a sua opinião sincera'),
			ask('nota', 'number', 'De 0 a 10, quanto você recomendaria para um colega?', {
				display: 'nps',
				min: 0,
				max: 10
			}),
			ask('falta', 'long_text', 'O que faltou? O que você mudaria?', {
				required: false,
				placeholder: 'Pode ser sincero. Lemos tudo.'
			}),
			block('preparando', {
				kind: 'loading',
				title: 'Calculando a sua temperatura…',
				items: [
					{ title: 'Lendo as suas respostas' },
					{ title: 'Somando os pontos' },
					{ title: 'Escolhendo a sua tela final' }
				],
				seconds: 4
			}),
			page('etapa_resultado', 'Pronto, {nome}'),
			block('resumo', {
				kind: 'result',
				title: 'O seu resumo do passeio',
				text: 'Área: {area}\nO que mais gostou: {favoritos}\nQuando usaria: {uso}\nNota: {nota}\n\nEsta tela foi escrita com as suas respostas.'
			}),
			ask('piloto', 'checkbox', 'Quero ser uma das primeiras pessoas a testar', {
				required: false
			})
		],
		endings: [
			{
				condition: is('_score', 'hot'),
				ending: {
					title: '🔥 {nome}, você é um lead quente!',
					message:
						'As suas respostas somaram pontos e abriram esta tela. Quem respondeu diferente viu outra.\n\nCom um cliente de verdade, aqui apareceria a agenda para marcar a reunião na hora.\n\nObrigado pela opinião. Já pode criar o seu primeiro formulário.',
					effect: { kind: 'fireworks' }
				}
			},
			{
				condition: is('_score', 'warm'),
				ending: {
					title: '🌤️ {nome}, você é um lead morno',
					message:
						'As suas respostas somaram pontos e abriram esta tela. Quem respondeu diferente viu outra.\n\nCom um cliente de verdade, aqui poderia entrar um vídeo, um material ou o botão do WhatsApp.\n\nObrigado pela opinião!',
					effect: { kind: 'confetti' }
				}
			}
		],
		ending: {
			title: '❄️ {nome}, você é um lead frio. Por enquanto!',
			message:
				'As suas respostas somaram poucos pontos e abriram esta tela. Responda de novo com outras escolhas e veja a tela mudar.\n\nObrigado por fazer o passeio e deixar a sua opinião.'
		},
		settings: {
			progress_style: 'runner',
			progress_emoji: '🚀',
			progress_phrases: true,
			next_label: 'Continuar',
			submit_label: 'Ver minha temperatura',
			scoring: { warm: 30, hot: 60 }
		},
		theme: {}
	}
};
