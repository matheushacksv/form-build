<script lang="ts">
	import type { Field } from '#lib/forms.ts';

	// Hint under texts that support {id} piping, with the ids of earlier fields as chips.
	let {
		fields,
		oninsert
	}: {
		/** Fields whose answers can be inserted (page markers are ignored). */
		fields: Field[];
		/** Called with the placeholder, e.g. "{nome}", when a chip is clicked. */
		oninsert?: (placeholder: string) => void;
	} = $props();

	let usable = $derived(fields.filter((f) => f.type !== 'page'));
</script>

<p class="mt-1 text-xs text-gray-500">
	Use <code class="rounded bg-gray-100 px-1">{'{id}'}</code> para inserir a resposta de uma pergunta
	anterior.
	{#if usable.length === 0}
		Ainda não há perguntas anteriores.
	{/if}
</p>
{#if usable.length}
	<div class="mt-1 flex flex-wrap gap-1">
		{#each usable as f (f.id)}
			<button
				type="button"
				title={f.label}
				onclick={() => oninsert?.(`{${f.id}}`)}
				class="rounded-full border border-gray-200 bg-gray-50 px-2 py-0.5 font-mono text-xs text-gray-700 hover:bg-gray-100"
			>
				{`{${f.id}}`}
			</button>
		{/each}
	</div>
{/if}
