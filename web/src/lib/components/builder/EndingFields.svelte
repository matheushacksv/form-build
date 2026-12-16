<script lang="ts">
	import { isHttpUrl, videoEmbed, type Ending } from '#lib/ending.ts';
	import type { Field } from '#lib/forms.ts';
	import ImageInput from './ImageInput.svelte';
	import VariablesHint from './VariablesHint.svelte';
	let {
		ending = $bindable(),
		fields,
		errors = []
	}: { ending: Ending; fields: Field[]; errors?: string[] } = $props();
	let radioId = $state(Math.random().toString(36).slice(2));
	const linkHint = (v: string | undefined) =>
		v && !isHttpUrl(v.trim()) ? 'Use um endereço completo, começando com https://' : '';
	let videoHint = $derived(
		ending.video_url && !videoEmbed(ending.video_url.trim())
			? 'Use um link do YouTube, do Vimeo ou de um arquivo .mp4/.webm.'
			: ''
	);
	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-indigo-500 focus:ring-indigo-500';
	const hintClass = 'mt-1 block text-xs text-amber-700';
	function insertText(key: 'title' | 'message', value: string) {
		ending[key] = `${ending[key] ?? ''}${value}`;
	}
</script>

<div class="space-y-4">
	<fieldset class="space-y-2">
		<legend class="mb-1 text-sm font-medium text-gray-700">Depois de enviar…</legend>
		<label class="flex items-start gap-2 text-sm text-gray-700">
			<input
				type="radio"
				name="ending-type-{radioId}"
				checked={ending.type !== 'redirect'}
				onchange={() => (ending.type = undefined)}
				class="mt-0.5 text-indigo-600"
			/>
			<span>
				Mostrar uma mensagem
				<span class="block text-xs text-gray-500">
					Título, texto, imagem, vídeo e botão, tudo opcional.
				</span>
			</span>
		</label>
		<label class="flex items-start gap-2 text-sm text-gray-700">
			<input
				type="radio"
				name="ending-type-{radioId}"
				checked={ending.type === 'redirect'}
				onchange={() => (ending.type = 'redirect')}
				class="mt-0.5 text-indigo-600"
			/>
			<span>
				Levar para outro site
				<span class="block text-xs text-gray-500">Quem responde é redirecionado na hora.</span>
			</span>
		</label>
	</fieldset>

	{#if ending.type === 'redirect'}
		<label class="block text-sm text-gray-700">
			Endereço
			<input
				type="url"
				bind:value={ending.redirect_url}
				placeholder="https://seusite.com/obrigado"
				class="mt-1 {inputClass}"
			/>
			{#if linkHint(ending.redirect_url)}
				<span class={hintClass}>{linkHint(ending.redirect_url)}</span>
			{/if}
		</label>
		<p class="text-xs text-gray-500">
			Variáveis {'{id}'} só funcionam na query string do endereço.
		</p>
	{:else}
		<label class="block text-sm text-gray-700">
			Título
			<input
				type="text"
				bind:value={ending.title}
				maxlength="200"
				placeholder="Resposta enviada"
				class="mt-1 {inputClass}"
			/>
		</label>
		<VariablesHint {fields} oninsert={(v: string) => insertText('title', v)} />
		<label class="block text-sm text-gray-700">
			Mensagem
			<textarea
				bind:value={ending.message}
				maxlength="5000"
				rows="3"
				placeholder="Obrigado por responder!"
				class="mt-1 {inputClass}"></textarea>
		</label>
		<VariablesHint {fields} oninsert={(v: string) => insertText('message', v)} />
		<ImageInput bind:value={ending.image_url} label="Imagem da tela final" />
		<label class="block text-sm text-gray-700">
			Vídeo (YouTube, Vimeo ou arquivo)
			<input
				type="url"
				bind:value={ending.video_url}
				placeholder="https://youtu.be/…"
				class="mt-1 {inputClass}"
			/>
			{#if videoHint}<span class={hintClass}>{videoHint}</span>{/if}
		</label>
		<div class="grid gap-3 sm:grid-cols-2">
			<label class="block text-sm text-gray-700">
				Texto do botão
				<input
					type="text"
					bind:value={ending.button_label}
					maxlength="60"
					placeholder="Visite nosso site"
					class="mt-1 {inputClass}"
				/>
			</label>
			<label class="block text-sm text-gray-700">
				Link do botão
				<input
					type="url"
					bind:value={ending.button_url}
					placeholder="https://seusite.com"
					class="mt-1 {inputClass}"
				/>
				{#if linkHint(ending.button_url)}
					<span class={hintClass}>{linkHint(ending.button_url)}</span>
				{/if}
			</label>
			<p class="text-xs text-gray-500">
				Variáveis {'{id}'} só funcionam na query string do endereço.
			</p>
		</div>
		<label class="flex items-center gap-2 text-sm text-gray-700">
			<input
				type="checkbox"
				checked={!ending.hide_submit_another}
				onchange={(e) => (ending.hide_submit_another = !e.currentTarget.checked)}
				class="rounded border-gray-300 text-indigo-600"
			/>
			Mostrar "Enviar outra resposta"
		</label>
	{/if}

	{#if errors.length}
		<ul class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
			{#each errors as e, i (i)}<li>{e}</li>{/each}
		</ul>
	{/if}
</div>
