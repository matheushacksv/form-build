<script lang="ts">
	import { onMount } from 'svelte';
	import { fly } from 'svelte/transition';
	import type { Block } from '#lib/blocks.ts';
	import type { Answers } from '#lib/conditions.ts';
	import { formatCount, parseCount } from '#lib/count-up.ts';
	import { assetUrl } from '#lib/ending.ts';
	import { prefersReducedMotion } from '#lib/transitions.ts';
	import CalculatorBlock from './CalculatorBlock.svelte';
	import FbIcon from './FbIcon.svelte';
	import GiftBlock from './GiftBlock.svelte';
	import VideoPlayer from './VideoPlayer.svelte';

	// One content block on the public form (texts already have {id} replaced).
	// Loading blocks are shown by LoadingScreen, not here.
	let {
		block,
		answers = {},
		revealed = false,
		onreveal = () => {}
	}: {
		block: Block;
		/** Answers of the visible questions (calculator). */
		answers?: Answers;
		revealed?: boolean;
		onreveal?: () => void;
	} = $props();

	const reduceMotion = prefersReducedMotion();
	let imageUrl = $derived(assetUrl(block.image_url));
	let imageBroken = $state(false);
	$effect(() => {
		void imageUrl;
		imageBroken = false;
	});

	let stars = $derived(
		typeof block.stars === 'number' ? Math.min(5, Math.max(0, Math.round(block.stars))) : 0
	);
	let initials = $derived(
		(block.author ?? '')
			.split(/\s+/)
			.filter(Boolean)
			.slice(0, 2)
			.map((w) => Array.from(w)[0].toUpperCase())
			.join('')
	);

	// Stats: numbers count up once, when the block scrolls into view. Without motion (or
	// without IntersectionObserver) they start at their final value, so nothing is lost.
	let counted = $state(reduceMotion || typeof IntersectionObserver === 'undefined' ? 1 : 0);
	let statsEl: HTMLElement | undefined = $state();
	onMount(() => {
		if (block.kind !== 'stats' || counted === 1 || !statsEl) return;
		let frame = 0;
		const run = () => {
			const start = performance.now();
			const step = (now: number) => {
				counted = Math.min(1, (now - start) / 1400);
				if (counted < 1) frame = requestAnimationFrame(step);
			};
			frame = requestAnimationFrame(step);
		};
		const io = new IntersectionObserver((entries) => {
			if (!entries.some((e) => e.isIntersecting)) return;
			io.disconnect();
			run();
		});
		io.observe(statsEl);
		return () => {
			io.disconnect();
			cancelAnimationFrame(frame);
		};
	});
</script>

