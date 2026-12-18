<script lang="ts">
	import { currentUser } from '#lib/team.ts';
	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');

	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import { api } from '#lib/api.ts';
	import type { Experiments } from '#lib/experiment.ts';
	import { formatMeeting } from '#lib/booking.ts';
	import { isQuestion, type Form, type FormVersion } from '#lib/forms.ts';
	import {
		formatAnswer,
		INTEGRATION_LABELS,
		metaColumns,
		metaEntries,
		META_LABELS,
		type FormResponse,
		type ResponseDelivery
	} from '#lib/responses.ts';
	import type { ResponseBooking } from '#lib/booking.ts';
	import { csvFileName, deliveryText, responsesCsv } from '#lib/csv.ts';
	import { levelInfo, type ScoreLevel } from '#lib/score.ts';
	import { attemptsLabel, deliveryStatusLabel, friendlyError } from '#lib/integrations.ts';

	let { form }: { form: Form } = $props();

	const PAGE = 50;

	let versions = $state<FormVersion[] | null>(null);
	let selected = $state<number | null>(null);
	let responses = $state<FormResponse[]>([]);
	let loading = $state(false);
	let hasMore = $state(false);
	let error = $state('');
	let detail = $state<FormResponse | null>(null);
	// Only keys captured in at least one loaded response get a column.
	let metaCols = $derived(metaColumns(responses));
	// The integrations column shows only when some response went to an integration.
	let showDeliveries = $derived(responses.some((r) => r.deliveries?.length));
	let showBooking = $derived(responses.some((r) => r.booking));
	// The score column and filter show only when some response has a score.
	let showScore = $derived(responses.some((r) => r.score));
	let levelFilter = $state<'all' | ScoreLevel>('all');
	let shown = $derived(
		levelFilter === 'all' ? responses : responses.filter((r) => r.score?.level === levelFilter)
	);
	const FILTERS: { value: 'all' | ScoreLevel; label: string }[] = [
		{ value: 'all', label: 'Todos' },
		{ value: 'hot', label: 'Quentes' },
		{ value: 'warm', label: 'Mornos' },
		{ value: 'cold', label: 'Frios' }
	];
	const levelBadge: Record<ScoreLevel, string> = {
		hot: 'bg-red-100 text-red-800',
		warm: 'bg-amber-100 text-amber-800',
		cold: 'bg-sky-100 text-sky-800'
	};
	let exporting = $state(false);
	let retrying = $state<Record<string, boolean>>({});

	// Columns come from the selected version, so answers always match the questions asked.
	let version = $derived(versions?.find((v) => v.version === selected) ?? null);
	let questions = $derived((version?.fields ?? []).filter(isQuestion));

	// A/B test running: answers of version B sit under their own version in the selector.
	let testRunning = $state(false);
	$effect(() => {
		let stale = false;
		api<Experiments>(`/forms/${form.id}/experiment`)
			.then((e) => {
				if (!stale) testRunning = e.current?.status === 'running';
			})
			.catch(() => {});
		return () => (stale = true);
	});

	async function loadVersions() {
		try {
			const res = await api<{ data: FormVersion[] }>(`/forms/${form.id}/versions`);
			versions = res.data;
			// Default: newest version that has responses, else the newest one.
			// The version on air first: the newest one may be version B of an A/B test.
			const answered = res.data.filter((v) => v.response_count > 0);
			selected =
				(answered.find((v) => v.version === form.published_version) ?? answered[0] ?? res.data[0])
					?.version ?? null;
			if (selected !== null) await loadMore();
		} catch {
			error = 'Não foi possível carregar as versões.';
		}
	}

	async function loadMore() {
		if (selected === null) return;
		loading = true;
		error = '';
		try {
			const res = await api<{ data: FormResponse[] }>(
				`/forms/${form.id}/responses?version=${selected}&limit=${PAGE}&offset=${responses.length}`
			);
			responses.push(...res.data);
			hasMore = res.data.length === PAGE;
		} catch {
			error = 'Não foi possível carregar as respostas.';
		} finally {
			loading = false;
		}
	}

	function selectVersion(v: number) {
		selected = v;
		levelFilter = 'all';
		responses = [];
		hasMore = false;
		void loadMore();
	}

	async function remove(r: FormResponse) {
		const ok = await confirmDialog({
			title: 'Excluir esta resposta?',
			message: 'Essa ação não pode ser desfeita.',
			confirmLabel: 'Excluir',
			danger: true
		});
		if (!ok) return;
		try {
			await api(`/forms/${form.id}/responses/${r.id}`, { method: 'DELETE' });
			responses = responses.filter((x) => x.id !== r.id);
			const v = versions?.find((x) => x.version === r.version);
			if (v) v.response_count--;
			toast.success('Resposta excluída.');
		} catch {
			toast.error('Não foi possível excluir a resposta.');
		}
	}

	// Every response of the selected version, same columns as the table.
	async function exportCsv() {
		if (selected === null || !version) return;
		exporting = true;
		try {
			const all: FormResponse[] = [];
			for (;;) {
				const res = await api<{ data: FormResponse[] }>(
					`/forms/${form.id}/responses?version=${selected}&limit=100&offset=${all.length}`
				);
				all.push(...res.data);
				if (res.data.length < 100) break;
			}
			const csv = responsesCsv(questions, all, metaColumns(all));
			const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
			const a = document.createElement('a');
			a.href = url;
			a.download = csvFileName(form.title, selected);
			a.click();
			URL.revokeObjectURL(url);
			toast.success(
				`${all.length} ${all.length === 1 ? 'resposta exportada' : 'respostas exportadas'}.`
			);
		} catch {
			toast.error('Não foi possível exportar as respostas.');
		} finally {
			exporting = false;
		}
	}

	// Schedules the failed delivery again, then shows the fresh status.
	async function retry(r: FormResponse, d: ResponseDelivery) {
		retrying[d.id] = true;
		try {
			await api(`/forms/${form.id}/integrations/${d.integration_id}/deliveries/${d.id}/retry`, {
				method: 'POST'
			});
			toast.success('Envio agendado novamente. O status atualiza em instantes.');
			// The worker picks it up within a second or two.
			await new Promise((ok) => setTimeout(ok, 2500));
			const fresh = await api<FormResponse>(`/forms/${form.id}/responses/${r.id}`);
			const i = responses.findIndex((x) => x.id === r.id);
			if (i >= 0) responses[i] = fresh;
			if (detail?.id === r.id) detail = fresh;
		} catch {
			toast.error('Não foi possível tentar de novo.');
		} finally {
			retrying[d.id] = false;
		}
	}

	const badge: Record<ResponseDelivery['status'], string> = {
		success: 'bg-green-100 text-green-800',
		pending: 'bg-amber-100 text-amber-800',
		failed: 'bg-red-100 text-red-800'
	};
	const mark: Record<ResponseDelivery['status'], string> = {
		success: '✓',
		pending: '…',
		failed: '✕'
	};

	const dateTime = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

	void loadVersions();
