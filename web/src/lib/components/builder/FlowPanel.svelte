<script lang="ts">
	import { onDestroy, onMount, tick, type Snippet } from 'svelte';

	// Editor panel of the flow map: a drawer beside the map on wide screens and a
	// bottom sheet on phones. Esc or "Fechar" returns to the map.
	let {
		title,
		subtitle = '',
		focusField = true,
		onclose,
		children
	}: {
		title: string;
		subtitle?: string;
		/** Focus the first text field on open; off for the preview (its fields are the form's). */
		focusField?: boolean;
		onclose: () => void;
		children: Snippet;
	} = $props();

	let root = $state<HTMLElement>();
	let heading = $state<HTMLElement>();
	let opener: HTMLElement | null = null;

	onMount(async () => {
		opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		await tick();
		const first = focusField
			? root?.querySelector<HTMLElement>(
					'input:not([type=checkbox]):not([type=radio]):not([type=file]), textarea'
				)
			: null;
		(first ?? heading)?.focus({ preventScroll: true });
	});
	onDestroy(() => {
		if (opener?.isConnected) opener.focus({ preventScroll: true });
	});

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && !e.defaultPrevented) {
			e.stopPropagation();
			onclose();
		}
	}
</script>

<!-- Backdrop: only the bottom sheet is modal-like; the drawer leaves the map usable. -->
<button
	type="button"
	tabindex="-1"
	aria-label="Fechar painel"
	class="fixed inset-0 z-30 bg-black/30 lg:hidden"
	onclick={onclose}
></button>

<div
	bind:this={root}
	role="dialog"
	tabindex="-1"
	aria-label={title}
	{onkeydown}
	class="fixed inset-x-0 bottom-0 z-40 flex max-h-[85vh] flex-col rounded-t-2xl border border-gray-200 bg-gray-50 shadow-2xl lg:sticky lg:inset-auto lg:top-20 lg:z-auto lg:max-h-[calc(100vh-6rem)] lg:rounded-xl lg:shadow-sm"
>
	<header
		class="flex items-start justify-between gap-2 border-b border-gray-200 bg-white px-4 py-3 max-lg:rounded-t-2xl lg:rounded-t-xl"
	>
		<div class="min-w-0">
			<h2
				bind:this={heading}
				tabindex="-1"
				class="truncate text-base font-semibold text-gray-900 outline-none"
			>
				{title}
			</h2>
			{#if subtitle}<p class="truncate text-xs text-gray-500">{subtitle}</p>{/if}
		</div>
		<button
			type="button"
			onclick={onclose}
			class="shrink-0 rounded-lg border border-gray-300 px-2.5 py-1 text-sm text-gray-700 hover:bg-gray-100"
		>
			Fechar
		</button>
	</header>
	<div class="space-y-3 overflow-y-auto p-3">
		{@render children()}
	</div>
</div>
