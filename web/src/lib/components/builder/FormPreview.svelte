<script lang="ts">
	import type { Answers } from '#lib/conditions.ts';
	import { clientErrors } from '#lib/responses.ts';
	import type { RunnerForm, Stage } from '#lib/runner.ts';
	import FormRunner from '../FormRunner.svelte';

	let {
		form,
		screen = $bindable('form')
	}: {
		/** Cleaned working copy (same shape as the public form). */
		form: RunnerForm;
		/** Shown screen; the editor switches it while a related card is open. */
		screen?: Stage;
	} = $props();

	let answers = $state<Answers>({});
	let errors = $state<Record<string, string>>({});
	// Bumped by "Recomeçar" to restart from the first page.
	let runKey = $state(0);

	function reset() {
		answers = {};
		errors = {};
		screen = form.welcome.enabled ? 'welcome' : 'form';
		runKey++;
	}

	// Runs the same checks as the public page, then shows the ending (nothing is sent).
	function submit() {
		errors = clientErrors(form.fields, answers);
		if (Object.keys(errors).length === 0) screen = 'ending';
	}

	let tabs = $derived<[Stage, string][]>([
		...(form.welcome.enabled ? [['welcome', 'Boas-vindas'] as [Stage, string]] : []),
		['form', 'Formulário'],
		['ending', 'Tela final']
	]);

	// Disabling the welcome screen while it is shown falls back to the form.
	$effect(() => {
		if (screen === 'welcome' && !form.welcome.enabled) screen = 'form';
	});
</script>

<div class="mb-3 flex items-center justify-between gap-2 text-sm">
	<div
		class="flex rounded-lg bg-gray-100 p-0.5"
		role="tablist"
		aria-label="Tela da pré-visualização"
	>
		{#each tabs as [key, label] (key)}
			<button
				role="tab"
				aria-selected={screen === key}
				class="rounded-md px-2.5 py-0.5 {screen === key ? 'bg-white shadow-sm' : 'text-gray-600'}"
				onclick={() => (screen = key)}
			>
				{label}
			</button>
		{/each}
	</div>
	<button type="button" onclick={reset} class="shrink-0 text-gray-500 hover:text-gray-800">
		Recomeçar
	</button>
</div>

{#key runKey}
	<FormRunner
		{form}
		bind:answers
		bind:stage={screen}
		{errors}
		preview
		onsubmit={submit}
		onrestart={reset}
	/>
{/key}

<p class="mt-3 text-xs text-gray-400">Pré-visualização: as respostas aqui não são enviadas.</p>