</script>

{#snippet meeting(b: ResponseBooking)}
	<span class="text-gray-800">
		{formatMeeting(b.start_at)} · {b.seller}
	</span>
	{#if b.status === 'failed'}
		<span class="block text-xs font-medium text-red-700" title={friendlyError(b.last_error)}>
			Falhou no Pipedrive
		</span>
	{:else if b.status === 'pending'}
		<span class="block text-xs text-gray-500">Enviando…</span>
	{/if}
{/snippet}

{#if error}
	<p role="alert" class="mb-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
{/if}

{#if versions === null}
	<p class="text-gray-500">Carregando…</p>
{:else if versions.length === 0}
	<div
		class="rounded-xl border border-dashed border-gray-300 bg-white p-10 text-center text-gray-600"
	>
		Publique o formulário para começar a receber respostas.
	</div>
{:else}
	{#if testRunning}
		<p class="mb-3 rounded-lg bg-gray-50 px-3 py-2 text-sm text-gray-700">
			Há um teste A/B rodando. As respostas da versão B ficam na versão marcada “(versão B do
			teste)”, na lista abaixo.
		</p>
	{/if}
	<div class="mb-3 flex flex-wrap items-center gap-3 text-sm">
		<label class="flex items-center gap-2 text-gray-700">
			Versão
			<select
				value={selected}
				onchange={(e) => selectVersion(Number(e.currentTarget.value))}
				class="rounded-lg border-gray-300 py-1.5 text-sm focus:border-brand-500 focus:ring-brand-500"
			>
				{#each versions as v (v.version)}
					<option value={v.version}>
						v{v.version}{v.version === form.published_version
							? ' (atual)'
							: v.variant_b
								? ' (versão B do teste)'
								: ''} · publicada em
						{dateTime.format(new Date(v.published_at))} · {v.response_count}
						{v.response_count === 1 ? 'resposta' : 'respostas'}
					</option>
				{/each}
			</select>
		</label>
		{#if version && responses.length}
			<span class="text-gray-500">mais recentes primeiro</span>
			<button
				type="button"
				onclick={exportCsv}
				disabled={exporting}
				class="ml-auto rounded-lg border border-gray-300 bg-white px-3 py-1.5 font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
			>
				{exporting ? 'Exportando…' : 'Exportar CSV'}
			</button>
		{/if}
		{#if showScore}
			<div class="flex flex-wrap gap-1" role="group" aria-label="Filtrar por temperatura">
				{#each FILTERS as f (f.value)}
					<button
						type="button"
						aria-pressed={levelFilter === f.value}
						onclick={() => (levelFilter = f.value)}
						class="rounded-full border px-3 py-1 {levelFilter === f.value
							? 'border-brand-600 bg-brand-50 font-medium text-brand-800'
							: 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50'}"
					>
						{f.label}
					</button>
				{/each}
			</div>
		{/if}
	</div>

	{#if responses.length === 0 && loading}
		<p class="text-gray-500">Carregando…</p>
	{:else if responses.length === 0}
		<div
			class="rounded-xl border border-dashed border-gray-300 bg-white p-10 text-center text-gray-600"
		>
			Nenhuma resposta nesta versão.
		</div>
	{:else if version}
		<div class="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
			<table class="min-w-full divide-y divide-gray-200 text-sm">
				<thead class="bg-gray-50 text-left text-gray-600">
					<tr>
						<th class="px-3 py-2 font-medium whitespace-nowrap">Enviada em</th>
						{#if showScore}<th class="px-3 py-2 font-medium whitespace-nowrap">Nota</th>{/if}
						{#each questions as f (f.id)}
							<th class="max-w-60 px-3 py-2 font-medium">{f.label}</th>
						{/each}
						{#each metaCols as k (k)}
							<th class="px-3 py-2 font-medium whitespace-nowrap">{META_LABELS[k]}</th>
						{/each}
						{#if showDeliveries}
							<th class="px-3 py-2 font-medium whitespace-nowrap">Integrações</th>
						{/if}
						{#if showBooking}
							<th class="px-3 py-2 font-medium whitespace-nowrap">Reunião</th>
						{/if}
						<th class="px-3 py-2"><span class="sr-only">Ações</span></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-gray-100">
					{#each shown as r (r.id)}
						<tr class="align-top hover:bg-gray-50">
							<td class="px-3 py-2 whitespace-nowrap text-gray-500">
								{dateTime.format(new Date(r.submitted_at))}
							</td>
							{#if showScore}
								<td class="px-3 py-2 whitespace-nowrap">
									{#if r.score}
										{@const info = levelInfo(r.score.level)}
										<span
											class="rounded-full px-2 py-0.5 text-xs font-medium {levelBadge[
												r.score.level
											]}"
										>
											{info.icon}
											{info.label} · {r.score.points}
										</span>
									{:else}<span class="text-gray-300">—</span>{/if}
								</td>
							{/if}
							{#each questions as f (f.id)}
								{@const text = formatAnswer(f, r.answers[f.id])}
								<td class="max-w-60 px-3 py-2 break-words whitespace-pre-line text-gray-800">
									{#if text}{text}{:else}<span class="text-gray-300">—</span>{/if}
								</td>
							{/each}
							{#each metaCols as k (k)}
								<td class="max-w-48 px-3 py-2 break-words text-gray-800">
									{#if r.meta?.[k]}{r.meta[k]}{:else}<span class="text-gray-300">—</span>{/if}
								</td>
							{/each}
							{#if showDeliveries}
								<td class="px-3 py-2">
									<div class="flex flex-wrap gap-1">
										{#each r.deliveries ?? [] as d (d.id)}
											<button
												type="button"
												onclick={() => (detail = r)}
												title={`${INTEGRATION_LABELS[d.kind]}: ${deliveryText(d)}`}
												class="rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap {badge[
													d.status
												]}"
											>
												{mark[d.status]}
												{INTEGRATION_LABELS[d.kind]}
											</button>
										{:else}
											<span class="text-gray-300">—</span>
										{/each}
									</div>
								</td>
							{/if}
							{#if showBooking}
								<td class="px-3 py-2 whitespace-nowrap">
									{#if r.booking}
										{@render meeting(r.booking)}
									{:else}<span class="text-gray-300">—</span>{/if}
								</td>
							{/if}
							<td class="px-3 py-2 text-right whitespace-nowrap">
								<button
									onclick={() => (detail = r)}
									class="rounded px-2 py-1 text-brand-700 hover:bg-brand-50"
								>
									Detalhes
								</button>
								{#if admin}<button
										onclick={() => remove(r)}
										class="rounded px-2 py-1 text-red-600 hover:bg-red-50"
										aria-label="Excluir resposta"
									>
										Excluir
									</button>{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		{#if shown.length === 0}
			<p class="mt-3 text-sm text-gray-500">
				Nenhuma resposta desta temperatura entre as carregadas.{hasMore
					? ' Carregue mais para procurar.'
					: ''}
			</p>
		{/if}

		{#if hasMore}
			<button
				onclick={loadMore}
				disabled={loading}
				class="mt-4 rounded-lg border border-gray-300 px-4 py-2 text-sm hover:bg-gray-50 disabled:opacity-50"
			>
				{loading ? 'Carregando…' : 'Carregar mais'}
			</button>
		{/if}
	{/if}
{/if}

{#if detail && version}
	{@const entries = metaEntries(detail)}
	<div
		class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
		role="presentation"
		onclick={(e) => e.target === e.currentTarget && (detail = null)}
		onkeydown={(e) => e.key === 'Escape' && (detail = null)}
	>
		<div
			role="dialog"
			aria-modal="true"
			aria-label="Detalhes da resposta"
			tabindex="-1"
			class="max-h-full w-full max-w-lg overflow-y-auto rounded-xl bg-white p-5 shadow-xl"
		>
			<div class="mb-3 flex items-start justify-between gap-3">
				<div>
					<h2 class="font-semibold text-gray-900">Resposta</h2>
					<p class="text-sm text-gray-500">{dateTime.format(new Date(detail.submitted_at))}</p>
				</div>
				<button
					onclick={() => (detail = null)}
					class="rounded px-2 py-1 text-gray-500 hover:bg-gray-100"
					aria-label="Fechar"
				>
					✕
				</button>
			</div>
			{#if detail.score}
				{@const info = levelInfo(detail.score.level)}
				<p class="mb-3 text-sm text-gray-700">
					Nota do lead:
					<span
						class="rounded-full px-2 py-0.5 text-xs font-medium {levelBadge[detail.score.level]}"
					>
						{info.icon}
						{info.label} · {detail.score.points}
					</span>
				</p>
			{/if}
			<dl class="space-y-3 text-sm">
				{#each questions as f (f.id)}
					{@const text = formatAnswer(f, detail.answers[f.id])}
					<div>
						<dt class="text-gray-500">{f.label}</dt>
						<dd class="break-words whitespace-pre-line text-gray-900">
							{#if text}{text}{:else}<span class="text-gray-300">—</span>{/if}
						</dd>
					</div>
				{/each}
			</dl>
			{#if detail.booking}
				<h3 class="mt-5 mb-2 border-t border-gray-200 pt-4 text-sm font-semibold text-gray-900">
					Reunião
				</h3>
				<div class="text-sm">{@render meeting(detail.booking)}</div>
				{#if detail.booking.last_error}
					<p
						class="mt-1 text-sm {detail.booking.status === 'failed'
							? 'text-red-700'
							: 'text-gray-500'}"
					>
						{friendlyError(detail.booking.last_error)}
					</p>
				{/if}
				{#if detail.booking.meet_url}
					<p class="mt-1 text-sm break-all text-gray-500">{detail.booking.meet_url}</p>
				{/if}
			{/if}
			{#if detail.deliveries?.length}
				{@const current = detail}
				<h3 class="mt-5 mb-2 border-t border-gray-200 pt-4 text-sm font-semibold text-gray-900">
					Integrações
				</h3>
				<ul class="space-y-2 text-sm">
					{#each current.deliveries ?? [] as d (d.id)}
						<li class="flex flex-wrap items-center gap-x-2 gap-y-1">
							<span class="font-medium text-gray-900">{INTEGRATION_LABELS[d.kind]}</span>
							<span class="rounded-full px-2 py-0.5 text-xs font-medium {badge[d.status]}">
								{deliveryStatusLabel(d.status)}
							</span>
							<span class="text-gray-500">{attemptsLabel(d.attempts)}</span>
							{#if admin && d.status === 'failed'}
								<button
									type="button"
									disabled={retrying[d.id]}
									onclick={() => retry(current, d)}
									class="ml-auto rounded-md border border-gray-300 px-2 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
								>
									{retrying[d.id] ? 'Tentando…' : 'Tentar novamente'}
								</button>
							{/if}
							{#if d.last_error}
								<!-- Failed: why. Pending: why it is being retried. Sent: a warning (e.g. note not created). -->
								<p class="w-full {d.status === 'failed' ? 'text-red-700' : 'text-gray-500'}">
									{friendlyError(d.last_error)}
								</p>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
			{#if entries.length}
				<h3 class="mt-5 mb-2 border-t border-gray-200 pt-4 text-sm font-semibold text-gray-900">
					Origem do lead
				</h3>
				<dl class="space-y-3 text-sm">
					{#each entries as e (e.key)}
						<div>
							<dt class="text-gray-500">{e.label}</dt>
							<dd class="break-all text-gray-900">{e.value}</dd>
						</div>
					{/each}
				</dl>
			{/if}
		</div>
	</div>
{/if}
