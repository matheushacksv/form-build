<script lang="ts">
	import { pathOptions } from '#lib/flow-edit.ts';
	import type { Field } from '#lib/forms.ts';

	// "Criar um caminho para cada opção": which options get a path, and whether each
	// path also gets its own final screen.
	let {
		field,
		done,
		oncancel,
		onconfirm
	}: {
		field: Field;
		/** Option values that already have a path after this question's etapa. */
		done: string[];
		oncancel: () => void;
		onconfirm: (values: string[], withEndings: boolean) => void;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	const options = $derived(pathOptions(field));
	const missing = $derived(options.filter((o) => !done.includes(o.value)));
	let unchecked = $state<string[]>([]);
	let withEndings = $state(false);
	const picked = $derived(missing.filter((o) => !unchecked.includes(o.value)).map((o) => o.value));

	$effect(() => {
		if (dialog && !dialog.open) dialog.showModal();
	});
</script>

<dialog
	bind:this={dialog}
	aria-labelledby="paths-title"
	oncancel={(e) => {
		e.preventDefault();
		oncancel();
	}}
	onclick={(e) => {
		if (e.target === dialog) oncancel();
	}}
	class="m-auto w-[calc(100%-2rem)] max-w-md rounded-[14px] border border-gray-200 bg-white p-0 text-gray-900 shadow-[0_20px_48px_rgba(0,0,0,0.18)] backdrop:bg-black/50 backdrop:backdrop-blur-[2px]"
>
	<div class="p-6">
		<h2 id="paths-title" class="text-lg font-semibold tracking-tight">
			Criar um caminho para cada opção
		</h2>
		{#if done.length}
			<p class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900">
				Já existem caminhos para esta pergunta.
				{missing.length
					? 'Marque abaixo só as opções que ainda não têm um.'
					: 'Todas as opções já têm um caminho.'}
			</p>
		{:else}
			<p class="mt-2 text-sm text-gray-600">
				Cria uma etapa diferente para cada resposta, logo depois desta etapa.
			</p>
		{/if}
		<fieldset class="mt-4 space-y-1">
			<legend class="text-sm font-medium text-gray-800">Criar um caminho para:</legend>
			{#each options as o (o.value)}
				{@const exists = done.includes(o.value)}
				<label class="flex items-center gap-2 text-sm {exists ? 'text-gray-400' : 'text-gray-800'}">
					<input
						type="checkbox"
						class="rounded border-gray-300 text-brand-600"
						disabled={exists}
						checked={!exists && !unchecked.includes(o.value)}
						onchange={(e) =>
							(unchecked = e.currentTarget.checked
								? unchecked.filter((v) => v !== o.value)
								: [...unchecked, o.value])}
					/>
					{o.label}{exists ? ' (já tem caminho)' : ''}
				</label>
			{/each}
		</fieldset>
		<label class="mt-4 flex items-start gap-2 text-sm text-gray-800">
			<input
				type="checkbox"
				bind:checked={withEndings}
				class="mt-0.5 rounded border-gray-300 text-brand-600"
			/>
			<span>
				Também criar uma tela final para cada caminho
				<span class="block text-xs text-gray-500">
					Cada caminho termina na sua própria tela final. Quem seguir um caminho não vê as etapas
					que vêm depois dele.
				</span>
			</span>
		</label>
		<div class="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
			<button
				type="button"
				onclick={oncancel}
				class="min-h-11 rounded-[10px] border border-gray-300 px-4 text-sm font-medium text-gray-700 hover:bg-gray-100"
			>
				Cancelar
			</button>
			<button
				type="button"
				disabled={picked.length === 0}
				onclick={() => onconfirm(picked, withEndings)}
				class="min-h-11 rounded-[10px] bg-brand-600 px-4 text-sm font-bold text-white hover:bg-brand-700 disabled:opacity-50"
			>
				Criar {picked.length === 1 ? 'caminho' : 'caminhos'}
			</button>
		</div>
	</div>
</dialog>
