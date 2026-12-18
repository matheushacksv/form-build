<script lang="ts">
	import { BLOCK_KINDS, type BlockKind } from '#lib/blocks.ts';
	import { FIELD_TYPES, type Field, type FieldType } from '#lib/forms.ts';

	// "Add" buttons in two groups: questions (with ready-made ratings) and content.
	/** Number question with a display and its limits already set. */
	type Preset = Pick<Field, 'display' | 'min' | 'max' | 'step'>;

	let {
		onfield,
		onblock
	}: {
		onfield: (type: FieldType, preset?: Preset) => void;
		onblock: (kind: BlockKind) => void;
	} = $props();

	const PRESETS: { label: string; preset: Preset }[] = [
		{ label: 'Nota com estrelas', preset: { display: 'stars', min: 1, max: 5 } },
		{ label: 'Nota de 0 a 10', preset: { display: 'nps', min: 0, max: 10 } },
		{ label: 'Carinhas', preset: { display: 'faces', min: 1, max: 5 } },
		{ label: 'Régua deslizante', preset: { display: 'slider', min: 0, max: 100, step: 1 } }
	];

	const buttonClass =
		'rounded-lg border border-gray-300 px-2.5 py-1 text-sm hover:border-brand-400 hover:bg-brand-50';
	const groupClass = 'mb-1.5 text-xs font-semibold tracking-wide text-gray-500 uppercase';
</script>

<div class="space-y-3">
	<div>
		<p class={groupClass}>Perguntas</p>
		<div class="flex flex-wrap gap-2">
			{#each FIELD_TYPES as t (t.type)}
				<button type="button" onclick={() => onfield(t.type)} class={buttonClass}>
					{t.label}
				</button>
			{/each}
			{#each PRESETS as p (p.label)}
				<button type="button" onclick={() => onfield('number', p.preset)} class={buttonClass}>
					{p.label}
				</button>
			{/each}
		</div>
	</div>
	<div>
		<p class={groupClass}>Conteúdo</p>
		<div class="flex flex-wrap gap-2">
			{#each BLOCK_KINDS as b (b.kind)}
				<button
					type="button"
					onclick={() => onblock(b.kind)}
					title={b.hint}
					aria-label="{b.label}. {b.hint}"
					class={buttonClass}
				>
					{b.label}
				</button>
			{/each}
		</div>
	</div>
</div>
