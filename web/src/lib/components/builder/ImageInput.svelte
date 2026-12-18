<script lang="ts">
	import { assetUrl, isUploadPath } from '#lib/ending.ts';
	import { IMAGE_TYPES, uploadImage } from '#lib/uploads.ts';

	// "Upload or paste a link" input for one image; value is an http(s) link or "/files/<id>".
	let {
		value = $bindable(),
		label,
		onchange
	}: {
		value: string | undefined;
		label: string;
		/** Called after the value changes (typing a link, uploading, removing). */
		onchange?: () => void;
	} = $props();

	let uploading = $state(false);
	let uploadError = $state('');
	let fileInput: HTMLInputElement | undefined = $state();

	let preview = $derived(assetUrl(value));
	let hint = $derived(
		value && !assetUrl(value.trim()) ? 'Use um endereço completo, começando com https://' : ''
	);

	async function onFile(e: Event & { currentTarget: HTMLInputElement }) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = ''; // allow choosing the same file again
		if (!file) return;
		uploadError = '';
		uploading = true;
		try {
			value = (await uploadImage(file)).url;
			onchange?.();
		} catch (err) {
			uploadError = err instanceof Error ? err.message : 'Não foi possível enviar a imagem.';
		} finally {
			uploading = false;
		}
	}

	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
</script>

<div class="text-sm text-gray-700">
	<span class="block">{label}</span>
	{#if preview}
		<div class="mt-1 flex items-center gap-3">
			<img
				src={preview}
				alt={label}
				class="h-16 w-24 rounded border border-gray-200 bg-gray-50 object-contain"
			/>
			<button
				type="button"
				onclick={() => fileInput?.click()}
				disabled={uploading}
				class="text-brand-800 hover:text-brand-900 disabled:opacity-50"
			>
				{uploading ? 'Enviando…' : 'Trocar'}
			</button>
			<button
				type="button"
				onclick={() => {
					value = '';
					onchange?.();
				}}
				class="text-red-600 hover:text-red-800"
			>
				Remover
			</button>
		</div>
	{/if}
	{#if !isUploadPath(value)}
		<div class="mt-1 flex gap-2">
			<button
				type="button"
				onclick={() => fileInput?.click()}
				disabled={uploading}
				class="shrink-0 rounded-lg border border-gray-300 px-3 py-1.5 hover:border-brand-400 hover:bg-brand-50 disabled:opacity-50"
			>
				{uploading ? 'Enviando…' : 'Enviar imagem'}
			</button>
			<input
				type="url"
				bind:value
				oninput={() => onchange?.()}
				placeholder="ou cole um link https://…"
				aria-label="Link: {label}"
				class={inputClass}
			/>
		</div>
		{#if hint}<span class="mt-1 block text-xs text-amber-700">{hint}</span>{/if}
	{/if}
	<span class="mt-1 block text-xs text-gray-500">
		PNG, JPEG, GIF ou WebP. Fotos grandes são reduzidas sozinhas.
	</span>
	{#if uploadError}<span class="mt-1 block text-xs text-red-600">{uploadError}</span>{/if}
	<input
		bind:this={fileInput}
		type="file"
		accept={IMAGE_TYPES.join(',')}
		onchange={onFile}
		class="hidden"
		aria-label="Arquivo: {label}"
	/>
</div>
