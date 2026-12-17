<script lang="ts">
	import { splitCandidates, splitOptions, type FlowPoint } from '#lib/flow-edit.ts';
	import type { Field } from '#lib/forms.ts';
	import MenuPopover from './MenuPopover.svelte';

	// The "+" on the flow map: what to add at this spot.
	let {
		fields,
		point,
		allowEnd,
		label = 'Adicionar aqui',
		active = false,
		onpage,
		onsplit,
		onend
	}: {
		fields: Field[];
		point: FlowPoint;
		/** "Encerrar aqui" makes sense on a branch and at the end of the flow. */
		allowEnd: boolean;
		label?: string;
		/** Highlighted by the path simulator. */
		active?: boolean;
		onpage: () => void;
		onsplit: (questionId: string, values: string[]) => void;
		onend: () => void;
	} = $props();

	let step = $state<'choose' | 'split'>('choose');
	let questionId = $state('');
	let picked = $state<string[]>([]);

	function startSplit(candidates: Field[]) {
		step = 'split';
		pickQuestion(candidates[0]);
	}
	function pickQuestion(f: Field | undefined) {
		questionId = f?.id ?? '';
		picked = f ? splitOptions(f).map((o) => o.value) : [];
	}
	function toggle(value: string, on: boolean) {
		picked = on ? [...picked, value] : picked.filter((v) => v !== value);
	}

	const item =
		'block w-full rounded-lg px-3 py-2 text-left hover:bg-brand-50 focus-visible:bg-brand-50 focus-visible:outline-2 focus-visible:outline-brand-500';
</script>

<MenuPopover
	{label}
	role="dialog"
	onopen={() => (step = 'choose')}
	triggerClass="flex size-7 shrink-0 items-center justify-center rounded-full border bg-white text-base leading-none text-brand-800 shadow-sm hover:border-brand-500 hover:bg-brand-50 focus-visible:outline-2 focus-visible:outline-brand-500 {active
		? 'border-brand-500'
		: 'border-gray-300'}"
>
	{#snippet trigger()}
		<span aria-hidden="true">+</span>
	{/snippet}
	{#snippet children(close: (refocus?: boolean) => void)}
		{#if step === 'choose'}
			<p class="px-3 pt-1 pb-1 text-xs font-semibold tracking-wide text-gray-500 uppercase">
				O que você quer adicionar aqui?
			</p>
			<button
				type="button"
				class={item}
				onclick={() => {
					close();
					onpage();
				}}
			>
				<span class="block text-sm font-semibold text-gray-900">Nova etapa</span>
				<span class="block text-xs text-gray-600">
					Uma tela com perguntas para todos que passam por aqui.
				</span>
			</button>
			<button type="button" class={item} onclick={() => startSplit(splitCandidates(fields, point))}>
				<span class="block text-sm font-semibold text-gray-900">Dividir o caminho</span>
				<span class="block text-xs text-gray-600">
					Mostrar telas diferentes conforme uma resposta.
				</span>
			</button>
			{#if allowEnd}
				<button
					type="button"
					class={item}
					onclick={() => {
						close();
						onend();
					}}
				>
					<span class="block text-sm font-semibold text-gray-900">Encerrar aqui</span>
					<span class="block text-xs text-gray-600">
						Mostrar uma tela final para quem chegou por este caminho.
					</span>
				</button>
			{/if}
		{:else}
			{@const candidates = splitCandidates(fields, point)}
			{@const current = candidates.find((c) => c.id === questionId)}
			<div class="space-y-3 p-1">
				<button
					type="button"
					class="text-xs text-brand-800 underline"
					onclick={() => (step = 'choose')}
				>
					← Voltar
				</button>
				{#if candidates.length === 0}
					<p class="text-sm text-gray-700">
						Adicione antes uma pergunta de escolha (escolha única, múltipla escolha ou sim/não) para
						poder dividir o caminho.
					</p>
				{:else}
					<label class="block text-sm font-medium text-gray-800">
						Qual pergunta decide o caminho?
						<select
							class="mt-1 w-full rounded-lg border-gray-300 text-sm"
							value={questionId}
							onchange={(e) => pickQuestion(candidates.find((c) => c.id === e.currentTarget.value))}
						>
							{#each candidates as c (c.id)}
								<option value={c.id}>{c.label || c.id}</option>
							{/each}
						</select>
					</label>
					{#if current}
						<fieldset>
							<legend class="text-sm font-medium text-gray-800">Criar um caminho para:</legend>
							{#each splitOptions(current) as o (o.value)}
								<label class="mt-1 flex items-center gap-2 text-sm text-gray-800">
									<input
										type="checkbox"
										class="rounded border-gray-300 text-brand-600"
										checked={picked.includes(o.value)}
										onchange={(e) => toggle(o.value, e.currentTarget.checked)}
									/>
									{o.label}
								</label>
							{/each}
						</fieldset>
					{/if}
					<button
						type="button"
						disabled={picked.length === 0}
						class="w-full rounded-lg bg-brand-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50"
						onclick={() => {
							const id = questionId;
							const values = picked;
							close();
							onsplit(id, values);
						}}
					>
						Criar {picked.length === 1 ? 'caminho' : 'caminhos'}
					</button>
				{/if}
			</div>
		{/if}
	{/snippet}
</MenuPopover>
