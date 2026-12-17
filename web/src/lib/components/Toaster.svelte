<script lang="ts">
	import { fly } from 'svelte/transition';
	import { toast, type ToastKind } from '#lib/feedback.svelte.ts';

	const style: Record<ToastKind, { box: string; icon: string; mark: string }> = {
		success: { box: 'border-brand-200', icon: 'bg-brand-600 text-white', mark: '✓' },
		error: { box: 'border-red-200', icon: 'bg-red-600 text-white', mark: '!' },
		info: { box: 'border-gray-200', icon: 'bg-gray-800 text-white', mark: 'i' }
	};
</script>

<!-- Two live regions: errors interrupt the screen reader, the rest wait their turn. -->
<div
	class="pointer-events-none fixed inset-x-0 bottom-0 z-[60] flex flex-col items-center gap-2 p-4 sm:items-end"
>
	{#each toast.items as t (t.id)}
		<div
			role={t.kind === 'error' ? 'alert' : 'status'}
			transition:fly={{ y: 16, duration: 200 }}
			class="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-[12px] border bg-white px-4 py-3 text-sm text-gray-800 shadow-[0_16px_45px_rgba(0,0,0,0.12)] {style[
				t.kind
			].box}"
		>
			<span
				aria-hidden="true"
				class="mt-0.5 grid size-5 shrink-0 place-items-center rounded-full text-xs font-bold {style[
					t.kind
				].icon}"
			>
				{style[t.kind].mark}
			</span>
			<p class="min-w-0 flex-1 leading-relaxed">
				{t.message}
				{#if t.action}
					{@const action = t.action}
					<button
						type="button"
						class="ml-1 font-semibold text-brand-800 underline hover:text-brand-900"
						onclick={() => {
							toast.dismiss(t.id);
							action.run();
						}}
					>
						{action.label}
					</button>
				{/if}
			</p>
			<button
				type="button"
				onclick={() => toast.dismiss(t.id)}
				aria-label="Fechar aviso"
				class="-m-1 rounded p-1 leading-none text-gray-400 hover:text-gray-700"
			>
				✕
			</button>
		</div>
	{/each}
</div>
