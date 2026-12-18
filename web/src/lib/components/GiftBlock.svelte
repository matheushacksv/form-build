<script lang="ts">
	import type { Block } from '#lib/blocks.ts';
	import { prefersReducedMotion } from '#lib/transitions.ts';
	import ScratchCard from './ScratchCard.svelte';
	import GiftWheel from './GiftWheel.svelte';

	// Scratch card or wheel that reveals the same gift to everyone.
	let {
		block,
		revealed,
		onreveal
	}: {
		block: Block;
		/** Already revealed: shows the gift at once (the person came back to this step). */
		revealed: boolean;
		onreveal: () => void;
	} = $props();

	// Revealed on mount, or by playing here. Never un-reveals while the block lives.
	let done = $state(false);
	const open = $derived(revealed || done);
	let called = false;

	function reveal() {
		done = true;
		if (called || revealed) return;
		called = true;
		onreveal();
	}

	const reduce = prefersReducedMotion();
</script>

<div class="flex flex-col items-center gap-4 text-center">
	{#if block.title}
		<h3 class="text-xl font-semibold text-balance text-(--fb-text)">{block.title}</h3>
	{/if}

	<!-- Always in the page, so screen readers announce the gift when it is filled in. -->
	<div class="w-full" role="status">
		{#if open}
			<div
				class="gift-pop rounded-(--fb-radius) border border-(--fb-primary) bg-(--fb-primary-soft) px-4 py-5 text-lg leading-relaxed font-semibold [overflow-wrap:anywhere] whitespace-pre-line text-(--fb-text)"
			>
				{block.text}
			</div>
		{/if}
	</div>
	{#if !open}
		{#if block.play === 'wheel'}
			<GiftWheel {reduce} onfinish={reveal} />
		{:else}
			<ScratchCard text={block.text ?? ''} onfinish={reveal} />
		{/if}
		<button
			type="button"
			class="min-h-11 cursor-pointer px-3 text-sm text-(--fb-muted) underline underline-offset-4 hover:text-(--fb-text) focus-visible:ring-2 focus-visible:ring-(--fb-primary-ring) focus-visible:outline-none"
			onclick={reveal}
		>
			Revelar sem jogar
		</button>
	{/if}
</div>

<style>
	.gift-pop {
		animation: gift-pop 0.4s cubic-bezier(0.2, 1.3, 0.4, 1);
	}
	@keyframes gift-pop {
		from {
			transform: scale(0.9);
			opacity: 0;
		}
		to {
			transform: scale(1);
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.gift-pop {
			animation: none;
		}
	}
</style>
