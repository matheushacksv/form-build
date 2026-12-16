<script lang="ts">
	import type { Welcome } from '#lib/design.ts';

	// Card to enable and edit the welcome screen.
	// TODO(worker A): implement.
	let {
		welcome = $bindable(),
		problems = [],
		onpreview
	}: {
		welcome: Welcome;
		/** Raw API problems starting with "welcome.". */
		problems?: string[];
		/** Ask the preview to show the welcome screen (e.g. when the card is edited). */
		onpreview: () => void;
	} = $props();
	void welcome;
	// svelte-ignore state_referenced_locally
	void onpreview;
</script>

<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<p class="text-sm font-medium text-gray-700">Tela de boas-vindas</p>
	{#each problems as p (p)}<p class="mt-1 text-sm text-red-600">{p}</p>{/each}
</div>
