<script lang="ts">
	import { visibleFieldIds, type Answers } from '#lib/conditions.ts';
	import { bookingAllowed } from '#lib/booking.ts';
	import { pickEnding } from '#lib/ending.ts';
	import { computeScore } from '#lib/score.ts';
	import { pipeEnding, pipeFields } from '#lib/pipe.ts';
	import type { RunnerForm, Stage } from '#lib/runner.ts';
	import { buildSteps, trailingLoading, visibleSteps } from '#lib/steps.ts';
	import { themeTransition } from '#lib/theme.ts';
	import { prefersReducedMotion, stepIn } from '#lib/transitions.ts';
	import EndingScreen from './EndingScreen.svelte';
	import LoadingScreen from './LoadingScreen.svelte';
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
		bookingToken,
		onsubmit,
		onrestart,
		onstart,
		onstep,
		oninteract
	}: {
		form: RunnerForm;
		answers: Answers;
		stage: Stage;
		errors?: Record<string, string>;
		generalError?: string;
		submitting?: boolean;
		preview?: boolean;
		/** Token to book a meeting, answered by the server when this lead may book. */
		bookingToken?: string;
		onsubmit?: () => void;
		/** "Enviar outra resposta" on the ending screen. */
		onrestart?: () => void;
		/** Funnel analytics hooks (the builder preview leaves them unset). */
		onstart?: () => void;
		onstep?: (key: string) => void;
		oninteract?: () => void;
	} = $props();

	let transition = $derived(themeTransition(form.theme));
	const reduceMotion = prefersReducedMotion();

	// After "Começar" the first question gets focus, so typing and Enter work right away.
	let started = $state(false);

	// Placeholders like {nome} are filled from the current answers.
	let fields = $derived(pipeFields(form.fields, answers));
	let score = $derived(computeScore(form.settings?.scoring, form.fields, answers));
	let ending = $derived(
		pipeEnding(
			pickEnding(form.ending, form.endings, form.fields, answers, score),
			form.fields,
			answers
		)
	);

	let bookingPreview = $derived(preview && bookingAllowed(ending.booking, score));
	let hasEmail = $derived(form.fields.some((f) => f.type === 'email' && !!answers[f.id]));

	// A trailing loading screen plays between sending and the ending, only right after a
	// submit (opening the ending tab in the builder shows the ending at once). The
	// submission itself is never delayed.
	let trailing = $derived(
		trailingLoading(
			visibleSteps(
				buildSteps(fields, form.settings?.layout === 'one_per_screen'),
				visibleFieldIds(fields, answers)
			)
		)
	);
	let submittedNow = $state(false);
	let loadingDone = $state(false);
	let showLoading = $derived(
		stage === 'ending' && submittedNow && !loadingDone && trailing?.block !== undefined
	);
	$effect(() => {
		if (stage !== 'ending' && !submitting) {
			submittedNow = false;
			loadingDone = false;
		}
	});
	function send() {
		submittedNow = true;
		onsubmit?.();
	}
</script>

{#snippet intro()}
	<header class="mb-8">
		<h1
			class="{preview
				? 'text-2xl'
				: 'text-2xl sm:text-3xl'} leading-tight font-extrabold tracking-tight text-balance break-words text-(--fb-text)"
		>
			{form.title || 'Sem título'}
		</h1>
		{#if form.description}
			<p class="mt-3 leading-relaxed whitespace-pre-line text-(--fb-muted)">{form.description}</p>
		{/if}
	</header>
{/snippet}

<ThemeFrame theme={form.theme} {preview}>
	<!-- Welcome, form and ending screens enter with the theme transition too. -->
	{#key `${stage}|${transition}`}
		<div in:stepIn={{ kind: transition, reduce: reduceMotion }}>
			{#if stage === 'welcome'}
				<WelcomeScreen
					welcome={form.welcome}
					formTitle={form.title || 'Sem título'}
					onstart={() => {
						started = true;
						stage = 'form';
						onstart?.();
					}}
				/>
			{:else if stage === 'ending'}
				{#if showLoading && trailing?.block}
					<LoadingScreen block={trailing.block} ondone={() => (loadingDone = true)} />
				{:else}
					<EndingScreen
						{ending}
						formTitle={form.title || 'Sem título'}
						{preview}
						{bookingToken}
						{bookingPreview}
						{hasEmail}
						onanother={onrestart}
					/>
				{/if}
			{:else}
				{#if generalError}
					<p
						role="alert"
						class="mb-6 rounded-(--fb-radius) border border-(--fb-error-line) bg-(--fb-error-soft) px-4 py-3 text-sm text-(--fb-error)"
					>
						{generalError}
					</p>
				{/if}

				<PagedForm
					{intro}
					{transition}
					autofocus={started}
					{fields}
					settings={form.settings}
					bind:answers
					{errors}
					disabled={submitting}
					{submitting}
					onsubmit={onsubmit && send}
					{onstep}
					{oninteract}
				/>
			{/if}
		</div>
	{/key}
</ThemeFrame>
