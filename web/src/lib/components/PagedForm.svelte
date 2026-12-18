<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import type { ThemeTransition } from '#lib/design.ts';
	import { prefersReducedMotion, stepIn } from '#lib/transitions.ts';
	import { visibleFieldIds, type Answers } from '#lib/conditions.ts';
	import { TRUST_TEXT, type Settings } from '#lib/design.ts';
	import { isQuestion, type Field, type Option } from '#lib/forms.ts';
	import { isBlock } from '#lib/blocks.ts';
	import { playEffect } from '#lib/effects.ts';
	import { suggestEmail } from '#lib/email-typo.ts';
	import { clientErrors } from '#lib/responses.ts';
	import { buildSteps, navigableSteps, nextImages, visibleSteps } from '#lib/steps.ts';
	import FbIcon from './FbIcon.svelte';
	import FormFields from './FormFields.svelte';
	import FormProgress from './FormProgress.svelte';
	import LoadingScreen from './LoadingScreen.svelte';

	// Walks a (possibly multi-page) form one page at a time. Hidden pages are skipped
	// as answers change. Without onsubmit it is a preview and has no submit button.
	let {
		intro,
		autofocus = false,
		transition = 'up',
		fields,
		settings = {},
		answers = $bindable(),
		errors = {},
		disabled = false,
		submitting = false,
		onsubmit,
		onstep,
		oninteract
	}: {
		/** Title block, shown above the first step only. */
		intro?: Snippet;
		/** Focus the first input on mount (the user just pressed a start button). */
		autofocus?: boolean;
		/** Entrance animation of each step (theme). */
		transition?: ThemeTransition;
		fields: Field[];
		settings?: Settings;
		answers: Answers;
		/** Errors from the parent (client required check or API); the page with the first one is shown. */
		errors?: Record<string, string>;
		disabled?: boolean;
		submitting?: boolean;
		onsubmit?: () => void;
		/** A step became visible (key = step key); used by funnel analytics. */
		onstep?: (key: string) => void;
		/** The respondent typed or picked something. */
		oninteract?: () => void;
	} = $props();

	let visible = $derived(visibleFieldIds(fields, answers));
	let pages = $derived(
		navigableSteps(visibleSteps(buildSteps(fields, settings.layout === 'one_per_screen'), visible))
	);
	let onePerScreen = $derived(settings.layout === 'one_per_screen');
	let nextLabel = $derived(settings.next_label?.trim() || 'Próximo');
	let backLabel = $derived(settings.back_label?.trim() || 'Voltar');
	let submitLabel = $derived(settings.submit_label?.trim() || 'Enviar');
	let trustText = $derived(settings.trust_text?.trim() || TRUST_TEXT);

	let currentKey = $state<string | null>(null);
	// Gift blocks already revealed, by id: kept when the person goes back and forth.
	let revealed = $state<Record<string, boolean>>({});
	let index = $derived(
		Math.max(
			0,
			pages.findIndex((p) => p.key === currentKey)
		)
	);
	let current = $derived(pages[index]);
	let isLast = $derived(index >= pages.length - 1);
	// Loading screens are not steps: they are skipped going back and left out of the count.
	let stepNumber = $derived(pages.slice(0, index + 1).filter((p) => !p.loading).length);
	let stepTotal = $derived(pages.filter((p) => !p.loading).length);
	let backIndex = $derived(pages.findLastIndex((p, i) => i < index && !p.loading));

	$effect(() => {
		const key = current?.loading ? undefined : current?.key;
		if (key !== undefined) untrack(() => onstep?.(key));
	});

	// Fetch the next step's pictures ahead, so they are ready when it opens. The browser
	// keeps them; asking again for the same address costs nothing.
	const fetched: Record<string, true> = {};
	$effect(() => {
		for (const url of nextImages(pages, index, visible)) {
			if (fetched[url]) continue;
			fetched[url] = true;
			new Image().src = url;
		}
	});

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

	function focusFirst() {
		// Scoped to this form: the builder may render other inputs on the same page.
		void tick().then(() =>
			stepEl
				?.querySelector<HTMLElement>('input:not([type=hidden]), textarea, select')
				?.focus({ preventScroll: true })
		);
	}

	// Pages whose stage effect already played: once per page, even when it spans several steps.
	const effectPlayed = new SvelteSet<string>();

	function goTo(i: number) {
		const forward = i > index;
		const marker = pages[i]?.marker;
		if (forward && marker?.effect && !effectPlayed.has(marker.id)) {
			effectPlayed.add(marker.id);
			playEffect(marker.effect, topEl);
		}
		direction = i < index ? -1 : 1;
		currentKey = pages[i]?.key ?? null;
		pageErrors = {};
		// At once: gliding up while the new step fades in makes two motions fight.
		topEl?.scrollIntoView({ block: 'start', behavior: 'instant' });
		focusFirst();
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

	$effect(() => {
		if (untrack(() => autofocus)) focusFirst();
	});

	// A step whose only question is a single choice moves on when an option is picked with
	// the pointer (one question per screen, or a page with just that question). Never on
	// the last step: sending stays a deliberate tap.
	let autoAdvance: ReturnType<typeof setTimeout> | undefined;
	function picked(id: string, option: Option) {
		const shown = current?.questions.filter(
			(q) => visible.has(q.id) && !isBlock(q) && q.type !== 'hidden'
		);
		const only = shown?.length === 1 ? shown[0] : undefined;
		if (isLast || only?.type !== 'single_choice' || only.id !== id) return;
		// Something to read after the question: do not take it away.
		const after = current?.questions.slice(current.questions.indexOf(only) + 1) ?? [];
		if (after.some((q) => isBlock(q) && visible.has(q.id))) return;
		clearTimeout(autoAdvance);
		// A reaction needs time to be read.
		autoAdvance = setTimeout(next, option.reaction ? 900 : 220);
	}
	$effect(() => () => clearTimeout(autoAdvance));

	const reduceMotion = prefersReducedMotion();
	// 1 forward, -1 back: the 'side' transition enters from the matching side.
	let direction = $state(1);

	function next() {
		clearTimeout(autoAdvance);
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

	// Typo tips for e-mail questions; `tipFor` is the value each tip was last shown for.
	let emailTips = $state<Record<string, boolean>>({});
	let tipFor: Record<string, string> = {};

	/** True when a new "Você quis dizer …?" tip appeared: stop once so it can be read. */
	function stopForEmailTip(): boolean {
		let stop = false;
		for (const q of current?.questions ?? []) {
			const value = answers[q.id];
			if (q.type !== 'email' || !visible.has(q.id) || typeof value !== 'string') continue;
			if (!suggestEmail(value) || tipFor[q.id] === value) continue;
			tipFor[q.id] = value;
			emailTips[q.id] = true;
			stop = true;
		}
		return stop;
	}

	function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (stopForEmailTip()) return;
		if (!isLast) next();
		else onsubmit?.();
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key !== 'Enter' || event.defaultPrevented || event.isComposing) return;
		const target = event.target;
		if (!(target instanceof HTMLElement) || target instanceof HTMLTextAreaElement) return;
		if (target instanceof HTMLButtonElement || target.closest('button, summary')) return;
		event.preventDefault();
		if (!submitting) handleSubmit(new SubmitEvent('submit', { cancelable: true }));
	}
