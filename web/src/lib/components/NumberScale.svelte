<script lang="ts">
	import type { Field } from '#lib/forms.ts';

	// Number questions shown as stars, faces, 0-10 (nps) or a slider.
	let {
		field,
		value,
		disabled = false,
		error,
		labelledby,
		errId,
		onchange
	}: {
		field: Field;
		value: number | undefined;
		disabled?: boolean;
		error?: string;
		labelledby: string;
		/** Id of the error paragraph, for aria-describedby. */
		errId: string;
		onchange: (v: number) => void;
	} = $props();

	const faces = [
		['😞', 'Muito ruim'],
		['🙁', 'Ruim'],
		['😐', 'Regular'],
		['🙂', 'Bom'],
		['😄', 'Muito bom']
	];
	const format = (n: number) => new Intl.NumberFormat('pt-BR').format(n);
	const withUnit = (n: number) => `${field.prefix ?? ''}${format(n)}${field.suffix ?? ''}`;

	let min = $derived(field.min ?? 0);
	let max = $derived(field.max ?? 100);
	let step = $derived(field.step && field.step > 0 ? field.step : 1);
	// Starting position: the middle, on a value the step can reach.
	let middle = $derived(Math.min(max, min + Math.round((max - min) / 2 / step) * step));
	let stars = $derived(
		Array.from(
			{ length: Math.max(0, (field.max ?? 5) - (field.min ?? 1) + 1) },
			(_, i) => i + (field.min ?? 1)
		)
	);

	const card =
		'group grid cursor-pointer place-items-center rounded-(--fb-radius) border border-(--fb-field-line) bg-(--fb-field) text-(--fb-text) transition hover:border-(--fb-field-hover) hover:bg-(--fb-option-hover) has-checked:border-(--fb-primary) has-checked:bg-(--fb-primary-soft) has-checked:ring-1 has-checked:ring-(--fb-primary-ring) has-focus-visible:ring-2 has-focus-visible:ring-(--fb-primary-ring) has-disabled:cursor-not-allowed has-disabled:opacity-60';

	// Last tapped value: its star or face bounces once (the key replays it on a new tap).
	let tapped = $state<{ n: number; id: number }>();
	let taps = 0;

	// A tap that keeps the middle value fires no input event: count it as the answer.
	function commit(el: HTMLInputElement) {
		if (value === undefined) onchange(el.valueAsNumber);
	}
</script>

