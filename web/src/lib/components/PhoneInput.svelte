<script lang="ts">
	import { untrack } from 'svelte';
	import {
		COUNTRIES,
		DEFAULT_COUNTRY,
		countryByIso,
		flag,
		formatNational,
		maxNationalDigits,
		parseE164,
		toE164
	} from '#lib/phone.ts';

	let {
		id,
		value,
		disabled = false,
		placeholder,
		defaultCountry,
		inputClass,
		onchange
	}: {
		id: string;
		/** E.164 answer ("+5511999998888"), or empty. */
		value: string | undefined;
		disabled?: boolean;
		placeholder?: string;
		/** ISO code preselected when the value is empty (field.default_country). */
		defaultCountry?: string;
		inputClass: string;
		onchange: (value: string) => void;
	} = $props();

	// Local state: the country stays selected even while the number is empty.
	// Only the initial value is read: the parent remounts this input to reset it.
	const initial = untrack(() => parseE164(value ?? '', defaultCountry));
	let iso = $state(initial.country.iso);
	let national = $state(initial.national);

	let country = $derived(countryByIso(iso));

	// Follow a new default (e.g. edited in the builder) while nothing was typed yet.
	$effect(() => {
		const next = countryByIso(defaultCountry ?? DEFAULT_COUNTRY).iso;
		if (untrack(() => national === '')) iso = next;
	});

	function setNational(raw: string) {
		national = raw.replace(/\D/g, '').slice(0, maxNationalDigits(country));
		onchange(toE164(country, national));
	}

	function setCountry(next: string) {
		iso = next;
		setNational(national);
	}

	// The caller's top margin goes on the row, so the DDI box and the input line up.
	const topMargin = $derived(inputClass.match(/(?:^|\s)(mt-\S+)/)?.[1] ?? '');
	const fieldClass = $derived(inputClass.replace(/(?:^|\s)mt-\S+/, ' ').trim());
</script>

<div class="flex gap-2 {topMargin}">
	<!-- Native select for accessibility and mobile pickers; the closed state shows only flag + code. -->
	<div
		class="relative flex shrink-0 items-center gap-1 rounded-(--fb-radius) border border-(--fb-field-line) bg-(--fb-field) px-3 text-sm text-(--fb-text) {disabled
			? 'opacity-60'
			: 'focus-within:border-(--fb-primary) focus-within:ring-2 focus-within:ring-(--fb-primary-ring)'}"
	>
		<span aria-hidden="true" class="text-lg leading-none">{flag(country.iso)}</span>
		<span aria-hidden="true" class="font-medium">+{country.dial}</span>
		<span aria-hidden="true" class="text-xs text-(--fb-subtle)">▾</span>
		<select
			value={iso}
			{disabled}
			onchange={(e) => setCountry(e.currentTarget.value)}
			aria-label="País do telefone"
			class="absolute inset-0 cursor-pointer opacity-0"
		>
			{#each COUNTRIES as c (c.iso)}
				<option value={c.iso}>{flag(c.iso)} {c.name} (+{c.dial})</option>
			{/each}
		</select>
	</div>
	<input
		{id}
		type="tel"
		inputmode="numeric"
		autocomplete="tel-national"
		{disabled}
		placeholder={placeholder || (country.iso === 'BR' ? '(11) 99999-8888' : 'Número')}
		value={formatNational(country, national)}
		oninput={(e) => {
			const el = e.currentTarget;
			// Keep the caret after the same number of digits once the mask is re-applied.
			const digitsBefore = el.value
				.slice(0, el.selectionStart ?? el.value.length)
				.replace(/\D/g, '').length;
			setNational(el.value);
			el.value = formatNational(country, national);
			let pos = 0;
			for (let seen = 0; pos < el.value.length && seen < digitsBefore; pos++)
				if (/\d/.test(el.value[pos])) seen++;
			el.setSelectionRange(pos, pos);
		}}
		class="min-w-0 flex-1 {fieldClass}"
	/>
</div>
