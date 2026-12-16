<script lang="ts">
	import type { Settings } from '#lib/design.ts';

	// Card for layout (page vs one question per screen), button texts and progress bar.
	// TODO(worker B): implement.
	let {
		settings = $bindable(),
		problems = []
	}: {
		settings: Settings;
		/** Raw API problems starting with "settings.". */
		problems?: string[];
	} = $props();
	void settings;
</script>

<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<p class="text-sm font-medium text-gray-700">Navegação e botões</p>
	{#each problems as p (p)}<p class="mt-1 text-sm text-red-600">{p}</p>{/each}
</div>
