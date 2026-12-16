<script lang="ts">
	import type { Answers } from '#lib/conditions.ts';
	import type { Ending } from '#lib/ending.ts';
	import type { Field } from '#lib/forms.ts';
	import { clientErrors } from '#lib/responses.ts';
	import EndingScreen from '../EndingScreen.svelte';
	import PagedForm from '../PagedForm.svelte';

	let {
		title,
		description,
		fields,
		ending,
		screen = $bindable('form')
	}: {
		title: string;
		description: string;
		fields: Field[];
		ending: Ending;
		/** Which screen is shown; the editor switches to 'ending' while editing it. */
		screen?: 'form' | 'ending';
	} = $props();

	let answers = $state<Answers>({});
	let errors = $state<Record<string, string>>({});
	// Bumped by "Recomeçar" to restart from the first page.
	let runKey = $state(0);

	function reset() {
		answers = {};
		errors = {};
		screen = 'form';
		runKey++;
	}

	// Runs the same checks as the public page, then shows the ending (nothing is sent).
	function submit() {
		errors = clientErrors(fields, answers);
		if (Object.keys(errors).length === 0) screen = 'ending';
	}

	const tabClass = (active: boolean) =>
		`rounded-md px-2.5 py-0.5 ${active ? 'bg-white shadow-sm' : 'text-gray-600'}`;
</script>

<div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
	<div class="mb-4 flex items-center justify-between gap-2 text-sm">
		<div
			class="flex rounded-lg bg-gray-100 p-0.5"
			role="tablist"
			aria-label="Tela da pré-visualização"
		>
			<button
				role="tab"
				aria-selected={screen === 'form'}
				class={tabClass(screen === 'form')}
				onclick={() => (screen = 'form')}
			>
				Formulário
			</button>
			<button
				role="tab"
				aria-selected={screen === 'ending'}
				class={tabClass(screen === 'ending')}
				onclick={() => (screen = 'ending')}
			>
				Tela final
			</button>
		</div>
		<button type="button" onclick={reset} class="shrink-0 text-gray-500 hover:text-gray-800">
			Recomeçar
		</button>
	</div>

	{#if screen === 'ending'}
		<div class="py-4">
			<EndingScreen {ending} formTitle={title || 'Sem título'} preview onanother={reset} />
		</div>
	{:else}
		<div class="mb-6">
			<h2 class="text-xl font-semibold text-gray-900">{title || 'Sem título'}</h2>
			{#if description}<p class="mt-1 whitespace-pre-line text-gray-600">{description}</p>{/if}
		</div>

		{#key runKey}
			<PagedForm {fields} bind:answers {errors} onsubmit={submit} />
		{/key}
	{/if}

	<p class="mt-6 border-t border-gray-100 pt-4 text-xs text-gray-400">
		Pré-visualização: as respostas aqui não são enviadas.
	</p>
</div>
