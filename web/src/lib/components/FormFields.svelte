<script lang="ts">
	import type { Answers } from '#lib/conditions.ts';
	import type { Field } from '#lib/forms.ts';
	import PhoneInput from './PhoneInput.svelte';

	// Renders answerable inputs for the visible fields. Shared by the builder preview
	// and the public form page.
	let {
		fields,
		visible,
		answers = $bindable(),
		errors = {},
		disabled = false
	}: {
		fields: Field[];
		visible: Set<string>;
		answers: Answers;
		errors?: Record<string, string>;
		disabled?: boolean;
	} = $props();

	const inputClass =
		'mt-1 w-full rounded-(--fb-radius) border-gray-300 focus:border-(--fb-primary) focus:ring-(--fb-primary) disabled:bg-gray-50';

	function toggleMulti(id: string, value: string, checked: boolean) {
		const current = (answers[id] as string[] | undefined) ?? [];
		answers[id] = checked ? [...current, value] : current.filter((v) => v !== value);
	}
</script>

<div class="space-y-6">
	{#each fields as f, fi (fi)}
		{#if visible.has(f.id)}
			{@const err = errors[f.id]}
			{@const inputId = `q-${f.id}`}
			<div>
				{#if f.type === 'checkbox'}
					<label class="flex items-center gap-2 text-gray-800">
						<input
							id={inputId}
							type="checkbox"
							{disabled}
							checked={answers[f.id] === true}
							onchange={(e) => (answers[f.id] = e.currentTarget.checked)}
							class="rounded border-gray-300 text-(--fb-primary)"
						/>
						{f.label}{#if f.required}<span class="text-red-600"> *</span>{/if}
					</label>
				{:else}
					<label
						for={f.type === 'single_choice' || f.type === 'multiple_choice' ? undefined : inputId}
						class="block font-medium text-gray-800"
					>
						{f.label || 'Pergunta sem texto'}{#if f.required}<span class="text-red-600">
								*
							</span>{/if}
					</label>
				{/if}
				{#if f.description}<p class="text-sm text-gray-500">{f.description}</p>{/if}

				{#if f.type === 'short_text' || f.type === 'email'}
					<input
						id={inputId}
						type={f.type === 'email' ? 'email' : 'text'}
						{disabled}
						placeholder={f.placeholder}
						maxlength={f.max_length}
						value={(answers[f.id] as string) ?? ''}
						oninput={(e) => (answers[f.id] = e.currentTarget.value)}
						class={inputClass}
					/>
				{:else if f.type === 'phone'}
					<PhoneInput
						id={inputId}
						{disabled}
						{inputClass}
						defaultCountry={f.default_country}
						value={answers[f.id] as string | undefined}
						onchange={(v: string) => (answers[f.id] = v)}
					/>
				{:else if f.type === 'long_text'}
					<textarea
						id={inputId}
						rows="4"
						{disabled}
						placeholder={f.placeholder}
						maxlength={f.max_length}
						value={(answers[f.id] as string) ?? ''}
						oninput={(e) => (answers[f.id] = e.currentTarget.value)}
						class={inputClass}></textarea>
				{:else if f.type === 'number'}
					<input
						id={inputId}
						type="number"
						step="any"
						{disabled}
						min={f.min}
						max={f.max}
						placeholder={f.placeholder}
						value={answers[f.id] ?? ''}
						oninput={(e) =>
							(answers[f.id] =
								e.currentTarget.value === '' ? undefined : e.currentTarget.valueAsNumber)}
						class={inputClass}
					/>
				{:else if f.type === 'date'}
					<input
						id={inputId}
						type="date"
						{disabled}
						value={(answers[f.id] as string) ?? ''}
						oninput={(e) => (answers[f.id] = e.currentTarget.value)}
						class={inputClass}
					/>
				{:else if f.type === 'single_choice'}
					<div class="mt-1 space-y-1" role="radiogroup" aria-label={f.label}>
						{#each f.options ?? [] as o (o.value)}
							<label class="flex items-center gap-2 text-gray-700">
								<input
									type="radio"
									name={inputId}
									{disabled}
									checked={answers[f.id] === o.value}
									onchange={() => (answers[f.id] = o.value)}
									class="border-gray-300 text-(--fb-primary)"
								/>
								{o.label}
							</label>
						{/each}
					</div>
				{:else if f.type === 'multiple_choice'}
					<div class="mt-1 space-y-1" role="group" aria-label={f.label}>
						{#each f.options ?? [] as o (o.value)}
							<label class="flex items-center gap-2 text-gray-700">
								<input
									type="checkbox"
									{disabled}
									checked={((answers[f.id] as string[] | undefined) ?? []).includes(o.value)}
									onchange={(e) => toggleMulti(f.id, o.value, e.currentTarget.checked)}
									class="rounded border-gray-300 text-(--fb-primary)"
								/>
								{o.label}
							</label>
						{/each}
					</div>
				{/if}

				{#if err}<p class="mt-1 text-sm text-red-600" role="alert">{err}</p>{/if}
			</div>
		{/if}
	{/each}
</div>
