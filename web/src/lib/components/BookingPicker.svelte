<script lang="ts">
	/* eslint-disable svelte/no-navigation-without-resolve -- the Meet link is an external https URL */
	import { tick, untrack } from 'svelte';
	import { ApiError, readResponse } from '#lib/api.ts';
	import {
		formatLongDay,
		formatSlotTime,
		groupSlots,
		sampleSlots,
		type BookingConfirmation,
		type BookingSlots
	} from '#lib/booking.ts';
	import { isHttpUrl } from '#lib/ending.ts';

	// Calendar of the ending screen. The server picks the attendant; the lead only
	// chooses a time. Times are always Brasília time. Without a token it is the builder
	// preview: sample times, nothing is sent.
	let {
		token,
		title,
		hasEmail = false
	}: {
		token?: string;
		title?: string;
		/** The form has an email answer, so the invite reaches the lead. */
		hasEmail?: boolean;
	} = $props();

	const preview = untrack(() => !token);
	let loading = $state(true);
	let minutes = $state(30);
	let slots = $state<string[]>([]);
	let dayKey = $state('');
	let chosen = $state('');
	let sending = $state(false);
	let error = $state('');
	let expired = $state(false);
	let failed = $state(false);
	let booked = $state<BookingConfirmation | null>(null);
	let cardEl: HTMLElement | undefined = $state();
	const name = `slot-${Math.random().toString(36).slice(2)}`;

	let days = $derived(groupSlots(slots));
	let times = $derived(days.find((d) => d.key === dayKey)?.times ?? []);
	let dayLabel = $derived(days.find((d) => d.key === dayKey)?.label ?? '');
	let meetUrl = $derived(isHttpUrl(booked?.meet_url) ? booked?.meet_url : undefined);

	const post = (path: string, body: object) =>
		fetch(`/api/public/bookings${path}`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(body)
		});

	// The meeting a 409 "already booked" carries, or null for any other conflict.
	async function existingMeeting(res: Response): Promise<BookingConfirmation | null> {
		const body = (await res.json().catch(() => ({}))) as {
			error?: string;
			booking?: BookingConfirmation;
		};
		return body.error === 'already booked' ? (body.booking ?? null) : null;
	}

	async function load() {
		loading = true;
		failed = false;
		try {
			if (preview) slots = sampleSlots();
			else {
				const res = await post('/slots', { token });
				if (res.status === 409) {
					booked = await existingMeeting(res);
					return;
				}
				const list = await readResponse<BookingSlots>(res);
				slots = list.slots ?? [];
				minutes = list.minutes || minutes;
			}
		} catch (err) {
			slots = [];
			if (err instanceof ApiError && err.status === 403) {
				expired = true;
				error = 'Seu link expirou. Recarregue a página e responda de novo.';
			} else if (!(err instanceof ApiError && err.status === 404)) failed = true;
		} finally {
			loading = false;
		}
		if (!days.some((d) => d.key === dayKey)) dayKey = days[0]?.key ?? '';
		if (!slots.includes(chosen)) chosen = '';
	}

	async function confirm() {
		if (!chosen || preview) return;
		sending = true;
		error = '';
		try {
			const res = await post('', { token, start: chosen });
			if (res.status === 409) {
				const existing = await existingMeeting(res);
				if (existing) {
					booked = existing;
					await showCard();
					return;
				}
				error = 'Esse horário acabou de ser ocupado. Escolha outro.';
				await load();
				return;
			}
			booked = await readResponse<BookingConfirmation>(res);
			await showCard();
		} catch (err) {
			error =
				err instanceof ApiError && err.status === 403
					? 'Seu link expirou. Recarregue a página e responda de novo.'
					: 'Não conseguimos confirmar agora. Tente de novo em instantes.';
		} finally {
			sending = false;
		}
	}

	async function showCard() {
		await tick();
		cardEl?.focus();
	}

	void load();

	const chip =
		'grid min-h-11 cursor-pointer place-items-center rounded-(--fb-radius) border border-(--fb-field-line) bg-(--fb-field) px-3 text-base text-(--fb-text) transition-colors hover:border-(--fb-field-hover) has-checked:border-(--fb-primary) has-checked:bg-(--fb-primary) has-checked:text-(--fb-on-primary) has-focus-visible:ring-2 has-focus-visible:ring-(--fb-primary-ring) motion-reduce:transition-none';
</script>

