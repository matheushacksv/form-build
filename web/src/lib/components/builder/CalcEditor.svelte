<script lang="ts">
	import { MAX_CALC_STEPS, calculate, type Calc, type CalcOp, type CalcStep } from '#lib/calc.ts';
	import type { Answers } from '#lib/conditions.ts';
	import { fieldTitle, type Field } from '#lib/forms.ts';

	// Plain-words calculator: starts from a number question, then a few steps in order.
	let {
		block = $bindable(),
		candidates,
		inputClass
	}: {
		block: { calc?: Calc; prefix?: string; suffix?: string };
		/** Earlier fields; only number questions are offered. */
		candidates: Field[];
		inputClass: string;
	} = $props();

	const OPS: { op: CalcOp; label: string }[] = [
		{ op: 'multiply', label: 'Multiplicar por' },
		{ op: 'divide', label: 'Dividir por' },
		{ op: 'add', label: 'Somar' },
		{ op: 'subtract', label: 'Diminuir' },
		{ op: 'percent', label: 'Pegar só uma parte (%)' }
	];

	let numbers = $derived(candidates.filter((f) => f.type === 'number'));
	let steps = $derived(block.calc?.steps ?? []);

	function start(id: string) {
		if (!id) block.calc = undefined;
		else block.calc = { ...block.calc, field: id };
	}
	function setSteps(next: CalcStep[]) {
		if (block.calc) block.calc = { ...block.calc, steps: next };
	}
	const addStep = () => setSteps([...steps, { op: 'multiply', value: 1 }]);
	const removeStep = (i: number) => setSteps(steps.filter((_, j) => j !== i));
	function patch(i: number, change: Partial<CalcStep>) {
		setSteps(steps.map((s, j) => (j === i ? { ...s, ...change } : s)));
	}
	function pickValueSource(i: number, id: string) {
		patch(i, id ? { field: id, value: undefined } : { field: undefined, value: 1 });
	}

	// Example: the middle of each used question's range, or 100.
	let example = $derived.by(() => {
		const calc = block.calc;
		if (!calc) return undefined;
		const answers: Answers = {};
		const sample: Record<string, number> = {};
		for (const id of [calc.field, ...steps.map((s) => s.field)]) {
			const f = numbers.find((n) => n.id === id);
			if (!id || !f) continue;
			const mid =
				f.min !== undefined && f.max !== undefined
					? Math.round(((f.min + f.max) / 2) * 100) / 100
					: 100;
			answers[id] = mid;
			sample[id] = mid;
		}
		const result = calculate(calc, answers);
		if (result === undefined) return undefined;
		const fmt = (n: number) => n.toLocaleString('pt-BR', { maximumFractionDigits: 2 });
		return `Exemplo: se a resposta for ${fmt(sample[calc.field] ?? 100)}, aparece ${block.prefix ?? ''}${fmt(result)}${block.suffix ?? ''}`;
	});
</script>

<div class="space-y-3">
	{#if numbers.length === 0}
		<p class="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800">
			Adicione antes uma pergunta de número (a régua deslizante combina bem).
		</p>
	{:else}
		<label class="block text-sm text-gray-700">
			Começar com a resposta de
			<select
				value={block.calc?.field ?? ''}
				onchange={(e) => start(e.currentTarget.value)}
				class="mt-1 {inputClass}"
			>
				<option value="">Escolha uma pergunta</option>
				{#each numbers as n (n.id)}<option value={n.id}>{fieldTitle(n)}</option>{/each}
			</select>
		</label>
	{/if}

	{#if block.calc}
		<fieldset class="space-y-2">
			<legend class="text-sm text-gray-700">Depois, faça estas contas, na ordem</legend>
			{#each steps as step, i (i)}
				<div class="flex flex-wrap items-center gap-2">
					<select
						value={step.op}
						onchange={(e) => patch(i, { op: e.currentTarget.value as CalcOp })}
						aria-label="Conta {i + 1}"
						class="{inputClass} !w-auto min-w-0 flex-1"
					>
						{#each OPS as o (o.op)}<option value={o.op}>{o.label}</option>{/each}
					</select>
					<select
						value={step.field ?? ''}
						onchange={(e) => pickValueSource(i, e.currentTarget.value)}
						aria-label="Valor da conta {i + 1}"
						class="{inputClass} !w-auto min-w-0 flex-1"
					>
						<option value="">Número fixo</option>
						{#each numbers as n (n.id)}
							<option value={n.id}>{fieldTitle(n)}</option>
						{/each}
					</select>
					{#if !step.field}
						<input
							type="number"
							step="any"
							value={step.value ?? ''}
							oninput={(e) =>
								patch(i, {
									value: e.currentTarget.value === '' ? undefined : e.currentTarget.valueAsNumber
								})}
							aria-label="Número da conta {i + 1}"
							class="{inputClass} !w-24"
						/>
					{/if}
					<button
						type="button"
						onclick={() => removeStep(i)}
						aria-label="Remover conta {i + 1}"
						class="rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100"
					>
						✕
					</button>
				</div>
			{/each}
			{#if steps.length < MAX_CALC_STEPS}
				<button
					type="button"
					class="text-sm font-medium text-brand-800 hover:text-brand-900"
					onclick={addStep}
				>
					+ Adicionar conta
				</button>
			{:else}
				<p class="text-xs text-gray-500">Máximo de {MAX_CALC_STEPS} contas.</p>
			{/if}
		</fieldset>
	{/if}

	<div class="grid gap-3 sm:grid-cols-2">
		<label class="text-sm text-gray-700">
			Texto antes
			<input bind:value={block.prefix} maxlength="12" placeholder="R$ " class="mt-1 {inputClass}" />
		</label>
		<label class="text-sm text-gray-700">
			Texto depois
			<input
				bind:value={block.suffix}
				maxlength="30"
				placeholder=" por ano"
				class="mt-1 {inputClass}"
			/>
		</label>
	</div>
	{#if example}<p class="rounded-lg bg-brand-50 px-3 py-2 text-sm text-brand-900">{example}</p>{/if}
	<p class="text-xs text-gray-500">É uma estimativa: explique no texto como chegou nela.</p>
</div>
