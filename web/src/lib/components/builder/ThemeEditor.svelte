<script lang="ts">
	import type { Theme } from '#lib/design.ts';

	// Card to edit colors, font, corner radius, logo and cover image.
	// TODO(worker A): implement.
	let {
		theme = $bindable(),
		problems = []
	}: {
		theme: Theme;
		/** Raw API problems starting with "theme.". */
		problems?: string[];
	} = $props();
	void theme;
</script>

<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<p class="text-sm font-medium text-gray-700">Tema</p>
	{#each problems as p (p)}<p class="mt-1 text-sm text-red-600">{p}</p>{/each}
</div>