{#snippet heading(text: string | undefined, big = false)}
	{#if text}
		<h2
			class="{big
				? 'text-2xl sm:text-3xl'
				: 'text-xl'} leading-snug font-bold tracking-tight text-balance break-words text-(--fb-text)"
		>
			{text}
		</h2>
	{/if}
{/snippet}

{#snippet image(url: string | undefined)}
	{#if url && !imageBroken}
		<img
			src={url}
			alt=""
			loading="lazy"
			onerror={() => (imageBroken = true)}
			class="max-h-72 max-w-full rounded-(--fb-radius) object-contain"
		/>
	{/if}
{/snippet}

{#if block.kind === 'text'}
	<div
		class="flex flex-col gap-2 {block.highlight
			? 'rounded-(--fb-radius) bg-(--fb-primary-soft) p-5'
			: ''}"
	>
		{@render heading(block.title)}
		{#if block.text}
			<p class="leading-relaxed whitespace-pre-line text-(--fb-muted)">{block.text}</p>
		{/if}
	</div>
{:else if block.kind === 'media'}
	<div class="flex flex-col gap-3">
		{@render heading(block.title)}
		{#if block.text}
			<p class="leading-relaxed whitespace-pre-line text-(--fb-muted)">{block.text}</p>
		{/if}
		{#if imageUrl && !imageBroken}
			<div class="flex justify-center">{@render image(imageUrl)}</div>
		{/if}
		<VideoPlayer url={block.video_url} />
	</div>
{:else if block.kind === 'testimonial'}
	<figure
		class="flex flex-col gap-4 rounded-(--fb-radius) border border-(--fb-card-line) bg-(--fb-field) p-5"
	>
		{#if stars}
			<div
				role="img"
				aria-label="{stars} de 5 estrelas"
				class="flex gap-0.5 text-lg leading-none text-(--fb-primary)"
			>
				{#each [1, 2, 3, 4, 5] as n (n)}
					<span aria-hidden="true" class={n > stars ? 'opacity-25' : ''}>★</span>
				{/each}
			</div>
		{/if}
		{#if block.text}
			<blockquote class="leading-relaxed whitespace-pre-line text-(--fb-text)">
				“{block.text}”
			</blockquote>
		{/if}
		{#if block.author || imageUrl}
			<figcaption class="flex items-center gap-3">
				{#if imageUrl && !imageBroken}
					<img
						src={imageUrl}
						alt=""
						loading="lazy"
						onerror={() => (imageBroken = true)}
						class="size-11 shrink-0 rounded-full object-cover"
					/>
				{:else if initials}
					<span
						aria-hidden="true"
						class="grid size-11 shrink-0 place-items-center rounded-full bg-(--fb-primary-soft) text-sm font-bold text-(--fb-primary)"
					>
						{initials}
					</span>
				{/if}
				<span class="min-w-0">
					{#if block.author}
						<span class="block text-sm font-semibold break-words text-(--fb-text)">
							{block.author}
						</span>
					{/if}
					{#if block.author_role}
						<span class="block text-sm break-words text-(--fb-muted)">{block.author_role}</span>
					{/if}
				</span>
			</figcaption>
		{/if}
	</figure>
{:else if block.kind === 'stats'}
	<div class="flex flex-col gap-4">
		{@render heading(block.title)}
		<div bind:this={statsEl} class="grid grid-cols-2 gap-3">
			{#each block.items ?? [] as item, i (i)}
				{@const parts = parseCount(item.title)}
				<div
					class="flex flex-col items-center gap-1 rounded-(--fb-radius) border border-(--fb-card-line) bg-(--fb-field) px-3 py-4 text-center"
				>
					<!-- Screen readers get the final text only. -->
					<span
						aria-hidden={parts ? 'true' : undefined}
						class="text-3xl font-extrabold tracking-tight break-words text-(--fb-primary) tabular-nums"
					>
						{parts ? formatCount(parts, counted) : item.title}
					</span>
					{#if parts}<span class="sr-only">{item.title}</span>{/if}
					{#if item.text}
						<span class="text-sm text-(--fb-muted)">{item.text}</span>
					{/if}
				</div>
			{/each}
		</div>
	</div>
{:else if block.kind === 'benefits'}
	<div class="flex flex-col gap-4">
		{@render heading(block.title)}
		<ul class="flex flex-col gap-3">
			{#each block.items ?? [] as item, i (i)}
				<li
					class="flex items-start gap-3"
					in:fly|global={{
						y: 10,
						duration: reduceMotion ? 0 : 350,
						delay: reduceMotion ? 0 : i * 90
					}}
				>
					<span
						class="mt-0.5 grid size-5 shrink-0 place-items-center rounded-full bg-(--fb-primary) text-(--fb-on-primary)"
					>
						<FbIcon name="check" class="size-3" />
					</span>
					<span class="leading-snug break-words text-(--fb-text)">{item.title}</span>
				</li>
			{/each}
		</ul>
	</div>
{:else if block.kind === 'faq'}
	<div class="flex flex-col gap-3">
		{@render heading(block.title)}
		<div class="flex flex-col gap-2">
			{#each block.items ?? [] as item, i (i)}
				<details
					class="group rounded-(--fb-radius) border border-(--fb-card-line) bg-(--fb-field) open:border-(--fb-field-hover)"
				>
					<summary
						class="flex min-h-12 cursor-pointer list-none items-center justify-between gap-3 rounded-(--fb-radius) px-4 py-3 font-semibold text-(--fb-text) focus-visible:ring-2 focus-visible:ring-(--fb-primary-ring) focus-visible:outline-none [&::-webkit-details-marker]:hidden"
					>
						<span class="min-w-0 break-words">{item.title}</span>
						<svg
							aria-hidden="true"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							class="size-5 shrink-0 text-(--fb-subtle) transition-transform group-open:rotate-180"
						>
							<path d="m6 9 6 6 6-6" />
						</svg>
					</summary>
					{#if item.text}
						<p class="px-4 pb-4 leading-relaxed whitespace-pre-line text-(--fb-muted)">
							{item.text}
						</p>
					{/if}
				</details>
			{/each}
		</div>
	</div>
{:else if block.kind === 'calculator'}
	<CalculatorBlock {block} {answers} />
{:else if block.kind === 'gift'}
	<GiftBlock {block} {revealed} {onreveal} />
{:else if block.kind === 'result'}
	<div class="flex flex-col items-center gap-5 py-2 text-center">
		{@render image(imageUrl)}
		{@render heading(block.title, true)}
		{#if block.text}
			<p class="leading-relaxed text-balance whitespace-pre-line text-(--fb-muted)">
				{block.text}
			</p>
		{/if}
	</div>
{/if}
