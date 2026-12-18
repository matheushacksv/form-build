<script lang="ts">
	import { resolve } from '$app/paths';
	import { ApiError, api } from '#lib/api.ts';
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import {
		barWidth,
		compareRows,
		conversion,
		durationTip,
		experimentError,
		splitText,
		verdict,
		verdictText,
		winnerText,
		type Experiment,
		type Experiments,
		type Variant
	} from '#lib/experiment.ts';
	import type { Form } from '#lib/forms.ts';

	let {
		form,
		beforeFinish,
		onfinished
	}: {
		form: Form;
		/** Saves pending edits so nothing is lost or written over the new content. */
		beforeFinish: () => Promise<boolean>;
		/** Called after a test ended; with `replaced` the form content changed on the server: reload it. */
		onfinished: (replaced: boolean) => Promise<void>;
	} = $props();

	const pf = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 });
	const nf = new Intl.NumberFormat('pt-BR');
	const date = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short' });

	let data = $state<Experiments | null>(null);
	let loading = $state(true);
	let error = $state('');
	let busy = $state(false);
	let actionError = $state('');
	let invalidLink = $state(false);
	let split = $state(50);

	let current = $derived(data?.current ?? null);

	async function load() {
		loading = true;
		error = '';
		try {
			data = await api<Experiments>(`/forms/${form.id}/experiment`);
		} catch {
			error = 'Não foi possível carregar o teste.';
		} finally {
			loading = false;
		}
	}

	// Loads when the tab opens (the tab is mounted only while open) and again on request.
	$effect(() => {
		void form.id;
		void load();
	});

	/** Runs one action; shows plain errors; returns the API result or null. */
	async function run<T>(fn: () => Promise<T>): Promise<T | null> {
		busy = true;
		actionError = '';
		invalidLink = false;
		try {
			return await fn();
		} catch (err) {
			if (err instanceof ApiError) {
				actionError = experimentError(err.status, err.message);
				invalidLink = err.status === 422;
			} else actionError = experimentError(0, '');
			return null;
		} finally {
			busy = false;
		}
	}

	async function create() {
		const exp = await run(() =>
			api<Experiment>(`/forms/${form.id}/experiment`, { method: 'POST' })
		);
		if (exp) {
			split = 50;
			data = { current: exp, past: data?.past ?? [] };
		}
	}

	async function start() {
		const exp = await run(() =>
			api<Experiment>(`/forms/${form.id}/experiment/start`, {
				method: 'POST',
				body: JSON.stringify({ split })
			})
		);
		if (exp) {
			data = { current: exp, past: data?.past ?? [] };
			toast.success('Teste começou. Quem abrir o link já vê uma das duas versões.');
		}
	}

	async function discard() {
		const ok = await confirmDialog({
			title: 'Descartar a versão B?',
			message: 'O que você mudou na versão B será apagado.',
			confirmLabel: 'Descartar',
			danger: true
		});
		if (!ok) return;
		const done = await run(() => api<void>(`/forms/${form.id}/experiment`, { method: 'DELETE' }));
		if (done !== null) {
			data = { current: null, past: data?.past ?? [] };
			toast.success('Versão B descartada.');
		}
	}

	async function finish(winner: Variant) {
		const ok = await confirmDialog(
			winner === 'b'
				? {
						title: 'Ficar com a versão B?',
						message:
							'A versão B vira o formulário publicado e substitui o que você está editando. Mudanças ainda não publicadas no rascunho serão perdidas.',
						confirmLabel: 'Ficar com a versão B',
						danger: form.has_unpublished_changes
					}
				: {
						title: 'Ficar com a versão A?',
						message: 'O teste termina e todo mundo volta a ver a versão A.',
						confirmLabel: 'Ficar com a versão A'
					}
		);
		if (!ok) return;
		if (!(await beforeFinish())) {
			actionError = 'Não foi possível salvar as alterações. Tente novamente.';
			return;
		}
		const exp = await run(() =>
			api<Experiment>(`/forms/${form.id}/experiment/finish`, {
				method: 'POST',
				body: JSON.stringify({ winner })
			})
		);
		if (!exp) return;
		await onfinished(winner === 'b');
		toast.success(winner === 'b' ? 'Agora todos veem a versão B.' : 'Agora todos veem a versão A.');
		await load();
	}

	let scoring = $derived(!!form.settings?.scoring);
	let booking = $derived(
		!!form.ending?.booking || (form.endings ?? []).some((e) => !!e.ending?.booking)
	);

	let runningVerdict = $derived(
		current?.status === 'running' ? verdict(current.results.a, current.results.b) : null
	);
	let tip = $derived(current?.status === 'running' ? durationTip(current.started_at) : null);
	let rows = $derived(
		current && current.status !== 'draft'
			? compareRows(current.results.a, current.results.b, { scoring, booking })
			: []
	);

	const card = 'rounded-xl border border-gray-200 bg-white p-4 sm:p-5';
	const primary =
		'rounded-lg bg-brand-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50';
	const secondary =
		'rounded-lg border border-gray-300 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50';

	const editLink = (id: string) => resolve('/(app)/forms/[id]', { id });
	const dayText = (iso: string | null) => (iso ? date.format(new Date(iso)) : '');
