<script lang="ts">
	import type { Welcome } from '#lib/design.ts';
	import { assetUrl } from '#lib/ending.ts';
	import FbIcon from './FbIcon.svelte';

	// Screen before the first question; uses the theme variables set by ThemeFrame.
	let {
		welcome,
		formTitle,
		onstart
	}: { welcome: Welcome; formTitle: string; onstart: () => void } = $props();

	let image = $derived(assetUrl(welcome.image_url));
</script>

<div class="flex flex-col items-center gap-5 text-center">
	{#if image}
		<img src={image} alt="" class="max-h-60 rounded-(--fb-radius) object-contain" />
	{/if}
	<h1
		class="text-3xl leading-tight font-extrabold tracking-tight text-balance break-words text-(--fb-text) sm:text-4xl"
	>
		{welcome.title || formTitle}
	</h1>
	{#if welcome.message}
		<p class="leading-relaxed text-balance break-words whitespace-pre-line text-(--fb-muted)">
			{welcome.message}
		</p>
	{/if}
	<button
		type="button"
		onclick={onstart}
		class="fb-cta mt-1 flex min-h-13 w-full items-center justify-between gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) transition hover:bg-(--fb-primary-hover) active:scale-[0.99]"
	>
		{welcome.button_label || 'Começar'}
		<FbIcon name="arrow-right" />
	</button>
</div>
