<script lang="ts">
	import { blockLabel } from '#lib/blocks.ts';
	import { fieldTitle, type EditorField, type Field } from '#lib/forms.ts';
	import BlockEditor from './BlockEditor.svelte';
	import ConditionEditor from './ConditionEditor.svelte';

	// Card of a content block: same layout as FieldEditor, without number, required or id.
	let {
		field = $bindable(),
		index,
		total,
		candidates,
		errors = [],
		expanded,
		conditionText = '',
		ontoggle,
		onmove,
		onduplicate,
		onremove
	}: {
		field: EditorField;
		index: number;
		total: number;
		candidates: Field[];
		errors?: string[];
		expanded: boolean;
		conditionText?: string;
		ontoggle: () => void;
		onmove: (delta: -1 | 1) => void;
		onduplicate: () => void;
		onremove: () => void;
	} = $props();

	const smallButton =
		'rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-30 disabled:hover:bg-transparent';
</script>

<article
	id="field-{field._key}"
	class="scroll-mt-24 rounded-xl border bg-white shadow-sm {errors.length
		? 'border-red-300'
		: expanded
			? 'border-brand-300 ring-1 ring-brand-200'
			: 'border-gray-200'}"
>
	<div class="flex items-start gap-2 p-3">
		<button
			type="button"
			onclick={ontoggle}
			aria-expanded={expanded}
			class="min-w-0 flex-1 rounded-lg px-1 text-left"
		>
			<p class="truncate font-medium text-gray-900">{fieldTitle(field)}</p>
			<div class="mt-1 flex flex-wrap gap-1.5 text-xs">
				<span class="rounded bg-gray-100 px-1.5 py-0.5 text-gray-600">
					{field.block ? blockLabel(field.block.kind) : 'Conteúdo'}
				</span>
				{#if conditionText}
					<span class="max-w-full truncate rounded bg-brand-50 px-1.5 py-0.5 text-brand-800">
						Aparece se {conditionText}
					</span>
				{/if}
				{#if errors.length}
					<span class="rounded bg-red-50 px-1.5 py-0.5 text-red-700">
						{errors.length}
						{errors.length === 1 ? 'problema' : 'problemas'}
					</span>
				{/if}
			</div>
		</button>
		<div class="flex shrink-0 items-center">
			<button
				type="button"
				class={smallButton}
				disabled={index === 0}
				onclick={() => onmove(-1)}
				aria-label="Mover para cima"
			>
				↑
			</button>
			<button
				type="button"
				class={smallButton}
				disabled={index === total - 1}
				onclick={() => onmove(1)}
				aria-label="Mover para baixo"
			>
				↓
			</button>
			<button
				type="button"
				class={smallButton}
				onclick={ontoggle}
				aria-label={expanded ? 'Recolher conteúdo' : 'Editar conteúdo'}
			>
				{expanded ? '▲' : '▼'}
			</button>
		</div>
	</div>

	{#if expanded}
		<div class="border-t border-gray-100 p-4">
			{#if field.block}
				<BlockEditor bind:block={field.block} {candidates} />
			{/if}

			<div class="mt-3 border-t border-gray-100 pt-3">
				<ConditionEditor
					bind:condition={field.condition}
					{candidates}
					label="Mostrar este conteúdo só em certas condições"
				/>
				{#if field.block?.kind === 'result'}
					<p class="mt-2 text-xs text-gray-500">
						Dica: crie vários resultados e use a condição para mostrar um diferente para cada
						resposta.
					</p>
				{/if}
			</div>

			{#if errors.length}
				<ul role="alert" class="mt-3 space-y-1 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
					{#each errors as e, ei (ei)}<li>{e}</li>{/each}
				</ul>
			{/if}

			<div class="mt-4 flex justify-end gap-1 border-t border-gray-100 pt-3">
				<button type="button" class={smallButton} onclick={onduplicate}>Duplicar</button>
				<button type="button" class="{smallButton} text-red-600 hover:bg-red-50" onclick={onremove}>
					Excluir
				</button>
			</div>
		</div>
	{/if}
</article>
