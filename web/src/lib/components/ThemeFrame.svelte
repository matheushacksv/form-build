<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Theme } from '#lib/design.ts';
	import { assetUrl } from '#lib/ending.ts';
	import { isHexColor, loadFont, themeStyle } from '#lib/theme.ts';

	// Page background + form card, styled by the form theme (colors, font, radius,
	// logo, cover). Sets the --fb-* CSS variables (see routes/layout.css) on its root.
	let {
		theme,
		preview = false,
		children
	}: {
		theme: Theme;
		/** Inside the builder's preview column instead of a full page. */
		preview?: boolean;
		children: Snippet;
	} = $props();

	let style = $derived(themeStyle(theme));
	let background = $derived(isHexColor(theme.background_color) ? theme.background_color : '');
	let logo = $derived(assetUrl(theme.logo_url));
	let cover = $derived(assetUrl(theme.cover_url));

	$effect(() => {
		void loadFont(theme.font);
	});
</script>

{#snippet card()}
	<div class="overflow-hidden rounded-(--fb-card-radius) border border-gray-200 bg-white shadow-sm">
		{#if cover}
			<img src={cover} alt="" class="w-full object-cover {preview ? 'h-20' : 'h-40 sm:h-52'}" />
		{/if}
		<div class={preview ? 'p-6' : 'p-6 sm:p-8'}>
			{@render children()}
		</div>
	</div>
{/snippet}

{#snippet logoImg()}
	{#if logo}
		<img
			src={logo}
			alt="Logo"
			class="mx-auto mb-4 w-auto max-w-full object-contain {preview ? 'max-h-10' : 'max-h-16'}"
		/>
	{/if}
{/snippet}

{#if preview}
	<div
		{style}
		class="rounded-(--fb-card-radius) bg-gray-50 p-3 font-(family-name:--fb-font)"
		style:background-color={background || undefined}
	>
		{@render logoImg()}
		{@render card()}
	</div>
{:else}
	<main
		{style}
		class="min-h-screen bg-gray-50 px-4 py-10 font-(family-name:--fb-font)"
		style:background-color={background || undefined}
	>
		<div class="mx-auto max-w-2xl">
			{@render logoImg()}
			{@render card()}
		</div>
	</main>
{/if}
