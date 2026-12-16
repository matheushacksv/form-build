<script lang="ts">
	import type { Answers } from '#lib/conditions.ts';
	import { pickEnding } from '#lib/ending.ts';
	import { pipeEnding, pipeFields } from '#lib/pipe.ts';
	import type { RunnerForm, Stage } from '#lib/runner.ts';
	import EndingScreen from './EndingScreen.svelte';
	import PagedForm from './PagedForm.svelte';
	import ThemeFrame from './ThemeFrame.svelte';
	import WelcomeScreen from './WelcomeScreen.svelte';

	// Everything a respondent sees, shared by the public page and the builder preview:
	// theme frame, welcome screen, the (paged) form and the matching ending.
	// The parent owns submission and decides when to move to 'ending'.
	let {
		form,
		answers = $bindable(),
		stage = $bindable(),
		errors = {},
		generalError = '',
		submitting = false,
		preview = false,
		onsubmit,
		onrestart
	}: {
		form: RunnerForm;
		answers: Answers;
		stage: Stage;
		errors?: Record<string, string>;
		generalError?: string;
		submitting?: boolean;
		preview?: boolean;
		onsubmit?: () => void;
		/** "Enviar outra resposta" on the ending screen. */
		onrestart?: () => void;
	} = $props();

	// Placeholders like {nome} are filled from the current answers.
	let fields = $derived(pipeFields(form.fields, answers));
	let ending = $derived(
		pipeEnding(pickEnding(form.ending, form.endings, form.fields, answers), form.fields, answers)
	);
</script>

<ThemeFrame theme={form.theme} {preview}>
	{#if stage === 'welcome'}
		<WelcomeScreen
			welcome={form.welcome}
			formTitle={form.title || 'Sem título'}
			onstart={() => (stage = 'form')}
		/>
	{:else if stage === 'ending'}
		<EndingScreen {ending} formTitle={form.title || 'Sem título'} {preview} onanother={onrestart} />
	{:else}
		<h1 class="{preview ? 'text-xl' : 'text-2xl'} font-semibold text-gray-900">
			{form.title || 'Sem título'}
		</h1>
		{#if form.description}
			<p class="mt-2 whitespace-pre-line text-gray-600">{form.description}</p>
		{/if}
		<p class="mt-4 mb-8 text-sm text-gray-500"><span class="text-red-600">*</span> Obrigatória</p>

		{#if generalError}
			<p role="alert" class="mb-6 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
				{generalError}
			</p>
		{/if}

		<PagedForm
			{fields}
			settings={form.settings}
			bind:answers
			{errors}
			disabled={submitting}
			{submitting}
			{onsubmit}
		/>
	{/if}
</ThemeFrame>
