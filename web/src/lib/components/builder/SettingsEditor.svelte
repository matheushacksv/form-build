<script lang="ts">
	import type { Settings } from '#lib/design.ts';

	const labels: Record<string, string> = {
		layout: 'Formato de navegação inválido.',
		next_label: 'Use no máximo 40 caracteres.',
		back_label: 'Use no máximo 40 caracteres.',
		submit_label: 'Use no máximo 40 caracteres.'
	};
	let {
		settings = $bindable(),
		problems = []
	}: {
		settings: Settings;
		/** Raw API problems starting with "settings.". */
		problems?: string[];
	} = $props();
	function translated(problem: string) {
		const match = /^settings\.([^:]+): (.*)$/.exec(problem);
		return match ? (labels[match[1]] ?? problem) : problem;
	}
</script>

<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<p class="text-sm font-medium text-gray-700">Navegação e botões</p>
	<p class="mt-1 text-sm text-gray-500">Escolha como as pessoas avançam pelo formulário.</p>
	<label class="mt-4 block text-sm font-medium text-gray-700">
		Formato
		<select bind:value={settings.layout} class="mt-1 w-full rounded-lg border-gray-300">
			<option value="">Uma página por etapa</option>
			<option value="one_per_screen">Uma pergunta por tela</option>
		</select>
	</label>
	<p class="mt-1 text-xs text-gray-500">
		Em cada etapa, as perguntas aparecem juntas. No outro formato, aparece uma pergunta por vez.
	</p>
	<div class="mt-4 grid gap-3 sm:grid-cols-3">
		<label class="text-sm text-gray-700">
			Botão Próximo
			<input
				bind:value={settings.next_label}
				maxlength="40"
				placeholder="Próximo"
				class="mt-1 w-full rounded-lg border-gray-300"
			/>
		</label>
		<label class="text-sm text-gray-700">
			Botão Voltar
			<input
				bind:value={settings.back_label}
				maxlength="40"
				placeholder="Voltar"
				class="mt-1 w-full rounded-lg border-gray-300"
			/>
		</label>
		<label class="text-sm text-gray-700">
			Botão Enviar
			<input
				bind:value={settings.submit_label}
				maxlength="40"
				placeholder="Enviar"
				class="mt-1 w-full rounded-lg border-gray-300"
			/>
		</label>
	</div>
	<label class="mt-4 flex items-center gap-2 text-sm text-gray-700">
		<input type="checkbox" bind:checked={settings.hide_progress} class="rounded border-gray-300" />
		Mostrar barra de progresso
	</label>
	{#each problems as p (p)}<p class="mt-1 text-sm text-red-600">{translated(p)}</p>{/each}
</div>
