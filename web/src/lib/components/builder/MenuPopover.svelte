<script lang="ts">
	import { tick, type Snippet } from 'svelte';

	// A button that opens a small floating panel. Closes with Esc, outside click
	// or resize. Fixed positioning so scrolling map containers do not clip it.
	let {
		label,
		triggerClass = '',
		role = 'dialog',
		trigger,
		children,
		onopen
	}: {
		/** Accessible name of both the button and the popover. */
		label: string;
		triggerClass?: string;
		role?: 'dialog' | 'menu';
		trigger: Snippet;
		children: Snippet<[(refocus?: boolean) => void]>;
		onopen?: () => void;
	} = $props();

	let open = $state(false);
	let button = $state<HTMLButtonElement>();
	let pop = $state<HTMLDivElement>();
	let style = $state('');

	const WIDTH = 288;

	function place() {
		if (!button) return;
		const r = button.getBoundingClientRect();
		const width = Math.min(WIDTH, window.innerWidth - 16);
		const left = Math.max(
			8,
			Math.min(r.left + r.width / 2 - width / 2, window.innerWidth - width - 8)
		);
		const below = window.innerHeight - r.bottom - 14;
		style =
			below >= 260 || below >= r.top
				? `left:${left}px;top:${r.bottom + 6}px;width:${width}px;max-height:${Math.max(160, below)}px`
				: `left:${left}px;bottom:${window.innerHeight - r.top + 6}px;width:${width}px;max-height:${Math.max(160, r.top - 14)}px`;
	}

	async function show() {
		place();
		open = true;
		onopen?.();
		await tick();
		focusables()[0]?.focus();
	}

	function close(refocus = true) {
		if (!open) return;
		open = false;
		if (refocus) button?.focus();
	}

	const focusables = () => [
		...(pop?.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select') ??
			[])
	];

	function onkeydown(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			close();
		} else if (role === 'menu' && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
			e.preventDefault();
			const items = focusables();
			const i = items.indexOf(document.activeElement as HTMLElement);
			items[(i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]?.focus();
		}
	}

	function outside(e: PointerEvent) {
		const t = e.target as Node;
		if (open && !pop?.contains(t) && !button?.contains(t)) close(false);
	}

	$effect(() => {
		if (!open) return;
		// Follow the button while the page or the map scrolls.
		window.addEventListener('scroll', place, true);
		return () => window.removeEventListener('scroll', place, true);
	});
</script>

<svelte:window onpointerdown={outside} {onkeydown} onresize={() => close(false)} />

<button
	bind:this={button}
	type="button"
	aria-label={label}
	aria-haspopup={role}
	aria-expanded={open}
	class={triggerClass}
	onclick={() => (open ? close() : void show())}
>
	{@render trigger()}
</button>

{#if open}
	<div
		bind:this={pop}
		{role}
		aria-label={label}
		{style}
		class="fixed z-50 overflow-y-auto rounded-xl border border-gray-200 bg-white p-2 text-left shadow-lg"
	>
		{@render children((refocus = true) => close(refocus))}
	</div>
{/if}
