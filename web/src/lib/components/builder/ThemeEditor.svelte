<script lang="ts">
	import type { Theme } from '#lib/design.ts';
	import {
		FONTS,
		MODES,
		RADII,
		TRANSITIONS,
		themeTransition,
		themeMode,
		colorHint,
		isHexColor,
		loadFont,
		translateDesignProblem
	} from '#lib/theme.ts';
	import ImageInput from './ImageInput.svelte';

	// Card to edit colors, font, corner radius, logo and cover image.
	let {
		theme = $bindable(),
		problems = []
	}: {
		theme: Theme;
		/** Raw API problems starting with "theme.". */
		problems?: string[];
	} = $props();

	// Preload every font so the select can show each option in its own font.
	$effect(() => {
		for (const f of FONTS) void loadFont(f.id);
	});

	let mode = $derived(themeMode(theme));

	let isDefault = $derived(
		!theme.mode &&
			!theme.primary_color &&
			!theme.text_color &&
			!theme.transition &&
			!theme.background_color &&
			!theme.font &&
			!theme.radius &&
			!theme.logo_url &&
			!theme.cover_url
	);

	function reset() {
		theme = {};
	}

	const inputClass =
		'rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
</script>

{#snippet colorField(
	label: string,
	key: 'primary_color' | 'background_color' | 'text_color',
	fallback: string
)}
	<div class="text-sm text-gray-700">
		<label for="theme-{key}-text" class="block">{label}</label>
		<div class="mt-1 flex items-center gap-2">
			<input
				type="color"
				value={isHexColor(theme[key]) ? theme[key] : fallback}
				oninput={(e) => (theme[key] = e.currentTarget.value)}
				aria-label="Escolher: {label}"
				class="h-9 w-12 cursor-pointer rounded border border-gray-300 bg-white p-0.5"
			/>
			<input
				id="theme-{key}-text"
				type="text"
				bind:value={theme[key]}
				placeholder={fallback}
				maxlength="7"
				spellcheck="false"
				class="w-28 font-mono {inputClass}"
			/>
			{#if theme[key]}
				<button
					type="button"
					onclick={() => (theme[key] = '')}
					class="text-xs text-gray-500 hover:text-gray-700"
				>
					Padrão
				</button>
			{/if}
		</div>
		{#if colorHint(theme[key])}
			<span class="mt-1 block text-xs text-amber-700">{colorHint(theme[key])}</span>
		{/if}
	</div>
{/snippet}

<div class="space-y-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
	<div class="flex items-center justify-between">
		<p class="text-sm font-medium text-gray-700">Tema</p>
		<button
			type="button"
			onclick={reset}
			disabled={isDefault}
			class="text-sm text-brand-800 hover:text-brand-900 disabled:text-gray-400"
		>
			Restaurar padrão
		</button>
	</div>

	<fieldset>
		<legend class="text-sm text-gray-700">Estilo</legend>
		<div class="mt-1 grid grid-cols-2 gap-2">
			{#each MODES as m (m.id)}
				<label
					class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2 text-sm {mode ===
					m.id
						? 'border-brand-500 bg-brand-50 text-brand-800'
						: 'border-gray-300 text-gray-700 hover:border-brand-300'}"
				>
					<input
						type="radio"
						name="theme-mode"
						value={m.id}
						checked={mode === m.id}
						onchange={() => (theme.mode = m.id === 'dark' ? undefined : m.id)}
						class="sr-only"
					/>
					<span
						aria-hidden="true"
						class="size-5 rounded-full border border-gray-300 {m.id === 'dark'
							? 'bg-[#050807]'
							: 'bg-[#f5f5f3]'}"
					></span>
					{m.label}
				</label>
			{/each}
		</div>
	</fieldset>

	<div class="grid gap-4 sm:grid-cols-2">
		{@render colorField('Cor principal', 'primary_color', '#17b867')}
		{@render colorField(
			'Cor de fundo',
			'background_color',
			mode === 'dark' ? '#050807' : '#f5f5f3'
		)}
		{@render colorField('Cor do texto', 'text_color', mode === 'dark' ? '#ffffff' : '#111311')}
	</div>

	<fieldset>
		<legend class="text-sm text-gray-700">Transição entre etapas</legend>
		<div class="mt-1 flex flex-wrap gap-2">
			{#each TRANSITIONS as t (t.id)}
				<label
					class="cursor-pointer rounded-lg border px-3 py-1.5 text-sm {themeTransition(theme) ===
					t.id
						? 'border-brand-500 bg-brand-50 text-brand-800'
						: 'border-gray-300 text-gray-700 hover:border-brand-300'}"
				>
					<input
						type="radio"
						name="theme-transition"
						value={t.id}
						checked={themeTransition(theme) === t.id}
						onchange={() => (theme.transition = t.id === 'up' ? undefined : t.id)}
						class="sr-only"
					/>
					{t.label}
				</label>
			{/each}
		</div>
		<p class="mt-1 text-xs text-gray-500">
			A pré-visualização mostra a transição ao trocar. Quem pede menos animação no sistema não vê
			nenhuma.
		</p>
	</fieldset>

	<label class="block text-sm text-gray-700">
		Fonte
		<select bind:value={theme.font} class="mt-1 w-full {inputClass}">
			<option value={undefined}>Padrão do sistema</option>
			{#each FONTS as f (f.id)}
				<option value={f.id} style="font-family: {f.family}">{f.label}</option>
			{/each}
		</select>
	</label>

	<fieldset>
		<legend class="text-sm text-gray-700">Arredondamento</legend>
		<div class="mt-1 flex flex-wrap gap-2">
			{#each RADII as r (r.id)}
				<label
					class="cursor-pointer border px-3 py-1.5 text-sm {(theme.radius ?? '') === r.id
						? 'border-brand-500 bg-brand-50 text-brand-800'
						: 'border-gray-300 text-gray-700 hover:border-brand-300'}"
					style:border-radius={r.radius}
				>
					<input
						type="radio"
						name="theme-radius"
						value={r.id}
						bind:group={theme.radius}
						class="sr-only"
					/>
					{r.label}
				</label>
			{/each}
		</div>
	</fieldset>

	<ImageInput bind:value={theme.logo_url} label="Logo" />
	<ImageInput bind:value={theme.cover_url} label="Imagem de capa" />

	{#each problems as p (p)}<p class="text-sm text-red-600">{translateDesignProblem(p)}</p>{/each}
</div>
