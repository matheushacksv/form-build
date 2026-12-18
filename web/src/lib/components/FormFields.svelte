<script lang="ts">
	import { inputHints } from '#lib/autofill.ts';
	import { suggestEmail } from '#lib/email-typo.ts';
	import type { Answers } from '#lib/conditions.ts';
	import type { Field, Option } from '#lib/forms.ts';
	import BlockView from './BlockView.svelte';
	import FbIcon from './FbIcon.svelte';
	import PhoneInput from './PhoneInput.svelte';
	import NumberScale from './NumberScale.svelte';
	import { assetUrl } from '#lib/ending.ts';
	import { playEffect } from '#lib/effects.ts';

	// Renders answerable inputs for the visible fields. Shared by the builder preview
	// and the public form page.
	let {
		fields,
		visible,
		answers = $bindable(),
		errors = {},
		disabled = false,
		large = false,
		emailTips = $bindable({}),
		revealed = $bindable({}),
		onpick
	}: {
		fields: Field[];
		visible: Set<string>;
		answers: Answers;
		errors?: Record<string, string>;
		disabled?: boolean;
		/** The only question on screen: bigger title. */
		large?: boolean;
		/** E-mail questions whose typo tip ("Você quis dizer …?") is shown: set once the
		 * person leaves the field, or by the parent before moving on. */
		emailTips?: Record<string, boolean>;
		/** Gift blocks already revealed, by id. */
		revealed?: Record<string, boolean>;
		/** A choice option was clicked with the pointer (for auto-advance). */
		onpick?: (fieldId: string, option: Option) => void;
	} = $props();

	// Answers of hidden questions do not count in calculations.
	let shownAnswers = $derived(
		Object.fromEntries(Object.entries(answers).filter(([id]) => visible.has(id)))
	);

	const fieldBase =
		'mt-3 block min-h-12 w-full rounded-(--fb-radius) border bg-(--fb-field) px-4 py-3 text-base text-(--fb-text) shadow-none transition placeholder:text-(--fb-subtle) hover:border-(--fb-field-hover) focus:border-(--fb-primary) focus:ring-2 focus:ring-(--fb-primary-ring) focus:outline-none disabled:opacity-60';
	const inputClassFor = (err: string | undefined) =>
		`${fieldBase} ${err ? 'border-(--fb-error-line)' : 'border-(--fb-field-line)'}`;

	// Choice options are cards; the native input stays (visually hidden) for keyboard and screen readers.
	const optionClass =
		'group flex cursor-pointer items-center gap-3 rounded-(--fb-radius) border border-(--fb-field-line) bg-(--fb-field) px-4 py-3.5 transition hover:border-(--fb-field-hover) hover:bg-(--fb-option-hover) has-checked:border-(--fb-primary) has-checked:bg-(--fb-primary-soft) has-checked:ring-1 has-checked:ring-(--fb-primary-ring) has-focus-visible:ring-2 has-focus-visible:ring-(--fb-primary-ring) has-disabled:cursor-not-allowed has-disabled:opacity-60';
	const boxClass =
		'grid size-5 shrink-0 place-items-center rounded-md border-2 border-(--fb-field-line) text-(--fb-on-primary) transition group-has-checked:border-(--fb-primary) group-has-checked:bg-(--fb-primary)';

	// Group questions have no single control for the label to point to.
	const isGroup = (f: Field) =>
		f.type === 'single_choice' ||
		f.type === 'multiple_choice' ||
		(f.type === 'number' && !!f.display);

	// Picture cards: picture on top, marker and label below.
	const pictureClass =
		'group flex cursor-pointer flex-col overflow-hidden rounded-(--fb-radius) border border-(--fb-field-line) bg-(--fb-field) transition hover:border-(--fb-field-hover) hover:bg-(--fb-option-hover) has-checked:border-(--fb-primary) has-checked:bg-(--fb-primary-soft) has-checked:ring-1 has-checked:ring-(--fb-primary-ring) has-focus-visible:ring-2 has-focus-visible:ring-(--fb-primary-ring) has-disabled:cursor-not-allowed has-disabled:opacity-60';
	// Pictures that failed to load, by "<field>:<option>".
	let brokenPictures = $state<Record<string, boolean>>({});

	// Option whose effect already played, by question: picking it again must not replay it.
	const played: Record<string, string> = {};
	let formEl: HTMLElement | undefined = $state();
	function optionEffect(f: Field, o: Option, on: boolean) {
		if (!on) {
			// Unchecked (multiple choice): allow it to play again when re-checked.
			if (played[f.id] === o.value) delete played[f.id];
			return;
		}
		if (played[f.id] === o.value) return;
		played[f.id] = o.value;
		playEffect(o.effect, formEl);
	}

	// Arrow keys also change a radio group; only a pick with the pointer may auto-advance.
	let lastKeyAt = 0;

	function toggleMulti(id: string, value: string, checked: boolean) {
		const current = (answers[id] as string[] | undefined) ?? [];
		answers[id] = checked ? [...current, value] : current.filter((v) => v !== value);
	}
