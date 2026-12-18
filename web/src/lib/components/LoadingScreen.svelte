<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { LOADING_SECONDS, type Block } from '#lib/blocks.ts';
	import { prefersReducedMotion } from '#lib/transitions.ts';
	import FbIcon from './FbIcon.svelte';

	// A short wait with a progress bar and a checklist ticked one phrase at a time.
	// Calls ondone once, after block.seconds.
	let { block, ondone }: { block: Block; ondone: () => void } = $props();

	const reduceMotion = prefersReducedMotion();
	const seconds = untrack(() =>
		Math.min(10, Math.max(2, Math.round(block.seconds ?? LOADING_SECONDS)))
	);
	const phrases = untrack(() =>
		(block.items ?? []).map((i) => i.title.trim()).filter((t) => t.length > 0)
	);

	// Phrases already ticked; the bar follows them when motion is reduced.
	let ticked = $state(0);
	let started = $state(false);
	let percent = $derived(
		reduceMotion ? (phrases.length ? (ticked / phrases.length) * 100 : 0) : started ? 100 : 0
	);

	onMount(() => {
		const timers: ReturnType<typeof setTimeout>[] = [];
		const ms = seconds * 1000;
		timers.push(setTimeout(() => (started = true), 30));
		phrases.forEach((_, i) =>
			timers.push(setTimeout(() => (ticked = i + 1), (ms * (i + 1)) / phrases.length))
		);
		let done = false;
		timers.push(
			setTimeout(() => {
				if (done) return;
				done = true;
				ondone();
			}, ms)
		);
		return () => {
			done = true;
			timers.forEach(clearTimeout);
		};
	});
</script>

<div class="flex flex-col gap-6 py-4" role="status" aria-busy="true">
	<h2 class="text-center text-xl leading-snug font-bold text-balance text-(--fb-text) sm:text-2xl">
		{block.title || 'Só um instante…'}
	</h2>
	<div class="h-2 overflow-hidden rounded-full bg-(--fb-track)" aria-hidden="true">
		<div
			class="h-full rounded-full bg-(--fb-primary) ease-linear"
			style="width: {percent}%; transition: {reduceMotion ? 'none' : `width ${seconds}s linear`}"
		></div>
	</div>
	{#if phrases.length}
		<!-- Hidden from screen readers so each tick is not announced. -->
		<ul class="flex flex-col gap-2.5" aria-hidden="true">
			{#each phrases as phrase, i (i)}
				<li
					class="flex items-center gap-3 text-[15px] transition-colors {i < ticked
						? 'text-(--fb-text)'
						: 'text-(--fb-subtle)'}"
				>
					<span
						class="grid size-5 shrink-0 place-items-center rounded-full border-2 transition-colors {i <
						ticked
							? 'border-(--fb-primary) bg-(--fb-primary) text-(--fb-on-primary)'
							: 'border-(--fb-field-line)'}"
					>
						{#if i < ticked}<FbIcon name="check" class="size-3" />{/if}
					</span>
					{phrase}
				</li>
			{/each}
		</ul>
	{/if}
</div>
