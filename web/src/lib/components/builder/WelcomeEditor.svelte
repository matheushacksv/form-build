<script lang="ts">
	import type { Welcome } from '#lib/design.ts';
	import { translateDesignProblem } from '#lib/theme.ts';
	import ImageInput from './ImageInput.svelte';

	// Card to enable and edit the welcome screen.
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

	const inputClass =
		'mt-1 w-full rounded-lg border-gray-300 text-sm focus:border-indigo-500 focus:ring-indigo-500';
</script>

<div class="space-y-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<label class="flex items-start gap-2 text-sm text-gray-700">
		<input
			type="checkbox"
			checked={!!welcome.enabled}
			onchange={(e) => {
				welcome.enabled = e.currentTarget.checked;
				if (welcome.enabled) onpreview();
			}}
			class="mt-0.5 rounded border-gray-300 text-indigo-600"
		/>
		<span>
			<span class="font-medium">Tela de boas-vindas</span>
			<span class="block text-xs text-gray-500">Aparece antes da primeira pergunta.</span>
		</span>
	</label>

	{#if welcome.enabled}
		<div class="space-y-4" onfocusin={onpreview} role="group">
			<label class="block text-sm text-gray-700">
				Título
				<input
					type="text"
					bind:value={welcome.title}
					oninput={onpreview}
					maxlength="200"
					placeholder="Usa o título do formulário se ficar vazio"
					class={inputClass}
				/>
			</label>
			<label class="block text-sm text-gray-700">
				Mensagem
				<textarea
					bind:value={welcome.message}
					oninput={onpreview}
					maxlength="5000"
					rows="3"
					class={inputClass}></textarea>
			</label>
			<ImageInput bind:value={welcome.image_url} label="Imagem" onchange={onpreview} />
			<label class="block text-sm text-gray-700">
				Texto do botão
				<input
					type="text"
					bind:value={welcome.button_label}
					oninput={onpreview}
					maxlength="60"
					placeholder="Começar"
					class={inputClass}
				/>
			</label>
		</div>
	{/if}

	{#each problems as p (p)}<p class="text-sm text-red-600">{translateDesignProblem(p)}</p>{/each}
</div>
