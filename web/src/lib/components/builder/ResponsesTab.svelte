<script lang="ts">
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import { api } from '#lib/api.ts';
	import type { Form, FormVersion } from '#lib/forms.ts';
	import { formatAnswer, type FormResponse } from '#lib/responses.ts';

	let { form }: { form: Form } = $props();

	const PAGE = 50;

	let versions = $state<FormVersion[] | null>(null);
	let selected = $state<number | null>(null);
	let responses = $state<FormResponse[]>([]);
	let loading = $state(false);
	let hasMore = $state(false);
	let error = $state('');

	// Columns come from the selected version, so answers always match the questions asked.
	let version = $derived(versions?.find((v) => v.version === selected) ?? null);
	let questions = $derived((version?.fields ?? []).filter((f) => f.type !== 'page'));

	async function loadVersions() {
		try {
			const res = await api<{ data: FormVersion[] }>(`/forms/${form.id}/versions`);
			versions = res.data;
			// Default: newest version that has responses, else the newest one.
			selected = (res.data.find((v) => v.response_count > 0) ?? res.data[0])?.version ?? null;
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

	const dateTime = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

	void loadVersions();
</script>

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
						v{v.version}{v.version === form.published_version ? ' (atual)' : ''} · publicada em
						{dateTime.format(new Date(v.published_at))} · {v.response_count}
						{v.response_count === 1 ? 'resposta' : 'respostas'}
					</option>
				{/each}
			</select>
		</label>
		{#if version && responses.length}
			<span class="text-gray-500">mais recentes primeiro</span>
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
						{#each questions as f (f.id)}
							<th class="max-w-60 px-3 py-2 font-medium">{f.label}</th>
						{/each}
						<th class="px-3 py-2"><span class="sr-only">Ações</span></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-gray-100">
					{#each responses as r (r.id)}
						<tr class="align-top hover:bg-gray-50">
							<td class="px-3 py-2 whitespace-nowrap text-gray-500">
								{dateTime.format(new Date(r.submitted_at))}
							</td>
							{#each questions as f (f.id)}
								{@const text = formatAnswer(f, r.answers[f.id])}
								<td class="max-w-60 px-3 py-2 break-words whitespace-pre-line text-gray-800">
									{#if text}{text}{:else}<span class="text-gray-300">—</span>{/if}
								</td>
							{/each}
							<td class="px-3 py-2 text-right">
								<button
									onclick={() => remove(r)}
									class="rounded px-2 py-1 text-red-600 hover:bg-red-50"
									aria-label="Excluir resposta"
								>
									Excluir
								</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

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
