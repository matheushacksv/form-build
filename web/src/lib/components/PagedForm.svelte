<script lang="ts">
	import { untrack } from 'svelte';
	import { buildPages, visibleFieldIds, visiblePages, type Answers } from '#lib/conditions.ts';
	import type { Settings } from '#lib/design.ts';
	import type { Field } from '#lib/forms.ts';
	import { clientErrors } from '#lib/responses.ts';
	import FormFields from './FormFields.svelte';

	// Walks a (possibly multi-page) form one page at a time. Hidden pages are skipped
	// as answers change. Without onsubmit it is a preview and has no submit button.
	// TODO(worker B): settings (one question per screen, Enter, button texts, progress).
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

	// svelte-ignore state_referenced_locally
	void settings;

	let visible = $derived(visibleFieldIds(fields, answers));
	let pages = $derived(visiblePages(buildPages(fields), visible));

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

	function goTo(i: number) {
		currentKey = pages[i]?.key ?? null;
		pageErrors = {};
		topEl?.scrollIntoView({ block: 'start', behavior: 'smooth' });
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
</script>

<div bind:this={topEl} class="scroll-mt-24"></div>

{#if pages.length === 0}
	<p class="text-gray-500">Adicione perguntas para ver o formulário.</p>
{:else if current}
	<form onsubmit={handleSubmit} novalidate>
		{#if pages.length > 1}
			<div class="mb-6">
				<div class="mb-1 flex justify-between text-xs text-gray-500">
					<span>Etapa {index + 1} de {pages.length}</span>
				</div>
				<div class="h-1.5 overflow-hidden rounded-full bg-gray-100">
					<div
						class="h-full rounded-full bg-indigo-500 transition-all"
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

		<FormFields fields={current.questions} {visible} bind:answers errors={shownErrors} {disabled} />

		<div class="mt-8 flex items-center gap-3">
			{#if index > 0}
				<button
					type="button"
					onclick={() => goTo(index - 1)}
					disabled={submitting}
					class="rounded-lg border border-gray-300 px-4 py-2.5 text-sm hover:bg-gray-50 disabled:opacity-50"
				>
					Voltar
				</button>
			{/if}
			{#if !isLast}
				<button
					type="submit"
					class="rounded-lg bg-indigo-600 px-4 py-2.5 font-medium text-white hover:bg-indigo-700"
				>
					Próximo
				</button>
			{:else if onsubmit}
				<button
					type="submit"
					disabled={submitting}
					class="rounded-lg bg-indigo-600 px-4 py-2.5 font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
				>
					{submitting ? 'Enviando…' : 'Enviar'}
				</button>
			{:else}
				<span class="text-sm text-gray-400">Fim do formulário</span>
			{/if}
		</div>
	</form>
{/if}
