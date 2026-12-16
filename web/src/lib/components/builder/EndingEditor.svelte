<script lang="ts">
	import type { Ending, EndingVariant } from '#lib/ending.ts';
	import { conditionSummary, type Field } from '#lib/forms.ts';
	import ConditionEditor from './ConditionEditor.svelte';
	import EndingFields from './EndingFields.svelte';

	let {
		ending = $bindable(),
		endings = $bindable(),
		fields,
		expanded,
		errors = [],
		variantProblems = [],
		ontoggle
	}: {
		ending: Ending;
		endings: EndingVariant[];
		fields: Field[];
		expanded: boolean;
		errors?: string[];
		variantProblems?: string[];
		ontoggle: () => void;
	} = $props();
	let candidates = $derived(fields.filter((field) => field.type !== 'page'));
	let openVariants = $state(new Set<number>());
	function variantErrors(index: number): string[] {
		return variantProblems
			.filter((problem) => problem.startsWith(`endings[${index}].`))
			.map((problem) => {
				const match = /^endings\[\d+\]\.(?:ending\.)?([^:]+): (.*)$/.exec(problem);
				if (!match) return problem;
				const [, path, message] = match;
				if (path.startsWith('condition')) {
					if (message === 'at least one rule is required')
						return 'Adicione ao menos uma regra à condição.';
					if (message.includes('a page, not a question'))
						return 'Escolha uma pergunta, não uma etapa.';
					if (message.includes('defined before this one')) return 'A pergunta da regra não existe.';
					if (message.includes('not supported for'))
						return 'O operador não combina com o tipo da pergunta.';
					if (message.includes('option values')) return 'Escolha uma opção válida da pergunta.';
					if (message.includes('non-empty string')) return 'Informe um texto para a regra.';
					if (message.includes('must be a number')) return 'Informe um número para a regra.';
					if (message.includes('date string')) return 'Informe uma data válida para a regra.';
					if (message.includes('must be true or false')) return 'Escolha marcada ou desmarcada.';
					if (message.includes('must be omitted')) return 'Remova o valor desta regra.';
					if (message.includes('must be "all" or "any"')) return 'Escolha como combinar as regras.';
					if (message.includes('at most')) return 'A condição excede o limite de regras.';
					return 'Revise a condição desta tela.';
				}
				return (
					(
						{
							redirect_url: 'Informe um endereço completo para o redirecionamento.',
							button_url: 'Link do botão inválido.',
							button: 'Preencha o texto e o link do botão ou deixe ambos vazios.',
							image_url: 'Imagem inválida.',
							video_url: 'Link do vídeo inválido.',
							title: 'O título da tela final é longo demais.',
							message: 'A mensagem da tela final é longa demais.'
						} as Record<string, string>
					)[path] ?? `${path}: ${message}`
				);
			});
	}
	function move(index: number, delta: -1 | 1) {
		const next = index + delta;
		if (next < 0 || next >= endings.length) return;
		[endings[index], endings[next]] = [endings[next], endings[index]];
	}
	let summary = $derived(
		ending.type === 'redirect'
			? ending.redirect_url
				? `Redireciona para ${ending.redirect_url}`
				: 'Redirecionamento'
			: ending.title ||
				  ending.message ||
				  ending.image_url ||
				  ending.video_url ||
				  ending.button_url ||
				  ending.hide_submit_another
				? 'Mensagem personalizada'
				: 'Padrão da plataforma'
	);
</script>

<div id="ending-editor" class="space-y-3 rounded-xl border border-gray-200 bg-white shadow-sm">
	{#each endings as variant, i (i)}
		{@const problems = variantErrors(i)}
		<section class="rounded-xl border {problems.length ? 'border-red-300' : 'border-gray-200'}">
			<div class="flex items-center gap-2 p-3">
				<button
					type="button"
					class="min-w-0 flex-1 text-left"
					aria-expanded={openVariants.has(i)}
					onclick={() => (openVariants.has(i) ? openVariants.delete(i) : openVariants.add(i))}
				>
					<span class="block truncate font-medium">
						Tela condicional {i + 1}: {conditionSummary(variant.condition, fields) ||
							'Sem condição'}
					</span>
					{#if problems.length}<span class="text-xs text-red-700">
							{problems.length}
							{problems.length === 1 ? 'problema' : 'problemas'}
						</span>{/if}
				</button>
				<button
					type="button"
					disabled={i === 0}
					aria-label="Mover tela para cima"
					onclick={() => move(i, -1)}
				>
					↑
				</button>
				<button
					type="button"
					disabled={i === endings.length - 1}
					aria-label="Mover tela para baixo"
					onclick={() => move(i, 1)}
				>
					↓
				</button>
				<button
					type="button"
					aria-label="Remover tela condicional"
					onclick={() => endings.splice(i, 1)}
				>
					Remover
				</button>
			</div>
			{#if openVariants.has(i)}
				<div class="space-y-3 border-t p-4">
					<ConditionEditor
						bind:condition={variant.condition}
						{candidates}
						label="Mostrar esta tela quando…"
					/>
					<EndingFields bind:ending={variant.ending} {fields} errors={problems} />
				</div>
			{/if}
		</section>
	{/each}
	<button
		type="button"
		class="px-4 py-2 text-indigo-700"
		onclick={() => {
			endings.push({ condition: { logic: 'all', rules: [] }, ending: {} });
			openVariants.add(endings.length - 1);
		}}
	>
		+ Tela condicional
	</button>
	<section
		class="rounded-xl border {errors.length
			? 'border-red-300'
			: expanded
				? 'border-indigo-300'
				: 'border-gray-200'}"
	>
		<button
			type="button"
			onclick={ontoggle}
			aria-expanded={expanded}
			class="flex w-full items-start justify-between gap-3 p-4 text-left"
		>
			<span>
				<span class="block text-xs font-semibold text-emerald-700 uppercase">
					Tela padrão: quando nenhuma condição combina
				</span><span class="block truncate text-sm text-gray-700">
					{summary}
				</span>{#if errors.length}<span class="text-xs text-red-700">
						{errors.length}
						{errors.length === 1 ? 'problema' : 'problemas'}
					</span>{/if}
			</span>
			<span aria-hidden="true">{expanded ? '▲' : '▼'}</span>
		</button>
		{#if expanded}<div class="border-t p-4">
				<EndingFields bind:ending {fields} {errors} />
			</div>{/if}
	</section>
</div>
