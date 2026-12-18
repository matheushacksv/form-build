<script lang="ts">
	import type { Field } from '#lib/forms.ts';

	// "Como responder" of a number question: typing, stars, 0-10, faces or slider.
	let { field = $bindable(), inputClass }: { field: Field; inputClass: string } = $props();

	type Mode = 'typing' | 'stars' | 'nps' | 'faces' | 'slider';

	function setMode(mode: Mode) {
		field.display = mode === 'typing' ? undefined : mode;
		field.step = undefined;
		field.prefix = undefined;
		field.suffix = undefined;
		if (mode === 'stars' || mode === 'faces') [field.min, field.max] = [1, 5];
		else if (mode === 'nps') [field.min, field.max] = [0, 10];
		else if (mode === 'slider') [field.min, field.max, field.step] = [0, 100, 1];
		else [field.min, field.max] = [undefined, undefined];
	}
</script>

<div class="mt-3 grid gap-3 sm:grid-cols-2">
	<label class="text-sm text-gray-700 sm:col-span-2">
		Como responder
		<select
			value={field.display ?? 'typing'}
			onchange={(e) => setMode(e.currentTarget.value as Mode)}
			class="mt-1 {inputClass}"
		>
			<option value="typing">Digitar o número</option>
			<option value="stars">Estrelas</option>
			<option value="nps">Nota de 0 a 10</option>
			<option value="faces">Carinhas</option>
			<option value="slider">Régua deslizante</option>
		</select>
	</label>
	{#if field.display === 'stars'}
		<label class="text-sm text-gray-700">
			Quantidade de estrelas
			<select
				value={field.max ?? 5}
				onchange={(e) => {
					field.min = 1;
					field.max = Number(e.currentTarget.value);
				}}
				class="mt-1 {inputClass}"
			>
				{#each [3, 4, 5, 6, 7, 8, 9, 10] as n (n)}<option value={n}>{n}</option>{/each}
			</select>
		</label>
	{:else if field.display === 'slider'}
		<label class="text-sm text-gray-700">
			Mínimo
			<input type="number" step="any" bind:value={field.min} class="mt-1 {inputClass}" />
		</label>
		<label class="text-sm text-gray-700">
			Máximo
			<input type="number" step="any" bind:value={field.max} class="mt-1 {inputClass}" />
		</label>
		<label class="text-sm text-gray-700">
			De quanto em quanto
			<input
				type="number"
				min="0.01"
				step="any"
				bind:value={field.step}
				class="mt-1 {inputClass}"
			/>
		</label>
		<span class="hidden sm:block"></span>
		<label class="text-sm text-gray-700">
			Texto antes
			<input
				type="text"
				maxlength="12"
				placeholder="R$ "
				bind:value={field.prefix}
				class="mt-1 {inputClass}"
			/>
		</label>
		<label class="text-sm text-gray-700">
			Texto depois
			<input
				type="text"
				maxlength="12"
				placeholder=" mil"
				bind:value={field.suffix}
				class="mt-1 {inputClass}"
			/>
		</label>
	{/if}
</div>