{#snippet radio(n: number, label: string)}
	<input
		class="sr-only"
		type="radio"
		name={field.id}
		value={n}
		checked={value === n}
		{disabled}
		aria-label={label}
		onchange={() => {
			tapped = { n, id: ++taps };
			onchange(n);
		}}
	/>
{/snippet}

{#if field.display === 'slider'}
	<div class="mt-3">
		<div class="mb-2 text-center text-3xl font-bold text-(--fb-text) tabular-nums">
			{#if value !== undefined}{withUnit(value)}{:else}<span
					class="text-base font-medium text-(--fb-muted)"
				>
					Arraste para responder
				</span>{/if}
		</div>
		<input
			type="range"
			{min}
			{max}
			{step}
			value={value ?? middle}
			{disabled}
			aria-labelledby={labelledby}
			aria-valuetext={value !== undefined ? withUnit(value) : 'Arraste para responder'}
			aria-invalid={error ? true : undefined}
			aria-describedby={error ? errId : undefined}
			class="h-11 w-full cursor-pointer appearance-none bg-transparent focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 [&::-moz-range-thumb]:size-7 [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-4 [&::-moz-range-thumb]:border-(--fb-bg) [&::-moz-range-thumb]:bg-(--fb-primary) [&::-moz-range-track]:h-2 [&::-moz-range-track]:rounded-full [&::-moz-range-track]:bg-(--fb-track) [&::-webkit-slider-runnable-track]:h-2 [&::-webkit-slider-runnable-track]:rounded-full [&::-webkit-slider-runnable-track]:bg-(--fb-track) [&::-webkit-slider-thumb]:-mt-2.5 [&::-webkit-slider-thumb]:size-7 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border-4 [&::-webkit-slider-thumb]:border-(--fb-bg) [&::-webkit-slider-thumb]:bg-(--fb-primary) [&::-webkit-slider-thumb]:shadow-md focus-visible:[&::-webkit-slider-thumb]:ring-2 focus-visible:[&::-webkit-slider-thumb]:ring-(--fb-primary-ring) {value ===
			undefined
				? 'opacity-70'
				: ''}"
			oninput={(e) => onchange(e.currentTarget.valueAsNumber)}
			onchange={(e) => commit(e.currentTarget)}
			onpointerup={(e) => commit(e.currentTarget)}
			onkeyup={(e) => {
				if (/^(Arrow|Home$|End$|Page)/.test(e.key)) commit(e.currentTarget);
			}}
		/>
		<div class="flex justify-between text-sm text-(--fb-muted)">
			<span>{withUnit(min)}</span><span>{withUnit(max)}</span>
		</div>
	</div>
{:else}
	<div
		role="radiogroup"
		aria-labelledby={labelledby}
		aria-describedby={error ? errId : undefined}
		class="mt-3"
	>
		{#if field.display === 'stars'}
			<div class="flex flex-wrap gap-1">
				{#each stars as n (n)}
					<label
						class="grid size-11 cursor-pointer place-items-center rounded-(--fb-radius) text-4xl leading-none transition hover:scale-110 has-focus-visible:ring-2 has-focus-visible:ring-(--fb-primary-ring) has-disabled:cursor-not-allowed has-disabled:opacity-60 {value !==
							undefined && value >= n
							? 'text-(--fb-primary)'
							: 'text-(--fb-field-hover)'}"
					>
						{@render radio(
							n,
							`${n} ${n === 1 ? 'estrela' : 'estrelas'}`
						)}{#key tapped?.n === n ? tapped.id : 0}<span
								aria-hidden="true"
								class="inline-block {tapped?.n === n ? 'fb-bounce' : ''}"
							>
								★
							</span>{/key}
					</label>
				{/each}
			</div>
		{:else if field.display === 'faces'}
			<div class="grid grid-cols-5 gap-1.5">
				{#each faces as [face, label], i (face)}
					<label class="{card} gap-1 px-0.5 py-2.5 text-center">
						{@render radio(i + 1, label)}
						{#key tapped?.n === i + 1 ? tapped.id : 0}<span
								class="text-2xl leading-none {tapped?.n === i + 1 ? 'fb-bounce' : ''}"
								aria-hidden="true"
							>
								{face}
							</span>{/key}
						<span class="text-[11px] leading-tight text-(--fb-muted)" aria-hidden="true">
							{label}
						</span>
					</label>
				{/each}
			</div>
		{:else}
			<div class="grid grid-cols-6 gap-1.5 sm:grid-cols-11">
				{#each Array.from({ length: 11 }, (_, i) => i) as n (n)}
					<label
						class="{card} min-h-11 text-base font-medium has-checked:bg-(--fb-primary)! has-checked:text-(--fb-on-primary)"
					>
						{@render radio(
							n,
							`${n}${n === 0 ? ', Nada provável' : n === 10 ? ', Muito provável' : ''}`
						)}<span aria-hidden="true">{n}</span>
					</label>
				{/each}
			</div>
			<div class="mt-2 flex justify-between text-xs text-(--fb-muted)" aria-hidden="true">
				<span>Nada provável</span><span>Muito provável</span>
			</div>
		{/if}
	</div>
{/if}

<style>
	.fb-bounce {
		animation: fb-bounce 380ms cubic-bezier(0.3, 1.6, 0.5, 1);
	}
	@keyframes fb-bounce {
		0% {
			transform: scale(1);
		}
		40% {
			transform: scale(1.35) translateY(-4px);
		}
		100% {
			transform: scale(1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fb-bounce {
			animation: none;
		}
	}
</style>
