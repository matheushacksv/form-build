<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Theme } from '#lib/design.ts';
	import { assetUrl } from '#lib/ending.ts';
	import { loadFont, themeMode, themeStyle } from '#lib/theme.ts';

	// Page background (theme color glow + faint grid) and the glass card, styled by the
	// form theme. Sets data-fb-mode and the --fb-* variables (see routes/layout.css).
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
	let mode = $derived(themeMode(theme));
	let logo = $derived(assetUrl(theme.logo_url));
	let cover = $derived(assetUrl(theme.cover_url));

	$effect(() => {
		void loadFont(theme.font);
	});
</script>

<div
	{style}
	data-fb-mode={mode}
	class="relative isolate flex flex-col items-center overflow-hidden bg-(--fb-bg) font-(family-name:--fb-font) {preview
		? 'rounded-(--fb-card-radius) px-4 py-8'
		: 'min-h-dvh justify-center px-4 py-10 sm:py-16'}"
>
	<div
		aria-hidden="true"
		class="pointer-events-none absolute left-1/2 -z-10 -translate-x-1/2 rounded-full bg-(--fb-glow-bg) blur-[120px] {preview
			? '-top-40 size-[420px]'
			: '-top-1/4 size-[640px]'}"
	></div>
	<div
		aria-hidden="true"
		class="pointer-events-none absolute inset-0 -z-10 [background-image:linear-gradient(var(--fb-grid)_1px,transparent_1px),linear-gradient(90deg,var(--fb-grid)_1px,transparent_1px)] [background-size:48px_48px]"
	></div>

	<div class="flex w-full max-w-xl flex-col items-center gap-5">
		{#if logo}
			<img
				src={logo}
				alt="Logo"
				class="w-auto max-w-[70%] object-contain {preview ? 'max-h-10' : 'max-h-14'}"
			/>
		{/if}
		<div
			class="w-full overflow-hidden rounded-(--fb-card-radius) border border-(--fb-card-line) bg-(--fb-card) shadow-2xl shadow-black/20 backdrop-blur-xl"
		>
			{#if cover}
				<img src={cover} alt="" class="w-full object-cover {preview ? 'h-24' : 'h-40 sm:h-52'}" />
			{/if}
			<div class={preview ? 'p-6' : 'p-6 sm:p-9'}>
				{@render children()}
			</div>
		</div>
	</div>
</div>
