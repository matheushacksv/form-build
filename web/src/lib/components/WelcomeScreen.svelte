<script lang="ts">
	import type { Welcome } from '#lib/design.ts';
	import { assetUrl } from '#lib/ending.ts';

	// Screen before the first question; uses the theme variables set by ThemeFrame.
	let {
		welcome,
		formTitle,
		onstart
	}: { welcome: Welcome; formTitle: string; onstart: () => void } = $props();

	let image = $derived(assetUrl(welcome.image_url));
</script>

<div class="text-center">
	{#if image}
		<img src={image} alt="" class="mx-auto mb-6 max-h-60 rounded-(--fb-radius) object-contain" />
	{/if}
	<h1 class="text-2xl font-semibold break-words text-gray-900">{welcome.title || formTitle}</h1>
	{#if welcome.message}
		<p class="mt-2 break-words whitespace-pre-line text-gray-600">{welcome.message}</p>
	{/if}
	<button
		type="button"
		onclick={onstart}
		class="mt-6 rounded-(--fb-radius) bg-(--fb-primary) px-5 py-2.5 font-semibold text-(--fb-on-primary) hover:bg-(--fb-primary-hover) focus:ring-2 focus:ring-(--fb-primary) focus:ring-offset-2 focus:outline-none"
	>
		{welcome.button_label || 'Começar'}
	</button>
</div>