</script>

<div bind:this={topEl} class="scroll-mt-24"></div>

{#if pages.length === 0}
	{@render intro?.()}
	<p class="text-(--fb-muted)">Adicione perguntas para ver o formulário.</p>
{:else if current?.loading?.block}
	{#key current.key}
		<div in:stepIn={{ kind: transition, dir: direction, reduce: reduceMotion }}>
			<LoadingScreen block={current.loading.block} ondone={() => goTo(index + 1)} />
		</div>
	{/key}
{:else if current}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<form
		onsubmit={handleSubmit}
		onkeydown={handleKeydown}
		oninput={oninteract}
		onchange={oninteract}
		novalidate
		class="flex flex-col gap-8"
	>
		{#if stepTotal > 1 && !settings.hide_progress}
			<FormProgress
				step={stepNumber}
				total={stepTotal}
				{settings}
				unit={onePerScreen ? 'Pergunta' : 'Etapa'}
			/>
		{/if}

		<!-- The transition is part of the key so the builder preview replays it when changed. -->
		{#key `${current.key}|${transition}`}
			<div
				bind:this={stepEl}
				in:stepIn={{ kind: transition, dir: direction, reduce: reduceMotion }}
				class="flex flex-col gap-6"
			>
				{#if stepNumber === 1}{@render intro?.()}{/if}

				{#if current.marker && (current.marker.label || current.marker.description)}
					<div>
						{#if current.marker.label}
							<h2 class="text-xl font-bold tracking-tight text-(--fb-text)">
								{current.marker.label}
							</h2>
						{/if}
						{#if current.marker.description}
							<p class="mt-1.5 leading-relaxed whitespace-pre-line text-(--fb-muted)">
								{current.marker.description}
							</p>
						{/if}
					</div>
				{/if}

				<FormFields
					fields={current.questions}
					{visible}
					bind:answers
					errors={shownErrors}
					{disabled}
					large={onePerScreen && current.questions.filter(isQuestion).length === 1}
					bind:emailTips
					bind:revealed
					onpick={picked}
				/>
			</div>
		{/key}

		<div class="flex flex-col gap-3">
			{#if !isLast}
				<button
					type="submit"
					class="flex min-h-13 w-full items-center justify-between gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) shadow-[0_8px_24px_-12px_var(--fb-glow)] transition hover:bg-(--fb-primary-hover) active:scale-[0.99]"
				>
					{nextLabel}
					<FbIcon name="arrow-right" />
				</button>
			{:else if onsubmit}
				<button
					type="submit"
					disabled={submitting}
					class="fb-cta flex min-h-13 w-full items-center justify-between gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) transition hover:bg-(--fb-primary-hover) active:scale-[0.99] disabled:opacity-60"
				>
					{submitting ? 'Enviando…' : submitLabel}
					<FbIcon name="arrow-right" />
				</button>
				{#if !settings.hide_trust_badge}
					<p class="text-center text-xs text-balance text-(--fb-subtle)">
						<FbIcon name="lock" class="mr-1 inline size-3.5 align-[-0.2em]" />{trustText}
					</p>
				{/if}
			{:else}
				<p class="text-center text-sm text-(--fb-subtle)">Fim do formulário</p>
			{/if}
			{#if backIndex >= 0}
				<button
					type="button"
					onclick={() => goTo(backIndex)}
					disabled={submitting}
					class="mx-auto inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-sm text-(--fb-subtle) transition-colors hover:text-(--fb-text) disabled:opacity-50"
				>
					<FbIcon name="arrow-left" class="size-4" />
					{backLabel}
				</button>
			{/if}
		</div>
	</form>
{/if}
