<script lang="ts">
	import { currentUser } from '#lib/team.ts';
	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');

	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api.ts';
	import { duplicateForm } from '#lib/duplicate.ts';
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import { STATUS_LABEL, type Form, type FormSummary } from '#lib/forms.ts';
	import TemplatePicker from '#lib/components/TemplatePicker.svelte';
	import type { FormTemplate } from '#lib/templates.ts';

	let forms = $state<FormSummary[] | null>(null);
	let error = $state('');
	let duplicating = $state('');
	let picking = $state(false);
	/** Id of the model being created. */
	let creating = $state<string | null>(null);

	async function load() {
		try {
			const res = await api<{ data: FormSummary[] }>('/forms?limit=100');
			forms = res.data;
		} catch {
			error = 'Não foi possível carregar os formulários.';
		}
	}

	async function create(template: FormTemplate) {
		creating = template.id;
		try {
			const form = await api<Form>('/forms', {
				method: 'POST',
				body: JSON.stringify(template.payload)
			});
			await goto(resolve('/(app)/forms/[id]', { id: form.id }));
		} catch {
			toast.error('Não foi possível criar o formulário.');
			creating = null;
		}
	}

	async function duplicate(form: FormSummary) {
		duplicating = form.id;
		await duplicateForm(form.id);
		duplicating = '';
	}

	async function remove(form: FormSummary) {
		const n = form.response_count;
		const ok = await confirmDialog({
			title: `Excluir "${form.title}"?`,
			message:
				(n > 0
					? `As ${n} ${n === 1 ? 'resposta' : 'respostas'} dele também serão excluídas. `
					: '') + 'Essa ação não pode ser desfeita.',
			confirmLabel: 'Excluir',
			danger: true
		});
		if (!ok) return;
		try {
			await api(`/forms/${form.id}`, { method: 'DELETE' });
			forms = forms?.filter((f) => f.id !== form.id) ?? null;
			toast.success('Formulário excluído.');
		} catch {
			toast.error('Não foi possível excluir o formulário.');
		}
	}

	const badge: Record<FormSummary['status'], string> = {
		draft: 'bg-gray-100 text-gray-700',
		published: 'bg-green-100 text-green-800',
		closed: 'bg-amber-100 text-amber-800'
	};

	void load();
</script>

<svelte:head><title>Formulários · Grupo Enriquecedor</title></svelte:head>

<main class="mx-auto max-w-6xl px-4 py-8">
	<div class="mb-6 flex items-center justify-between">
		<h1 class="text-2xl font-semibold text-gray-900">Formulários</h1>
		<button
			onclick={() => (picking = true)}
			class="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700"
		>
			Novo formulário
		</button>
	</div>

	{#if error}
		<p role="alert" class="mb-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
	{/if}

	{#if forms === null}
		<p class="text-gray-500">Carregando…</p>
	{:else if forms.length === 0}
		<div class="rounded-xl border border-dashed border-gray-300 bg-white p-10 text-center">
			<p class="text-gray-600">Você ainda não tem formulários.</p>
		</div>
	{:else}
		<ul class="divide-y divide-gray-200 overflow-hidden rounded-xl border border-gray-200 bg-white">
			{#each forms as form (form.id)}
				<li class="flex items-center justify-between gap-4 px-4 py-3 hover:bg-gray-50">
					<a href={resolve('/(app)/forms/[id]', { id: form.id })} class="min-w-0 flex-1">
						<p class="truncate font-medium text-gray-900">{form.title}</p>
						<p class="text-sm text-gray-500">
							{form.field_count}
							{form.field_count === 1 ? 'pergunta' : 'perguntas'} · {form.response_count}
							{form.response_count === 1 ? 'resposta' : 'respostas'}{#if form.created_by}
								· {form.created_by}{/if}
						</p>
					</a>
					<span class="rounded-full px-2.5 py-0.5 text-xs font-medium {badge[form.status]}">
						{STATUS_LABEL[form.status]}
					</span>
					<button
						onclick={() => duplicate(form)}
						disabled={duplicating !== ''}
						class="rounded-lg px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50"
						aria-label="Duplicar {form.title}"
					>
						{duplicating === form.id ? 'Duplicando…' : 'Duplicar'}
					</button>
					{#if admin}<button
							onclick={() => remove(form)}
							class="rounded-lg px-2 py-1 text-sm text-red-600 hover:bg-red-50"
							aria-label="Excluir {form.title}"
						>
							Excluir
						</button>{/if}
				</li>
			{/each}
		</ul>
	{/if}
</main>

<TemplatePicker
	open={picking}
	busyId={creating}
	onpick={create}
	onclose={() => (picking = false)}
/>
