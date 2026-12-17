<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { visibleFieldIds, visiblePages, type Answers } from '#lib/conditions.ts';
	import type { Settings } from '#lib/design.ts';
	import type { Field } from '#lib/forms.ts';
	import { clientErrors } from '#lib/responses.ts';
	import { buildSteps } from '#lib/steps.ts';
	import FormFields from './FormFields.svelte';

	// Walks a (possibly multi-page) form one page at a time. Hidden pages are skipped
	// as answers change. Without onsubmit it is a preview and has no submit button.
	let {
		fields,
		settings = {},
		answers = $bindable(),
		errors = {},
		disabled = false,
		submitting = false,
		onsubmit
	}: {
		fields: Field[];
		settings?: Settings;
		answers: Answers;
		/** Errors from the parent (client required check or API); the page with the first one is shown. */
		errors?: Record<string, string>;
		disabled?: boolean;
		submitting?: boolean;
		onsubmit?: () => void;
	} = $props();

	let visible = $derived(visibleFieldIds(fields, answers));
	let pages = $derived(
		visiblePages(buildSteps(fields, settings.layout === 'one_per_screen'), visible)
	);
	let onePerScreen = $derived(settings.layout === 'one_per_screen');
	let nextLabel = $derived(settings.next_label?.trim() || 'Próximo');
	let backLabel = $derived(settings.back_label?.trim() || 'Voltar');
	let submitLabel = $derived(settings.submit_label?.trim() || 'Enviar');

	let currentKey = $state<string | null>(null);
	let index = $derived(
		Math.max(
			0,
			pages.findIndex((p) => p.key === currentKey)
		)
	);
	let current = $derived(pages[index]);
	let isLast = $derived(index >= pages.length - 1);

	// Errors raised by "Próximo" on the current page.
	let pageErrors = $state<Record<string, string>>({});
	// Answers when the errors appeared: an error hides once its answer changes.
	let answersAtError = $state<Answers>({});
	let allErrors = $derived({ ...errors, ...pageErrors });
	let shownErrors = $derived(
		Object.fromEntries(
			Object.entries(allErrors).filter(
				([id]) => JSON.stringify(answers[id]) === JSON.stringify(answersAtError[id])
			)
		)
	);

	let topEl: HTMLDivElement | undefined = $state();
	let stepEl: HTMLDivElement | undefined = $state();

	function goTo(i: number) {
		currentKey = pages[i]?.key ?? null;
		pageErrors = {};
		topEl?.scrollIntoView({ block: 'start', behavior: 'smooth' });
		// Scoped to this form: the builder may render other inputs on the same page.
		void tick().then(() =>
			stepEl?.querySelector<HTMLElement>('input:not([type=hidden]), textarea, select')?.focus()
		);
	}

	// When the parent reports errors, remember the answers and show the first page with one.
	$effect(() => {
		const ids = Object.keys(errors);
		if (ids.length === 0) return;
		// Only `errors` should re-run this; reading answers here would re-snapshot on
		// every keystroke and keep the errors visible after the user fixed them.
		untrack(() => {
			answersAtError = $state.snapshot(answers);
			const i = pages.findIndex((p) => p.questions.some((q) => ids.includes(q.id)));
			if (i >= 0) currentKey = pages[i].key;
		});
	});

	function next() {
		if (!current) return;
		const ids = new Set(current.questions.map((q) => q.id));
		const missing = Object.fromEntries(
			Object.entries(clientErrors(fields, answers)).filter(([id]) => ids.has(id))
		);
		if (Object.keys(missing).length) {
			pageErrors = missing;
			answersAtError = $state.snapshot(answers);
			return;
		}
		goTo(index + 1);
	}

	function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (!isLast) next();
		else onsubmit?.();
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key !== 'Enter' || event.defaultPrevented || event.isComposing) return;
		const target = event.target;
		if (!(target instanceof HTMLElement) || target instanceof HTMLTextAreaElement) return;
		if (target instanceof HTMLButtonElement || target.closest('button')) return;
		event.preventDefault();
		if (!submitting) handleSubmit(new SubmitEvent('submit', { cancelable: true }));
	}
</script>

<div bind:this={topEl} class="scroll-mt-24"></div>

{#if pages.length === 0}
	<p class="text-gray-500">Adicione perguntas para ver o formulário.</p>
{:else if current}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<form onsubmit={handleSubmit} onkeydown={handleKeydown} novalidate>
		{#if pages.length > 1 && !settings.hide_progress}
			<div class="mb-6">
				<div class="mb-1 flex justify-between text-xs text-gray-500">
					<span>{onePerScreen ? 'Pergunta' : 'Etapa'} {index + 1} de {pages.length}</span>
				</div>
				<div class="h-1.5 overflow-hidden rounded-full bg-gray-100">
					<div
						class="h-full rounded-(--fb-radius) bg-(--fb-primary) transition-all"
						style="width: {((index + 1) / pages.length) * 100}%"
					></div>
				</div>
			</div>
		{/if}

		{#if current.marker && (current.marker.label || current.marker.description)}
			<div class="mb-6">
				{#if current.marker.label}
					<h2 class="text-lg font-semibold text-gray-900">{current.marker.label}</h2>
				{/if}
				{#if current.marker.description}
					<p class="mt-1 whitespace-pre-line text-gray-600">{current.marker.description}</p>
				{/if}
			</div>
		{/if}

		<div bind:this={stepEl}>
			<FormFields
				fields={current.questions}
				{visible}
				bind:answers
				errors={shownErrors}
				{disabled}
			/>
		</div>

		<div class="mt-8 flex items-center gap-3">
			{#if index > 0}
				<button
					type="button"
					onclick={() => goTo(index - 1)}
					disabled={submitting}
					class="rounded-(--fb-radius) border border-gray-300 px-4 py-2.5 text-sm hover:bg-gray-50 disabled:opacity-50"
				>
					{backLabel}
				</button>
			{/if}
			{#if !isLast}
				<button
					type="submit"
					class="rounded-(--fb-radius) bg-(--fb-primary) px-4 py-2.5 font-semibold text-(--fb-on-primary) hover:bg-(--fb-primary-hover)"
				>
					{nextLabel}
				</button>
			{:else if onsubmit}
				<button
					type="submit"
					disabled={submitting}
					class="rounded-(--fb-radius) bg-(--fb-primary) px-4 py-2.5 font-semibold text-(--fb-on-primary) hover:bg-(--fb-primary-hover) disabled:opacity-50"
				>
					{submitting ? 'Enviando…' : submitLabel}
				</button>
			{:else}
				<span class="text-sm text-gray-400">Fim do formulário</span>
			{/if}
		</div>
	</form>
{/if}
