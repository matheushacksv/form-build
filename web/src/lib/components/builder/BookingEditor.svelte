<script lang="ts">
	import { resolve } from '$app/paths';
	import { api, ApiError } from '#lib/api.ts';
	import {
		BOOKING_MINUTES,
		BOOKING_PROBLEMS,
		bookingDetails,
		defaultBookingConfig,
		type BookingConfig,
		type BookingProblem,
		type BookingSeller
	} from '#lib/booking.ts';
	import { toast } from '#lib/feedback.svelte.ts';
	import type { Field } from '#lib/forms.ts';
	import { currentUser } from '#lib/team.ts';
	import VariablesHint from './VariablesHint.svelte';

	// Rules shared by every ending screen of the form. Not part of the form draft:
	// it has its own endpoint and its own Save button.
	let { formId, fields }: { formId: string; fields: Field[] } = $props();

	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');

	type Pipeline = { id: number; name: string; stages?: { id: number; name: string }[] };

	let loading = $state(true);
	let loadError = $state('');
	let config = $state<BookingConfig>(defaultBookingConfig([]));
	let problems = $state<BookingProblem[]>([]);
	let sellers = $state<BookingSeller[]>([]);
	let pipelines = $state<Pipeline[]>([]);
	let pipelineId = $state('');
	let labels = $state<{ id: number; name: string }[]>([]);
	let saving = $state(false);
	let errors = $state<string[]>([]);

	const stages = $derived(pipelines.find((p) => String(p.id) === pipelineId)?.stages ?? []);
	const activeSellers = $derived(sellers.filter((s) => s.active));
	const inputClass =
		'mt-1 w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';

	async function load() {
		loading = true;
		loadError = '';
		try {
			const [res, sl] = await Promise.all([
				api<{ config: BookingConfig | null; problems?: BookingProblem[] }>(
					`/forms/${formId}/booking`
				),
				api<{ sellers: BookingSeller[] }>('/booking/sellers')
			]);
			sellers = sl.sellers ?? [];
			config = res.config
				? { ...res.config, seller_ids: res.config.seller_ids ?? [] }
				: defaultBookingConfig(fields);
			problems = res.problems ?? [];
			// Without Pipedrive the stages cannot be listed; the rest still works.
			api<{ data: Pipeline[] }>(`/forms/${formId}/integrations/pipedrive/pipelines`, {
				method: 'POST'
			})
				.then((p) => {
					pipelines = p.data ?? [];
					pipelineId = String(
						pipelines.find((x) => x.stages?.some((s) => s.id === config.stage_id))?.id ?? ''
					);
				})
				.catch(() => {});
			api<{ data: { id: number; name: string }[] }>('/booking/deal-labels')
				.then((l) => (labels = l.data ?? []))
				.catch(() => {});
		} catch {
			loadError = 'Não foi possível carregar a agenda. Tente de novo.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		saving = true;
		errors = [];
		try {
			const body: BookingConfig = { ...config, subject: config.subject.trim() };
			if (!body.stage_id) delete body.stage_id;
			const res = await api<{ config: BookingConfig | null; problems?: BookingProblem[] }>(
				`/forms/${formId}/booking`,
				{ method: 'PUT', body: JSON.stringify(body) }
			);
			if (res.config) config = { ...res.config, seller_ids: res.config.seller_ids ?? [] };
			problems = res.problems ?? [];
			toast.success('Regras da agenda salvas.');
		} catch (err) {
			errors =
				err instanceof ApiError && err.details.length
					? bookingDetails(err.details)
					: ['Não foi possível salvar. Tente de novo.'];
		} finally {
			saving = false;
		}
	}

	function toggleSeller(id: string, on: boolean) {
		config.seller_ids = on
			? [...config.seller_ids.filter((x) => x !== id), id]
			: config.seller_ids.filter((x) => x !== id);
	}

	function toggleLabel(id: number, on: boolean) {
		const others = (config.label_ids ?? []).filter((x) => x !== id);
		config.label_ids = on ? [...others, id] : others;
	}

	$effect(() => {
		if (admin) void load();
	});
</script>

<fieldset class="space-y-3 rounded-lg border border-gray-200 p-3">
	<legend class="px-1 text-sm font-medium text-gray-700">Regras da agenda</legend>
	<p class="text-xs text-gray-500">Estas regras valem para todas as telas deste formulário.</p>

	{#if !admin}
		<p class="text-sm text-gray-600">Peça a um administrador para configurar a agenda.</p>
	{:else if loading}
		<p class="text-sm text-gray-500">Carregando…</p>
	{:else if loadError}
		<p role="alert" class="text-sm text-red-700">{loadError}</p>
		<button
			type="button"
			onclick={load}
			class="rounded-lg border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
		>
			Tentar de novo
		</button>
	{:else}
		{#if problems.length}
			<ul class="space-y-1 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900">
				{#each problems as p (p)}
					<li>
						{BOOKING_PROBLEMS[p]?.text ?? p}
						{#if BOOKING_PROBLEMS[p]?.link === 'settings'}
							<a href={resolve('/(app)/settings')} class="font-medium underline">
								Abrir Configurações
							</a>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}

		<fieldset class="space-y-1">
			<legend class="text-sm text-gray-700">Quem atende</legend>
			{#each activeSellers as s (s.id)}
				<label class="flex min-h-9 items-center gap-2 text-sm text-gray-700">
					<input
						type="checkbox"
						checked={config.seller_ids.includes(s.id)}
						onchange={(e) => toggleSeller(s.id, e.currentTarget.checked)}
						class="rounded border-gray-300 text-brand-800"
					/>
					{s.name}
				</label>
			{:else}
				<p class="text-sm text-gray-500">
					Nenhum atendente ativo.
					<a href={resolve('/(app)/settings')} class="underline">Cadastre em Configurações</a>.
				</p>
			{/each}
		</fieldset>

		<div class="grid gap-3 sm:grid-cols-3">
			<label class="block text-sm text-gray-700">
				Duração
				<select bind:value={config.minutes} class={inputClass}>
					{#each BOOKING_MINUTES as m (m)}<option value={m}>{m} minutos</option>{/each}
				</select>
			</label>
			<label class="block text-sm text-gray-700">
				Dias úteis à frente
				<input type="number" min="1" max="30" bind:value={config.days} class={inputClass} />
			</label>
			<label class="block text-sm text-gray-700">
				Aviso mínimo (horas)
				<input
					type="number"
					min="0"
					max="168"
					bind:value={config.notice_hours}
					class={inputClass}
				/>
			</label>
		</div>

		<label class="block text-sm text-gray-700">
			Título da reunião
			<input type="text" bind:value={config.subject} maxlength="200" class={inputClass} />
		</label>
		<VariablesHint {fields} oninsert={(v: string) => (config.subject = `${config.subject}${v}`)} />

		{#if pipelines.length}
			<div class="grid gap-3 sm:grid-cols-2">
				<label class="block text-sm text-gray-700">
					Funil (opcional)
					<select
						bind:value={pipelineId}
						onchange={() => (config.stage_id = undefined)}
						class={inputClass}
					>
						<option value="">Nenhum</option>
						{#each pipelines as p (p.id)}<option value={String(p.id)}>{p.name}</option>{/each}
					</select>
				</label>
				<label class="block text-sm text-gray-700">
					Etapa em que o negócio fica
					<select
						value={config.stage_id ? String(config.stage_id) : ''}
						onchange={(e) => (config.stage_id = Number(e.currentTarget.value) || undefined)}
						disabled={!pipelineId}
						class={inputClass}
					>
						<option value="">Não mudar de etapa</option>
						{#each stages as s (s.id)}<option value={String(s.id)}>{s.name}</option>{/each}
					</select>
				</label>
			</div>
		{/if}

		{#if labels.length}
			<fieldset>
				<legend class="text-sm text-gray-700">Etiquetas para pôr no negócio (opcional)</legend>
				<div class="mt-1 flex flex-wrap gap-x-4">
					{#each labels as l (l.id)}
						<label class="flex min-h-9 items-center gap-2 text-sm text-gray-700">
							<input
								type="checkbox"
								checked={config.label_ids?.includes(l.id) ?? false}
								onchange={(e) => toggleLabel(l.id, e.currentTarget.checked)}
								class="rounded border-gray-300 text-brand-800"
							/>
							{l.name}
						</label>
					{/each}
				</div>
			</fieldset>
		{/if}

		{#if errors.length}
			<ul role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
				{#each errors as e, i (i)}<li>{e}</li>{/each}
			</ul>
		{/if}
		<button
			type="button"
			onclick={save}
			disabled={saving}
			class="rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50"
		>
			{saving ? 'Salvando…' : 'Salvar regras da agenda'}
		</button>
	{/if}
</fieldset>