<section class="w-full text-left" aria-labelledby="{name}-title">
	{#if booked}
		<div
			bind:this={cardEl}
			tabindex="-1"
			role="status"
			class="rounded-(--fb-radius) border border-(--fb-primary) bg-(--fb-primary-soft) p-5 text-center outline-none"
		>
			<h2 id="{name}-title" class="text-lg font-bold text-(--fb-text)">Reunião marcada</h2>
			<p class="mt-2 text-(--fb-text)">
				<span class="block first-letter:uppercase">{formatLongDay(booked.start_at)}</span>
				<span class="block text-2xl font-extrabold tabular-nums">
					{formatSlotTime(booked.start_at)}
				</span>
				<span class="block text-sm text-(--fb-muted)">Horário de Brasília</span>
			</p>
			{#if booked.seller}
				<p class="mt-2 text-(--fb-text)">Com {booked.seller}</p>
			{/if}
			{#if meetUrl}
				<a
					href={meetUrl}
					target="_blank"
					rel="noopener noreferrer"
					class="mt-3 inline-flex min-h-11 items-center rounded-(--fb-radius) bg-(--fb-primary) px-5 font-semibold text-(--fb-on-primary) transition-colors hover:bg-(--fb-primary-hover) motion-reduce:transition-none"
				>
					Abrir o link da reunião
				</a>
			{/if}
			{#if hasEmail}
				<p class="mt-3 text-sm text-(--fb-muted)">
					O convite também chega no seu <span class="whitespace-nowrap">e-mail</span>.
				</p>
			{/if}
		</div>
	{:else}
		<h2 id="{name}-title" class="text-center text-lg font-bold text-(--fb-text)">
			{title || 'Escolha o melhor horário'}
		</h2>
		<p class="mt-1 text-center text-sm text-(--fb-muted)">
			Conversa de {minutes} minutos por vídeo. Horários de Brasília.
			{#if preview}<strong class="font-semibold">Horários de exemplo.</strong>{/if}
		</p>

		<div class="mt-4" aria-live="polite">
			{#if loading}
				<p class="text-center text-sm text-(--fb-muted)">Carregando horários…</p>
			{:else if failed}
				<p class="text-center text-(--fb-muted)">Não conseguimos carregar os horários.</p>
				<button
					type="button"
					onclick={load}
					class="mx-auto mt-2 flex min-h-11 items-center rounded-(--fb-radius) border border-(--fb-field-line) px-4 font-medium text-(--fb-text) hover:border-(--fb-field-hover)"
				>
					Tentar de novo
				</button>
			{:else if !days.length && !expired}
				<p class="text-center text-(--fb-muted)">
					Nossa agenda dos próximos dias está cheia. Seus dados já chegaram e entraremos em contato.
				</p>
			{/if}
		</div>

		{#if error}
			<p
				role="alert"
				class="mt-3 rounded-(--fb-radius) border border-(--fb-error-line) bg-(--fb-error-soft) px-4 py-3 text-sm text-(--fb-error)"
			>
				{error}
			</p>
		{/if}

		{#if !loading && days.length}
			<fieldset class="mt-2 min-w-0">
				<legend class="sr-only">Dia</legend>
				<div class="flex gap-2 overflow-x-auto pb-1">
					{#each days as d (d.key)}
						<label class="{chip} shrink-0 whitespace-nowrap">
							<input
								type="radio"
								name="{name}-day"
								value={d.key}
								checked={d.key === dayKey}
								onchange={() => {
									dayKey = d.key;
									chosen = '';
								}}
								class="sr-only"
							/>
							{d.label}
						</label>
					{/each}
				</div>
			</fieldset>

			<fieldset class="mt-3 min-w-0">
				<legend class="sr-only">Horários de {dayLabel}</legend>
				<div
					class="grid max-h-64 grid-cols-[repeat(auto-fill,minmax(5rem,1fr))] gap-2 overflow-y-auto"
				>
					{#each times as iso (iso)}
						<label class={chip}>
							<input
								type="radio"
								name="{name}-time"
								value={iso}
								checked={iso === chosen}
								onchange={() => (chosen = iso)}
								class="sr-only"
							/>
							<span class="tabular-nums">{formatSlotTime(iso)}</span>
						</label>
					{/each}
				</div>
			</fieldset>

			<button
				type="button"
				onclick={confirm}
				disabled={!chosen || sending || preview}
				class="fb-cta mt-4 flex min-h-13 w-full items-center justify-center gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) transition-colors hover:bg-(--fb-primary-hover) disabled:cursor-not-allowed disabled:opacity-60 motion-reduce:transition-none"
			>
				{sending
					? 'Confirmando…'
					: chosen
						? `Confirmar ${formatSlotTime(chosen)}`
						: 'Escolha um horário'}
			</button>
		{/if}
	{/if}
</section>
