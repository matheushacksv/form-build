<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Theme } from '#lib/design.ts';

	// Page background + form card, styled by the form theme (colors, font, radius,
	// logo, cover). Sets the --fb-* CSS variables (see routes/layout.css) on its root.
	// TODO(worker A): apply the theme; this stub only renders the default look.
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
	// svelte-ignore state_referenced_locally
	void theme;
</script>

{#if preview}
	<div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
		{@render children()}
	</div>
{:else}
	<main class="min-h-screen bg-gray-50 px-4 py-10">
		<div class="mx-auto max-w-2xl rounded-xl border border-gray-200 bg-white p-6 shadow-sm sm:p-8">
			{@render children()}
		</div>
	</main>
{/if}
