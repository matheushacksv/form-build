<script lang="ts">
	import { api } from '#lib/api.ts';
	import {
		biggestLossSentence,
		buildFunnel,
		conversionRates,
		funnelSummary,
		hasData,
		lossText,
		segmentWidths,
		type Analytics,
		type FunnelStage
	} from '#lib/analytics.ts';
	import type { Form } from '#lib/forms.ts';
	import { funnelSteps } from '#lib/funnel.ts';

	let { form }: { form: Form } = $props();

	const PERIODS = [7, 30, 90] as const;
	const nf = new Intl.NumberFormat('pt-BR');
	const pf = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 });

	let days = $state<(typeof PERIODS)[number]>(30);
	let data = $state<Analytics | null>(null);
	let loading = $state(true);
	let error = $state('');

	$effect(() => {
		const id = form.id;
		const period = days;
		let stale = false;
		loading = true;
		error = '';
		api<Analytics>(`/forms/${id}/analytics?days=${period}`)
			.then((res) => {
				if (!stale) data = res;
			})
			.catch(() => {
				if (!stale) error = 'Não foi possível carregar o funil.';
			})
			.finally(() => {
				if (!stale) loading = false;
			});
		return () => (stale = true);
	});

	let steps = $derived(
		funnelSteps(
			form.fields,
			form.settings?.layout === 'one_per_screen',
			form.ending ?? {},
			form.endings ?? []
		)
	);
	let stages = $derived(data ? buildFunnel(data, steps) : []);
	let rates = $derived(data ? conversionRates(data) : null);
	let widths = $derived(segmentWidths(stages));
	let callout = $derived(biggestLossSentence(stages));
	let summary = $derived(funnelSummary(stages));

	/** Trapezoid whose top is this segment's width and whose bottom is the next one's. */
	function shape(i: number): string {
		const top = widths[i];
		const bottom = widths[i + 1] ?? top;
		const tl = (100 - top) / 2;
		const bl = (100 - bottom) / 2;
		return `polygon(${tl}% 0, ${100 - tl}% 0, ${100 - bl}% 100%, ${bl}% 100%)`;
	}

	/** Brand green, darker toward the bottom of the funnel. */
	function tone(i: number): string {
		const t = stages.length > 1 ? Math.round((i / (stages.length - 1)) * 100) : 0;
		return `color-mix(in oklab, var(--color-brand-600, #17b867) ${100 - t}%, var(--color-brand-800, #286136) ${t}%)`;
	}

	// Both columns use these heights, so each segment lines up with its text.
	const LINE = 24;
	function height(s: FunnelStage): number {
		if (!s.paths) return 80;
		const lines = s.paths.reduce((n, p) => n + 1 + (p.steps.length > 1 ? p.steps.length : 0), 0);
		return 80 + lines * LINE + 8;
	}

	const PATH_COLORS = [
		'var(--color-brand-600)',
		'var(--color-brand-800)',
		'var(--color-brand-400)',
		'var(--color-brand-900)',
		'var(--color-brand-300)'
	];
	const pathColor = (p: { others?: boolean; count: number }, i: number) =>
		p.others || p.count === 0 ? '#d1d5db' : PATH_COLORS[i % PATH_COLORS.length];
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-lg font-semibold text-gray-900">Funil de conversão</h2>
		<div class="flex rounded-lg bg-gray-100 p-0.5 text-sm" role="group" aria-label="Período">
			{#each PERIODS as p (p)}
				<button
					type="button"
					aria-pressed={days === p}
					onclick={() => (days = p)}
					class="rounded-md px-3 py-1 {days === p ? 'bg-white shadow-sm' : 'text-gray-600'}"
				>
					{p} dias
				</button>
			{/each}
		</div>
	</div>

	{#if error}
		<p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
	{:else if !data && loading}
		<p class="text-sm text-gray-500">Carregando…</p>
	{:else if data && !hasData(data)}
		<div class="rounded-xl border border-dashed border-gray-300 px-6 py-12 text-center">
			<p class="font-medium text-gray-800">Ainda não há dados neste período</p>
			<p class="mx-auto mt-1 max-w-md text-sm text-gray-600">
				Aqui você vai ver um funil: quantas pessoas abriram o formulário, quantas começaram a
				responder, onde desistiram e quantas enviaram. Os números aparecem assim que alguém abrir o
				link público do formulário.
			</p>
		</div>
	{:else if data && rates}
		<div class="grid gap-3 sm:grid-cols-3 {loading ? 'opacity-60' : ''}">
			<div class="rounded-xl border border-gray-200 bg-white p-4">
				<p class="text-sm font-medium text-gray-700">Visitantes</p>
				<p class="mt-1 text-3xl font-bold text-gray-900 tabular-nums">{nf.format(data.views)}</p>
				<p class="mt-0.5 text-xs text-gray-500">Pessoas que abriram o formulário.</p>
			</div>
			<div class="rounded-xl border border-gray-200 bg-white p-4">
				<p class="text-sm font-medium text-gray-700">Responderam</p>
				<p class="mt-1 text-3xl font-bold text-gray-900 tabular-nums">{nf.format(data.submits)}</p>
				<p class="mt-0.5 text-xs text-gray-500">Pessoas que enviaram as respostas.</p>
			</div>
			<div class="rounded-xl border border-gray-200 bg-white p-4">
				<p class="text-sm font-medium text-gray-700">Taxa de conversão</p>
				<p class="mt-1 text-3xl font-bold text-brand-800 tabular-nums">
					{pf.format(rates.completion)}%
				</p>
				<p class="mt-0.5 text-xs text-gray-500">De cada 100 visitantes, quantos enviaram.</p>
			</div>
		</div>

		{#if callout}
			<p
				class="rounded-lg px-3 py-2 text-sm font-medium {callout.startsWith('Maior')
					? 'bg-amber-100 text-amber-900'
					: 'bg-brand-50 text-brand-800'}"
			>
				{callout}
			</p>
		{/if}

		<div
			class="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-start gap-x-3 rounded-xl border border-gray-200 bg-white p-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] sm:p-5 {loading
				? 'opacity-60'
				: ''}"
		>
			<div class="funnel" role="img" aria-label={summary}>
				{#each stages as s, i (s.id)}
					{#if s.paths}
						<!-- The funnel splits: one strip per path, as wide as its share of people. -->
						<div
							class="flex w-full justify-center"
							style="height: {height(s)}px; clip-path: {shape(i)}"
						>
							<div class="flex h-full gap-1 py-1" style="width: {widths[i]}%">
								{#each s.paths as p, j (j)}
									<div
										class="h-full min-w-1"
										style="flex: {p.count} 1 0; background: {pathColor(p, j)}"
									></div>
								{/each}
							</div>
						</div>
					{:else}
						<div
							class="w-full"
							style="height: {height(s)}px; clip-path: {shape(i)}; background: {tone(i)}"
						></div>
					{/if}
				{/each}
			</div>
			<ol>
				{#each stages as s (s.id)}
					{@const loss = s.from && lossText(s.from.count, s.count)}
					<li class="relative flex flex-col justify-center" style="height: {height(s)}px">
						{#if loss}
							<span
								class="absolute top-0 left-0 z-10 -translate-y-1/2 rounded-full px-2 py-0.5 text-xs font-medium tabular-nums {s.worst
									? 'bg-amber-100 text-amber-900 ring-1 ring-amber-400'
									: 'bg-gray-100 text-gray-600'}"
							>
								{loss}
							</span>
						{/if}
						<span class="truncate text-sm font-medium text-gray-700" title={s.label}>
							{s.label}
						</span>
						<span class="text-2xl leading-tight font-bold text-gray-900 tabular-nums">
							{nf.format(s.count)}
							<span class="text-sm font-medium text-gray-500">
								{#if s.paths && !s.from}passaram por aqui{:else}· {pf.format(s.pctOfViews)}%<span
										class="hidden sm:inline"
									>
										&nbsp;dos visitantes
									</span>{/if}
							</span>
						</span>
						{#if s.paths}
							<ul class="mt-1 text-sm text-gray-700">
								{#each s.paths as p, j (j)}
									<li class="flex h-6 items-center gap-2 {p.others ? 'text-gray-500' : ''}">
										<span
											aria-hidden="true"
											class="size-2.5 shrink-0 rounded-full"
											style="background: {pathColor(p, j)}"
										></span>
										<span class="truncate" title={p.label}>{p.label}</span>
										<span class="font-semibold tabular-nums">{nf.format(p.count)}</span>
									</li>
									{#if p.steps.length > 1}
										{#each p.steps as x, k (k)}
											<li class="flex h-6 items-center gap-2 pl-5 text-xs text-gray-500">
												<span class="truncate" title={x.label}>{x.label}</span>
												<span class="tabular-nums">{nf.format(x.count)}</span>
											</li>
										{/each}
									{/if}
								{/each}
							</ul>
						{/if}
					</li>
				{/each}
			</ol>
		</div>

		<p class="text-xs text-gray-500">
			Cada pessoa é contada uma vez por visita. As etapas mostradas são as da versão que você está
			editando agora.
		</p>
	{/if}
</div>

<style>
	@media (prefers-reduced-motion: no-preference) {
		.funnel {
			transform-origin: top center;
			animation: funnel-in 0.5s ease-out;
		}
	}
	@keyframes funnel-in {
		from {
			opacity: 0;
			transform: scaleY(0.92) scaleX(0.96);
		}
	}
</style>
