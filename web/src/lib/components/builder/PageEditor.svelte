<script lang="ts">
	import type { EditorField, Field } from '#lib/forms.ts';
	import ConditionEditor from './ConditionEditor.svelte';
	import EffectPicker from './EffectPicker.svelte';
	import VariablesHint from './VariablesHint.svelte';

	// Card for a page marker: starts a new step of the form.
	let {
		field = $bindable(),
		pageNumber,
		index,
		total,
		candidates,
		errors = [],
		expanded,
		conditionText = '',
		embedded = false,
		ontoggle,
		onlabelinput,
		onmove,
		onremove
	}: {
		field: EditorField;
		pageNumber: number;
		index: number;
		total: number;
		candidates: Field[];
		errors?: string[];
		expanded: boolean;
		conditionText?: string;
		/** Inside the map's side panel: no header, always open. */
		embedded?: boolean;
		ontoggle: () => void;
		onlabelinput: () => void;
		onmove: (delta: -1 | 1) => void;
		onremove: () => void;
	} = $props();

	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
	const smallButton =
		'rounded px-2 py-1 text-sm text-brand-800 hover:bg-brand-100 disabled:opacity-30 disabled:hover:bg-transparent';
</script>

<section
	id="field-{field._key}"
	class="scroll-mt-24 rounded-xl border-2 bg-brand-50/60 {errors.length
		? 'border-red-300'
		: 'border-brand-200'}"
>
	{#if !embedded}<div class="flex items-start gap-2 p-3">
			<button
				type="button"
				onclick={ontoggle}
				aria-expanded={expanded}
				class="min-w-0 flex-1 rounded-lg px-1 text-left"
			>
				<p class="text-xs font-semibold tracking-wide text-brand-800 uppercase">
					Etapa {pageNumber}
				</p>
				{#if field.label}
					<p class="truncate font-medium text-gray-900">{field.label}</p>
				{:else}
					<p class="text-sm text-gray-400 italic">Sem título</p>
				{/if}
				<div class="mt-1 flex flex-wrap gap-1.5 text-xs">
					{#if conditionText}
						<span class="max-w-full truncate rounded bg-white px-1.5 py-0.5 text-brand-800">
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
					aria-label="Mover etapa para cima"
				>
					↑
				</button>
				<button
					type="button"
					class={smallButton}
					disabled={index === total - 1}
					onclick={() => onmove(1)}
					aria-label="Mover etapa para baixo"
				>
					↓
				</button>
				<button
					type="button"
					class={smallButton}
					onclick={ontoggle}
					aria-label={expanded ? 'Recolher etapa' : 'Editar etapa'}
				>
					{expanded ? '▲' : '▼'}
				</button>
			</div>
		</div>{/if}

	{#if expanded || embedded}
		<div class="space-y-3 {embedded ? 'p-4' : 'border-t border-brand-100 p-4'}">
			<input
				type="text"
				bind:value={field.label}
				oninput={onlabelinput}
				placeholder="Título da etapa (opcional)"
				class="{inputClass} font-medium"
				aria-label="Título da etapa {pageNumber}"
			/>
			<VariablesHint
				fields={candidates}
				oninsert={(p) => {
					field.label = (field.label ?? '') + p;
					onlabelinput();
				}}
			/>
			<textarea
				bind:value={field.description}
				rows="2"
				placeholder="Texto de introdução (opcional)"
				class={inputClass}
				aria-label="Descrição da etapa {pageNumber}"></textarea>
			<p class="text-xs text-gray-500">
				As perguntas abaixo desta etapa, até a próxima etapa, aparecem juntas em uma página.
			</p>

			<EffectPicker bind:effect={field.effect} label="Efeito ao abrir a etapa" />

			<div class="border-t border-brand-100 pt-3">
				<ConditionEditor
					bind:condition={field.condition}
					{candidates}
					label="Mostrar esta etapa só em certas condições"
				/>
			</div>

			{#if errors.length}
				<ul role="alert" class="space-y-1 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
					{#each errors as e, ei (ei)}<li>{e}</li>{/each}
				</ul>
			{/if}

			<div class="flex justify-end border-t border-brand-100 pt-3">
				<button
					type="button"
					class="rounded px-2 py-1 text-sm text-red-600 hover:bg-red-50"
					onclick={onremove}
				>
					Remover etapa
				</button>
			</div>
		</div>
	{/if}
</section>
