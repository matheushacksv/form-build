<script lang="ts">
	import { DEFAULT_EFFECT_EMOJI, EFFECTS, playEffect, type Effect } from '#lib/effects.ts';

	let { effect = $bindable(), label }: { effect: Effect | undefined; label: string } = $props();
	let button: HTMLButtonElement | undefined = $state();

	function pick(kind: string) {
		if (!kind) effect = undefined;
		else if (kind === 'emoji')
			effect = { kind: 'emoji', emoji: effect?.emoji || DEFAULT_EFFECT_EMOJI };
		else effect = { kind: kind as Effect['kind'] };
	}
</script>

<div class="text-sm text-gray-700">
	<span class="block font-medium">{label}</span>
	<div class="mt-1 flex flex-wrap items-center gap-2">
		<select
			aria-label={label}
			value={effect?.kind ?? ''}
			onchange={(e) => pick(e.currentTarget.value)}
			class="min-w-0 flex-1 rounded-lg border-gray-300 text-sm"
		>
			<option value="">Sem efeito</option>
			{#each EFFECTS as e (e.kind)}<option value={e.kind}>{e.label}</option>{/each}
		</select>
		{#if effect?.kind === 'emoji'}
			<input
				bind:value={effect.emoji}
				maxlength="16"
				aria-label="Emoji que cai"
				class="w-20 rounded-lg border-gray-300 text-sm"
			/>
		{/if}
		{#if effect}
			<button
				type="button"
				bind:this={button}
				onclick={() => playEffect(effect, button)}
				class="rounded-lg border border-gray-300 px-2.5 py-1.5 text-sm text-gray-700 hover:bg-gray-50"
			>
				Ver
			</button>
		{/if}
	</div>
	{#if effect?.kind === 'money'}
		<p class="mt-1 text-xs text-amber-700">
			Use quando combinar com a resposta. Prometer ganho fácil pode reprovar anúncios.
		</p>
	{/if}
</div>