</script>

{#snippet required(f: Field)}
	{#if f.required}<span aria-hidden="true" class="text-(--fb-primary)"> *</span><span
			class="sr-only"
		>
			(obrigatória)
		</span>{/if}
{/snippet}

{#snippet checkBox()}
	<span class={boxClass}>
		<FbIcon name="check" class="size-3.5 opacity-0 transition group-has-checked:opacity-100" />
	</span>
{/snippet}

{#snippet choice(f: Field, o: Option, multi: boolean, pictures: boolean)}
	{@const url = assetUrl(o.image_url)}
	{@const broken = brokenPictures[`${f.id}:${o.value}`]}
	<label class={pictures ? pictureClass : optionClass}>
		{#if multi}
			<input
				type="checkbox"
				{disabled}
				checked={((answers[f.id] as string[] | undefined) ?? []).includes(o.value)}
				onchange={(e) => {
					toggleMulti(f.id, o.value, e.currentTarget.checked);
					optionEffect(f, o, e.currentTarget.checked);
				}}
				class="sr-only"
			/>
		{:else}
			<input
				type="radio"
				name="q-{f.id}"
				{disabled}
				checked={answers[f.id] === o.value}
				onkeydown={() => (lastKeyAt = Date.now())}
				onchange={() => {
					answers[f.id] = o.value;
					optionEffect(f, o, true);
					if (Date.now() - lastKeyAt > 150) onpick?.(f.id, o);
				}}
				class="sr-only"
			/>
		{/if}
		{#if pictures}
			<div
				class="grid aspect-4/3 w-full place-items-center overflow-hidden bg-(--fb-option-hover) text-4xl"
			>
				{#if url && !broken}
					<img
						src={url}
						alt=""
						loading="lazy"
						onerror={() => (brokenPictures[`${f.id}:${o.value}`] = true)}
						class="size-full object-cover"
					/>
				{:else if o.icon}<span aria-hidden="true">{o.icon}</span>{/if}
			</div>
			<div class="flex items-center gap-3 px-3.5 py-3">
				{@render marker(multi)}
				<span class="min-w-0 flex-1 text-[15px] font-medium text-(--fb-text)">{o.label}</span>
			</div>
		{:else}
			{@render marker(multi)}
			<span class="min-w-0 flex-1 text-[15px] font-medium text-(--fb-text)">
				{#if o.icon}<span aria-hidden="true" class="mr-2">{o.icon}</span>{/if}{o.label}
			</span>
		{/if}
	</label>
{/snippet}

{#snippet marker(multi: boolean)}
	{#if multi}
		{@render checkBox()}
	{:else}
		<span
			class="grid size-5 shrink-0 place-items-center rounded-full border-2 border-(--fb-field-line) transition group-has-checked:border-(--fb-primary)"
		>
			<span
				class="size-2.5 scale-0 rounded-full bg-(--fb-primary) transition group-has-checked:scale-100"
			></span>
		</span>
	{/if}
{/snippet}

<div bind:this={formEl} class="flex flex-col gap-7">
	{#each fields as f, fi (fi)}
		{#if f.type === 'block' && f.block}
			{#if visible.has(f.id) && f.block.kind !== 'loading'}<BlockView
					block={f.block}
					answers={shownAnswers}
					revealed={!!revealed[f.id]}
					onreveal={() => (revealed[f.id] = true)}
				/>{/if}
		{:else if visible.has(f.id)}
			{@const err = errors[f.id]}
			{@const inputId = `q-${f.id}`}
			{@const errId = `${inputId}-erro`}
			{@const inputClass = inputClassFor(err)}
			{@const labelClass = large
				? 'block text-xl leading-snug font-bold tracking-tight text-balance text-(--fb-text) sm:text-2xl'
				: 'block text-[15px] font-semibold text-(--fb-text)'}
			<div>
				{#if f.type === 'checkbox'}
					<label class={optionClass}>
						<input
							id={inputId}
							type="checkbox"
							{disabled}
							checked={answers[f.id] === true}
							onchange={(e) => (answers[f.id] = e.currentTarget.checked)}
							aria-invalid={err ? true : undefined}
							aria-describedby={err ? errId : undefined}
							class="sr-only"
						/>
						{@render checkBox()}
						<span class="min-w-0 flex-1 text-[15px] font-medium text-(--fb-text)">
							{f.label}{@render required(f)}
						</span>
					</label>
				{:else}
					<label for={isGroup(f) ? undefined : inputId} id="{inputId}-rotulo" class={labelClass}>
						{f.label || 'Pergunta sem texto'}{@render required(f)}
					</label>
				{/if}
				{#if f.description}
					<p class="mt-1.5 text-sm leading-relaxed whitespace-pre-line text-(--fb-muted)">
						{f.description}
					</p>
				{/if}

				{#if f.type === 'short_text' || f.type === 'email'}
					{@const hints = inputHints(f)}
					<input
						id={inputId}
						type={f.type === 'email' ? 'email' : 'text'}
						inputmode={hints.inputmode}
						autocomplete={hints.autocomplete}
						autocapitalize={hints.autocapitalize}
						spellcheck={hints.spellcheck}
						{disabled}
						placeholder={f.placeholder}
						maxlength={f.max_length}
						value={(answers[f.id] as string) ?? ''}
						oninput={(e) => (answers[f.id] = e.currentTarget.value)}
						onblur={() => {
							if (f.type === 'email') emailTips[f.id] = true;
						}}
						aria-invalid={err ? true : undefined}
						aria-describedby={err ? errId : undefined}
						class={inputClass}
					/>
					{#if f.type === 'email' && emailTips[f.id]}
						{@const tip = suggestEmail((answers[f.id] as string) ?? '')}
						<p aria-live="polite" class="mt-2 text-sm text-(--fb-muted)">
							{#if tip}
								Você quis dizer
								<button
									type="button"
									{disabled}
									onclick={() => (answers[f.id] = tip)}
									class="font-semibold text-(--fb-text) underline decoration-(--fb-primary) underline-offset-2"
								>
									{tip}
								</button>?
							{/if}
						</p>
					{/if}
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
						aria-invalid={err ? true : undefined}
						aria-describedby={err ? errId : undefined}
						class="{inputClass} resize-y"></textarea>
				{:else if f.type === 'number' && f.display}
					<NumberScale
						field={f}
						value={answers[f.id] as number | undefined}
						{disabled}
						error={err}
						labelledby={`${inputId}-rotulo`}
						{errId}
						onchange={(v: number) => (answers[f.id] = v)}
					/>
				{:else if f.type === 'number'}
					<input
						id={inputId}
						type="number"
						inputmode="decimal"
						step="any"
						{disabled}
						min={f.min}
						max={f.max}
						placeholder={f.placeholder}
						value={answers[f.id] ?? ''}
						oninput={(e) =>
							(answers[f.id] =
								e.currentTarget.value === '' ? undefined : e.currentTarget.valueAsNumber)}
						aria-invalid={err ? true : undefined}
						aria-describedby={err ? errId : undefined}
						class={inputClass}
					/>
				{:else if f.type === 'date'}
					<input
						id={inputId}
						type="date"
						{disabled}
						value={(answers[f.id] as string) ?? ''}
						oninput={(e) => (answers[f.id] = e.currentTarget.value)}
						aria-invalid={err ? true : undefined}
						aria-describedby={err ? errId : undefined}
						class={inputClass}
					/>
				{:else if f.type === 'single_choice' || f.type === 'multiple_choice'}
					{@const multi = f.type === 'multiple_choice'}
					{@const pictures = f.options?.some((o) => o.image_url) ?? false}
					<div
						class="mt-3 {pictures ? 'grid grid-cols-2 gap-2.5' : 'flex flex-col gap-2.5'}"
						role={multi ? 'group' : 'radiogroup'}
						aria-labelledby="{inputId}-rotulo"
						aria-describedby={err ? errId : undefined}
					>
						{#each f.options ?? [] as o (o.value)}
							{@render choice(f, o, multi, pictures)}
						{/each}
					</div>
					{#if !multi}
						{@const reaction = f.options?.find((o) => o.value === answers[f.id])?.reaction}
						<div aria-live="polite">
							{#if reaction}
								{#key answers[f.id]}
									<p
										class="fb-reaction mt-3 inline-block rounded-full bg-(--fb-primary-soft) px-3.5 py-1.5 text-sm font-medium text-(--fb-text)"
									>
										{reaction}
									</p>
								{/key}
							{/if}
						</div>
					{/if}
				{/if}

				{#if err}
					<p id={errId} class="mt-2 text-sm text-(--fb-error)" role="alert">{err}</p>
				{/if}
			</div>
		{/if}
	{/each}
</div>

<style>
	.fb-reaction {
		animation: fb-reaction-pop 320ms cubic-bezier(0.3, 1.6, 0.5, 1) both;
	}
	@keyframes fb-reaction-pop {
		from {
			opacity: 0;
			transform: scale(0.8);
		}
		to {
			opacity: 1;
			transform: scale(1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fb-reaction {
			animation: none;
		}
	}
</style>
