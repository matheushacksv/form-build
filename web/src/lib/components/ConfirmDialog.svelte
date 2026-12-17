<script lang="ts">
	import { confirmState } from '#lib/feedback.svelte.ts';

	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();
	let confirmButton = $state<HTMLButtonElement>();

	const pending = $derived(confirmState.current);

	// Native <dialog>: showModal() gives the focus trap, Esc and the inert page.
	$effect(() => {
		if (!dialog) return;
		if (pending && !dialog.open) {
			dialog.showModal();
			// Destructive: start on Cancel, so Enter doesn't delete by accident.
			(pending.danger ? cancelButton : confirmButton)?.focus();
		} else if (!pending && dialog.open) dialog.close();
	});
</script>

<dialog
	bind:this={dialog}
	aria-labelledby="confirm-title"
	aria-describedby={pending?.message ? 'confirm-message' : undefined}
	oncancel={(e) => {
		e.preventDefault();
		confirmState.answer(false);
	}}
	onclick={(e) => {
		// A click on the backdrop lands on the <dialog> itself.
		if (e.target === dialog) confirmState.answer(false);
	}}
	class="m-auto w-[calc(100%-2rem)] max-w-md rounded-[14px] border border-gray-200 bg-white p-0 text-gray-900 shadow-[0_20px_48px_rgba(0,0,0,0.18)] backdrop:bg-black/50 backdrop:backdrop-blur-[2px]"
>
	{#if pending}
		<div class="p-6">
			<h2 id="confirm-title" class="text-lg font-semibold tracking-tight">{pending.title}</h2>
			{#if pending.message}
				<p id="confirm-message" class="mt-2 text-sm leading-relaxed text-gray-600">
					{pending.message}
				</p>
			{/if}
			<div class="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
				<button
					bind:this={cancelButton}
					type="button"
					onclick={() => confirmState.answer(false)}
					class="min-h-11 rounded-[10px] border border-gray-300 px-4 text-sm font-medium text-gray-700 hover:bg-gray-100"
				>
					{pending.cancelLabel ?? 'Cancelar'}
				</button>
				<button
					bind:this={confirmButton}
					type="button"
					onclick={() => confirmState.answer(true)}
					class="min-h-11 rounded-[10px] px-4 text-sm font-bold text-white {pending.danger
						? 'bg-red-600 hover:bg-red-700'
						: 'bg-brand-600 hover:bg-brand-700'}"
				>
					{pending.confirmLabel ?? 'Confirmar'}
				</button>
			</div>
		</div>
	{/if}
</dialog>
