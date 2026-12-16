<script lang="ts">
	import {
		OPERATORS_BY_TYPE,
		defaultRuleValue,
		needsValue,
		operatorLabel,
		type Condition,
		type Field,
		type Rule
	} from '#lib/forms.ts';

	let {
		condition = $bindable(),
		candidates,
		label = 'Mostrar esta pergunta só em certas condições'
	}: {
		condition: Condition | undefined;
		/** Fields placed before the one being edited: the only ones a rule may reference. */
		candidates: Field[];
		/** Text of the on/off checkbox. */
		label?: string;
	} = $props();

	const inputClass =
		'rounded-lg border-gray-300 py-1.5 text-sm focus:border-indigo-500 focus:ring-indigo-500';

	function newRule(target: Field): Rule {
		const operator = OPERATORS_BY_TYPE[target.type][0];
		return { field: target.id, operator, value: defaultRuleValue(target) };
	}

	function toggle(enabled: boolean) {
		condition = enabled
			? { logic: 'all', rules: [newRule(candidates[candidates.length - 1])] }
			: undefined;
	}

	function targetOf(rule: Rule): Field | undefined {
		return candidates.find((f) => f.id === rule.field);
	}

	function changeField(rule: Rule, id: string) {
		const target = candidates.find((f) => f.id === id);
		if (target) Object.assign(rule, newRule(target));
	}

	function changeOperator(rule: Rule, target: Field) {
		if (!needsValue(rule.operator)) delete rule.value;
		else if (rule.value === undefined) rule.value = defaultRuleValue(target);
	}

	function removeRule(i: number) {
		if (!condition) return;
		condition.rules.splice(i, 1);
		if (condition.rules.length === 0) condition = undefined;
	}
</script>

{#if candidates.length === 0 && !condition}
	<p class="text-sm text-gray-500">Para usar condições, coloque isto depois de alguma pergunta.</p>
{:else}
	<label class="flex items-center gap-2 text-sm text-gray-700">
		<input
			type="checkbox"
			class="rounded border-gray-300 text-indigo-600"
			checked={!!condition}
			onchange={(e) => toggle(e.currentTarget.checked)}
		/>
		{label}
	</label>

	{#if condition}
		<div class="mt-3 space-y-2 rounded-lg border border-indigo-100 bg-indigo-50/50 p-3">
			<p class="text-sm text-gray-700">
				Mostrar quando
				<select bind:value={condition.logic} class="mx-1 {inputClass}">
					<option value="all">todas as regras</option>
					<option value="any">qualquer regra</option>
				</select>
				for verdadeira:
			</p>

			{#each condition.rules as rule, i (i)}
				{@const target = targetOf(rule)}
				<div class="flex flex-wrap items-center gap-2">
					<select
						value={rule.field}
						onchange={(e) => changeField(rule, e.currentTarget.value)}
						class="max-w-56 {inputClass} {target ? '' : 'border-red-400'}"
						aria-label="Pergunta da regra {i + 1}"
					>
						{#if !target}<option value={rule.field}>⚠ pergunta inválida ({rule.field})</option>{/if}
						{#each candidates as c, ci (ci)}
							<option value={c.id}>{c.label || c.id}</option>
						{/each}
					</select>

					{#if target}
						<select
							bind:value={rule.operator}
							onchange={() => changeOperator(rule, target)}
							class={inputClass}
							aria-label="Operador da regra {i + 1}"
						>
							{#each OPERATORS_BY_TYPE[target.type] as op (op)}
								<option value={op}>{operatorLabel(op, target.type)}</option>
							{/each}
						</select>

						{#if needsValue(rule.operator)}
							{#if target.type === 'number'}
								<input
									type="number"
									step="any"
									bind:value={rule.value}
									class="w-32 {inputClass}"
									aria-label="Valor"
								/>
							{:else if target.type === 'date'}
								<input type="date" bind:value={rule.value} class={inputClass} aria-label="Valor" />
							{:else if target.type === 'checkbox'}
								<select bind:value={rule.value} class={inputClass} aria-label="Valor">
									<option value={true}>marcada</option>
									<option value={false}>desmarcada</option>
								</select>
							{:else if target.type === 'single_choice' || target.type === 'multiple_choice'}
								<select bind:value={rule.value} class="max-w-56 {inputClass}" aria-label="Valor">
									{#each target.options ?? [] as o (o.value)}
										<option value={o.value}>{o.label || o.value}</option>
									{/each}
								</select>
							{:else}
								<input
									type="text"
									bind:value={rule.value}
									placeholder={target.type === 'phone' ? 'ex.: +55 ou +5511' : ''}
									class="w-48 {inputClass}"
									aria-label="Valor"
								/>
							{/if}
						{/if}
					{/if}

					<button
						type="button"
						onclick={() => removeRule(i)}
						class="rounded px-2 py-1 text-sm text-gray-500 hover:bg-gray-200"
						aria-label="Remover regra {i + 1}"
					>
						✕
					</button>
				</div>
			{/each}

			{#if candidates.length > 0}
				<button
					type="button"
					onclick={() => condition?.rules.push(newRule(candidates[candidates.length - 1]))}
					class="text-sm font-medium text-indigo-600 hover:text-indigo-800"
				>
					+ Adicionar regra
				</button>
			{:else}
				<p class="text-sm text-red-700">
					Não há perguntas antes daqui: as regras precisam usar perguntas que vêm antes.
				</p>
			{/if}
		</div>
	{/if}
{/if}
