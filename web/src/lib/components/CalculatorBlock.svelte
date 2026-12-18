<script lang="ts">
	import { untrack } from 'svelte';
	import type { Block } from '#lib/blocks.ts';
	import { calculate } from '#lib/calc.ts';
	import type { Answers } from '#lib/conditions.ts';
	import { prefersReducedMotion } from '#lib/transitions.ts';

	// Result that changes as the person answers.
	let { block, answers }: { block: Block; answers: Answers } = $props();

	const DURATION = 600;
	const target = $derived(calculate(block.calc, answers));
	// What is drawn now: runs from the previous value to the target.
	let shown = $state<number | undefined>(undefined);
	// Screen readers only get the final value, after a pause.
	let spoken = $state('');
	let raf = 0;
	let speakTimer: ReturnType<typeof setTimeout> | undefined;

	// Whole or >= 100: no decimals; otherwise up to 2. Decided by the final value so digits do not jump mid-run.
	const digits = (v: number) => (Number.isInteger(v) || Math.abs(v) >= 100 ? 0 : 2);
	const format = (v: number, ref: number) => {
		const d = digits(ref);
		return new Intl.NumberFormat('pt-BR', {
			minimumFractionDigits: 0,
			maximumFractionDigits: d
		}).format(d === 0 ? Math.round(v) : v);
	};
	const full = (v: number) => `${block.prefix ?? ''}${format(v, v)}${block.suffix ?? ''}`;

	$effect(() => {
		const to = target;
		cancelAnimationFrame(raf);
		clearTimeout(speakTimer);
		speakTimer = setTimeout(() => (spoken = to === undefined ? '' : full(to)), 700);
		if (to === undefined) {
			shown = undefined;
			return;
		}
		// Untracked: the run itself writes `shown`, which would restart this effect every frame.
		const from = untrack(() => shown);
		if (from === undefined || from === to || prefersReducedMotion()) {
			shown = to;
			return;
		}
		const start = performance.now();
		const tick = (now: number) => {
			const t = Math.min(1, (now - start) / DURATION);
			shown = t >= 1 ? to : from + (to - from) * (1 - (1 - t) ** 3);
			if (t < 1) raf = requestAnimationFrame(tick);
		};
		raf = requestAnimationFrame(tick);
	});

	$effect(() => () => {
		cancelAnimationFrame(raf);
		clearTimeout(speakTimer);
	});
</script>

<div
	class="flex flex-col items-center gap-3 rounded-(--fb-radius) border border-(--fb-primary-ring) bg-(--fb-primary-soft) px-4 py-6 text-center"
>
	{#if block.title}
		<h3 class="text-lg font-semibold text-balance text-(--fb-text)">{block.title}</h3>
	{/if}
	<div class="flex min-h-16 w-full items-center justify-center">
		{#if shown !== undefined && target !== undefined}
			<p
				class="max-w-full text-3xl leading-tight font-bold [overflow-wrap:anywhere] text-(--fb-primary) tabular-nums sm:text-4xl"
				aria-hidden="true"
			>
				{block.prefix ?? ''}{format(shown, target)}{#if block.suffix}<span
						class="text-base font-semibold whitespace-pre-wrap"
					>
						{block.suffix}
					</span>{/if}
			</p>
		{:else}
			<p class="text-sm text-(--fb-muted)">Responda acima para ver o resultado.</p>
		{/if}
	</div>
	<span class="sr-only" aria-live="polite" aria-atomic="true">{spoken}</span>
	{#if block.text}
		<p class="text-sm leading-relaxed whitespace-pre-line text-(--fb-muted)">{block.text}</p>
	{/if}
</div>
