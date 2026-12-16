<script lang="ts">
	import type { Welcome } from '#lib/design.ts';

	// Screen before the first question.
	// TODO(worker A): image, theme styling.
	let {
		welcome,
		formTitle,
		onstart
	}: { welcome: Welcome; formTitle: string; onstart: () => void } = $props();
</script>

<div class="text-center">
	<h1 class="text-2xl font-semibold text-gray-900">{welcome.title || formTitle}</h1>
	{#if welcome.message}<p class="mt-2 whitespace-pre-line text-gray-600">{welcome.message}</p>{/if}
	<button
		type="button"
		onclick={onstart}
		class="mt-6 rounded-(--fb-radius) bg-(--fb-primary) px-5 py-2.5 font-medium text-(--fb-on-primary) hover:bg-(--fb-primary-hover)"
	>
		{welcome.button_label || 'Começar'}
	</button>
</div>
