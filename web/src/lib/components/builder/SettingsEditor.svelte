<script lang="ts">
	import { TRUST_TEXT, type Settings } from '#lib/design.ts';
	import type { Field } from '#lib/forms.ts';
	import ScoringEditor from './ScoringEditor.svelte';

	const labels: Record<string, string> = {
		layout: 'Formato de navegação inválido.',
		next_label: 'Use no máximo 40 caracteres.',
		back_label: 'Use no máximo 40 caracteres.',
		submit_label: 'Use no máximo 40 caracteres.',
		trust_text: 'Use no máximo 160 caracteres.',
		progress_style: 'Estilo de progresso inválido.',
		progress_emoji: 'O personagem aceita no máximo 16 caracteres.',
		progress_phrases: 'Frases de incentivo inválidas.'
	};
	let {
		settings = $bindable(),
		fields,
		problems = []
	}: {
		settings: Settings;
		/** Cleaned questions, for the lead score. */
		fields: Field[];
		/** Raw API problems starting with "settings.". */
		problems?: string[];
	} = $props();
	const isScoring = (p: string) => p.startsWith('settings.scoring');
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
		<input
			type="checkbox"
			checked={!settings.hide_progress}
			onchange={(e) => (settings.hide_progress = !e.currentTarget.checked)}
			class="rounded border-gray-300"
		/>
		Mostrar barra de progresso
	</label>
	{#if !settings.hide_progress}
		<label class="mt-3 block text-sm font-medium text-gray-700">
			Estilo do progresso
			<select bind:value={settings.progress_style} class="mt-1 w-full rounded-lg border-gray-300">
				<option value="">Barra simples</option>
				<option value="runner">Personagem até a chegada</option>
				<option value="piggy">Cofrinho enchendo</option>
			</select>
		</label>
		{#if settings.progress_style === 'runner'}
			<label class="mt-2 block text-sm text-gray-700">
				Personagem
				<input
					bind:value={settings.progress_emoji}
					maxlength="16"
					placeholder="🚀"
					class="mt-1 w-24 rounded-lg border-gray-300"
				/>
			</label>
		{/if}
		<label class="mt-2 flex items-center gap-2 text-sm text-gray-700">
			<input
				type="checkbox"
				bind:checked={settings.progress_phrases}
				class="rounded border-gray-300"
			/>
			Mostrar frases de incentivo (Metade já foi!)
		</label>
	{/if}
	<label class="mt-3 flex items-center gap-2 text-sm text-gray-700">
		<input
			type="checkbox"
			checked={!settings.hide_trust_badge}
			onchange={(e) => (settings.hide_trust_badge = !e.currentTarget.checked)}
			class="rounded border-gray-300"
		/>
		Mostrar selo de segurança abaixo do botão de enviar
	</label>
	{#if !settings.hide_trust_badge}
		<label class="mt-2 block text-sm text-gray-700">
			Texto do selo
			<input
				bind:value={settings.trust_text}
				maxlength="160"
				placeholder={TRUST_TEXT}
				class="mt-1 w-full rounded-lg border-gray-300"
			/>
		</label>
	{/if}
	{#each problems.filter((p) => !isScoring(p)) as p (p)}<p class="mt-1 text-sm text-red-600">
			{translated(p)}
		</p>{/each}
</div>
<ScoringEditor bind:settings {fields} problems={problems.filter(isScoring)} />