</script>

{#snippet versionCard(exp: Experiment, v: Variant)}
	{@const s = exp.results[v]}
	<section class={card} aria-label="Versão {v.toUpperCase()}">
		<div class="flex items-baseline justify-between gap-2">
			<h3 class="font-semibold text-gray-900">
				Versão {v.toUpperCase()}
				<span class="text-sm font-normal text-gray-500">({v === 'a' ? 'a atual' : 'a nova'})</span>
			</h3>
			<p class="text-xs text-gray-500">
				{#if v === 'b'}{exp.split}%{:else}{100 - exp.split}%{/if} dos visitantes
			</p>
		</div>
		<p
			class="mt-2 text-4xl font-bold tabular-nums {v === 'b' ? 'text-brand-800' : 'text-gray-900'}"
		>
			{pf.format(conversion(s))}%
		</p>
		<p class="text-xs text-gray-500">De cada 100 visitantes, quantos responderam.</p>
		<ul class="mt-4 space-y-3">
			{#each rows as r (r.id)}
				{@const n = r[v]}
				<li>
					<div class="flex items-baseline justify-between text-sm">
						<span class="text-gray-700">{r.label}</span>
						<span class="font-semibold text-gray-900 tabular-nums">{nf.format(n)}</span>
					</div>
					<div class="mt-1 h-2.5 rounded-full bg-gray-100" aria-hidden="true">
						<div
							class="bar h-full rounded-full {v === 'b' ? 'bg-brand-600' : 'bg-gray-500'}"
							style="width: {barWidth(n, r.max)}%"
						></div>
					</div>
				</li>
			{/each}
		</ul>
	</section>
{/snippet}

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-lg font-semibold text-gray-900">Teste A/B</h2>
		<button type="button" onclick={() => void load()} disabled={loading} class={secondary}>
			{loading ? 'Atualizando…' : 'Atualizar'}
		</button>
	</div>

	{#if error}
		<p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
	{:else if !data}
		<p class="text-sm text-gray-500">Carregando…</p>
	{:else}
		{#if actionError}
			<p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
				{actionError}
				{#if invalidLink && current?.draft_form_id}
					<a href={editLink(current.draft_form_id)} class="font-medium underline">
						Corrigir a versão B
					</a>
				{/if}
			</p>
		{/if}

		{#if !current}
			<div class={card}>
				<p class="font-medium text-gray-900">Descubra qual versão converte mais</p>
				<p class="mt-1 max-w-xl text-sm text-gray-600">
					Mostre duas versões do mesmo formulário no mesmo link. Metade das pessoas vê uma, metade
					vê a outra. No fim, você fica com a que mais gente respondeu.
				</p>
				{#if form.status !== 'published'}
					<p class="mt-3 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900">
						{form.status === 'closed' ? 'Reabra' : 'Publique'} o formulário antes de criar um teste.
					</p>
				{:else if form.has_unpublished_changes}
					<p class="mt-3 rounded-lg bg-gray-50 px-3 py-2 text-sm text-gray-700">
						A versão B começa igual à versão publicada, sem as mudanças que você ainda não publicou.
					</p>
				{/if}
				<button
					type="button"
					onclick={() => void create()}
					disabled={busy || form.status !== 'published'}
					class="mt-4 {primary}"
				>
					Criar versão B
				</button>
			</div>
		{:else if current.status === 'draft'}
			<div class={card}>
				<p class="font-medium text-gray-900">Prepare o teste</p>
				<ol class="mt-3 space-y-5 text-sm text-gray-700">
					<li>
						<p class="font-medium text-gray-900">1. Edite a versão B</p>
						<p class="text-gray-600">
							Ela começou igual à versão publicada. Mude o que quiser testar.
						</p>
						{#if current.draft_form_id}
							<a href={editLink(current.draft_form_id)} class="mt-2 inline-block {secondary}">
								Editar versão B
							</a>
						{/if}
						<p class="mt-2 text-xs text-gray-500">
							Dica: mude uma coisa de cada vez. Assim você sabe o que fez a diferença.
						</p>
						{#if current.missing_fields.length}
							<div class="mt-3 rounded-lg bg-amber-50 px-3 py-2 text-amber-900">
								<p class="font-medium">Atenção: o lead pode chegar incompleto.</p>
								<p>
									Estas perguntas são usadas por uma integração e não estão na versão B:
									{current.missing_fields.join(', ')}.
								</p>
							</div>
						{/if}
					</li>
					<li>
						<label for="ab-split" class="block font-medium text-gray-900">
							2. Escolha quantas pessoas veem a versão B
						</label>
						<input
							id="ab-split"
							type="range"
							min="10"
							max="90"
							step="10"
							bind:value={split}
							class="mt-2 w-full max-w-sm accent-brand-600"
						/>
						<p class="font-medium text-gray-800" aria-live="polite">{splitText(split)}</p>
					</li>
					<li>
						<p class="font-medium text-gray-900">3. Comece o teste</p>
						<div class="mt-2 flex flex-wrap gap-2">
							<button type="button" onclick={() => void start()} disabled={busy} class={primary}>
								Começar teste
							</button>
							<button
								type="button"
								onclick={() => void discard()}
								disabled={busy}
								class="rounded-lg px-3 py-1.5 text-sm text-red-600 hover:bg-red-50 disabled:opacity-50"
							>
								Descartar
							</button>
						</div>
					</li>
				</ol>
			</div>
		{:else}
			<div class={card}>
				<p class="font-medium text-gray-900">Teste em andamento</p>
				<p class="mt-1 text-sm text-gray-600">
					Começou em {dayText(current.started_at)}. {splitText(current.split)}.
				</p>
				{#if runningVerdict}
					<p
						class="mt-3 rounded-lg px-3 py-2 text-sm font-medium {runningVerdict.kind === 'winner'
							? 'bg-brand-50 text-brand-800'
							: 'bg-gray-50 text-gray-700'}"
					>
						{verdictText(runningVerdict)}
					</p>
				{/if}
				{#if tip}<p class="mt-2 text-xs text-gray-500">{tip}</p>{/if}
			</div>

			<div class="grid gap-4 md:grid-cols-2">
				{@render versionCard(current, 'a')}
				{@render versionCard(current, 'b')}
			</div>

			<div class={card}>
				<p class="font-medium text-gray-900">Encerrar o teste</p>
				<p class="mt-1 text-sm text-gray-600">Escolha a versão que fica para todo mundo.</p>
				<div class="mt-3 flex flex-wrap gap-2">
					<button type="button" onclick={() => void finish('a')} disabled={busy} class={secondary}>
						Ficar com a versão A
					</button>
					<button type="button" onclick={() => void finish('b')} disabled={busy} class={primary}>
						Ficar com a versão B
					</button>
				</div>
			</div>
		{/if}

		{#if data.past.length}
			<div>
				<h3 class="mb-2 font-semibold text-gray-900">Testes anteriores</h3>
				<ul class="divide-y divide-gray-100 rounded-xl border border-gray-200 bg-white text-sm">
					{#each data.past as p (p.id)}
						<li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3">
							<span class="text-gray-700">{dayText(p.started_at)} a {dayText(p.ended_at)}</span>
							<span class="font-medium text-gray-900">{winnerText(p.winner)}</span>
							<span class="text-gray-600 tabular-nums">
								Versão A: {pf.format(conversion(p.results.a))}% · Versão B: {pf.format(
									conversion(p.results.b)
								)}%
							</span>
						</li>
					{/each}
				</ul>
			</div>
		{/if}
	{/if}
</div>

<style>
	@media (prefers-reduced-motion: no-preference) {
		.bar {
			transition: width 0.5s ease-out;
		}
	}
</style>
