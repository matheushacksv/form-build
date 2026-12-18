<script lang="ts">
	import type { Settings } from '#lib/design.ts';
	import type { Field } from '#lib/forms.ts';
	import { maxScore, scoringProblemText } from '#lib/score.ts';

	let {
		settings = $bindable(),
		fields,
		problems = []
	}: {
		settings: Settings;
		/** Cleaned questions, to work out the highest score possible. */
		fields: Field[];
		/** Raw API problems starting with "settings.scoring". */
		problems?: string[];
	} = $props();

	let max = $derived(maxScore(fields));
	let unreachable = $derived(!!settings.scoring && settings.scoring.hot > max);
	const inputClass = 'mt-1 w-full rounded-lg border-gray-300';

	function toggle(on: boolean) {
		settings.scoring = on ? { warm: 30, hot: 60 } : undefined;
	}
	// An emptied number box counts as 0 once the person leaves it.
	function settle(key: 'warm' | 'hot') {
		if (settings.scoring && !Number.isFinite(settings.scoring[key])) settings.scoring[key] = 0;
	}
	function translated(problem: string) {
		const match = /^settings\.([^:]+): (.*)$/.exec(problem);
		return (match && scoringProblemText(match[1], match[2])) || problem;
	}
</script>

<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<p class="text-sm font-medium text-gray-700">Pontuação do lead</p>
	<p class="mt-1 text-sm text-gray-500">
		Dê pontos às respostas e veja logo se o contato é quente, morno ou frio.
	</p>
	<label class="mt-3 flex items-center gap-2 text-sm text-gray-700">
		<input
			type="checkbox"
			checked={!!settings.scoring}
			onchange={(e) => toggle(e.currentTarget.checked)}
			class="rounded border-gray-300"
		/>
		Dar nota para cada lead
	</label>
	{#if settings.scoring}
		<div class="mt-3 grid gap-3 sm:grid-cols-2">
			<label class="text-sm text-gray-700">
				Morno a partir de
				<input
					type="number"
					step="1"
					bind:value={settings.scoring.warm}
					onblur={() => settle('warm')}
					class={inputClass}
				/>
			</label>
			<label class="text-sm text-gray-700">
				Quente a partir de
				<input
					type="number"
					step="1"
					bind:value={settings.scoring.hot}
					onblur={() => settle('hot')}
					class={inputClass}
				/>
			</label>
		</div>
		<div
			class="mt-3 flex overflow-hidden rounded-lg text-center text-xs font-medium"
			aria-hidden="true"
		>
			<span class="flex-1 bg-sky-100 px-1 py-1.5 text-sky-800">
				❄️ Frio<br />até {settings.scoring.warm - 1}
			</span>
			<span class="flex-1 bg-amber-100 px-1 py-1.5 text-amber-800">
				🌤️ Morno<br />{settings.scoring.warm} a {settings.scoring.hot - 1}
			</span>
			<span class="flex-1 bg-red-100 px-1 py-1.5 text-red-800">
				🔥 Quente<br />{settings.scoring.hot} ou mais
			</span>
		</div>
		<p class="mt-3 text-sm text-gray-700">Pontuação máxima deste formulário: {max}</p>
		{#if unreachable}
			<p class="mt-1 text-sm text-amber-700">
				Ninguém chega a Quente: o valor está acima da pontuação máxima. Baixe o valor ou dê mais
				pontos às opções.
			</p>
		{/if}
		<p class="mt-1 text-xs text-gray-500">
			Abra uma pergunta de escolha e diga quantos pontos vale cada opção.
		</p>
	{/if}
	{#each problems as p (p)}<p class="mt-1 text-sm text-red-600">{translated(p)}</p>{/each}
</div>
