<script lang="ts">
	import { page } from '$app/state';
	import { ApiError, api } from '#lib/api.ts';
	import EndingScreen from '#lib/components/EndingScreen.svelte';
	import PagedForm from '#lib/components/PagedForm.svelte';
	import type { Answers } from '#lib/conditions.ts';
	import { answerErrors, buildSubmission, clientErrors, type PublicForm } from '#lib/responses.ts';

	let form = $state<PublicForm | null>(null);
	let loadError = $state('');
	let answers = $state<Answers>({});
	let errors = $state<Record<string, string>>({});
	let generalError = $state('');
	let sending = $state(false);
	let sent = $state(false);
	// Bumped to restart the form (first page, fresh state) after "send another".
	let runKey = $state(0);

	$effect(() => {
		const id = page.params.id;
		if (!id) return;
		api<PublicForm>(`/public/forms/${id}`)
			.then((f) => (form = f))
			.catch((err: unknown) => {
				loadError =
					err instanceof ApiError && err.status === 404
						? 'Este formulário não existe ou não está aceitando respostas.'
						: 'Não foi possível carregar o formulário. Tente novamente.';
			});
	});

	async function submit() {
		if (!form) return;
		generalError = '';
		// Pages may have been skipped back and forth: check every visible question again.
		errors = clientErrors(form.fields, answers);
		if (Object.keys(errors).length) {
			generalError = 'Confira as respostas destacadas.';
			return;
		}

		sending = true;
		try {
			await api(`/public/forms/${form.id}/responses`, {
				method: 'POST',
				body: JSON.stringify({
					answers: buildSubmission(form.fields, answers),
					version: form.version
				})
			});
			sent = true;
			window.scrollTo({ top: 0 });
		} catch (err) {
			if (err instanceof ApiError && err.status === 422) {
				const { byField, other } = answerErrors(err.details);
				errors = byField;
				generalError = other.length
					? 'Algumas respostas são inválidas.'
					: 'Corrija as respostas marcadas.';
			} else if (err instanceof ApiError && err.status === 409) {
				// The owner published a new version while this page was open: load it and
				// keep the answers that still apply.
				try {
					form = await api<PublicForm>(`/public/forms/${form.id}`);
					generalError = 'O formulário foi atualizado. Revise suas respostas e envie de novo.';
				} catch {
					generalError = 'Este formulário não está mais aceitando respostas.';
				}
			} else if (err instanceof ApiError && err.status === 404) {
				generalError = 'Este formulário não está mais aceitando respostas.';
			} else {
				generalError = 'Não foi possível enviar. Verifique sua conexão e tente novamente.';
			}
		} finally {
			sending = false;
		}
	}

	function answerAgain() {
		answers = {};
		errors = {};
		generalError = '';
		sent = false;
		runKey++;
	}
</script>

<svelte:head><title>{form?.title ?? 'Formulário'}</title></svelte:head>

<main class="min-h-screen bg-gray-50 px-4 py-10">
	<div class="mx-auto max-w-2xl">
		{#if loadError}
			<div class="rounded-xl border border-gray-200 bg-white p-8 text-center shadow-sm">
				<p class="text-gray-700">{loadError}</p>
			</div>
		{:else if !form}
			<p class="text-center text-gray-500">Carregando…</p>
		{:else if sent}
			<div class="rounded-xl border border-gray-200 bg-white p-8 shadow-sm">
				<EndingScreen ending={form.ending} formTitle={form.title} onanother={answerAgain} />
			</div>
		{:else}
			<div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm sm:p-8">
				<h1 class="text-2xl font-semibold text-gray-900">{form.title}</h1>
				{#if form.description}
					<p class="mt-2 whitespace-pre-line text-gray-600">{form.description}</p>
				{/if}
				<p class="mt-4 mb-8 text-sm text-gray-500">
					<span class="text-red-600">*</span> Obrigatória
				</p>

				{#if generalError}
					<p role="alert" class="mb-6 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
						{generalError}
					</p>
				{/if}

				{#key runKey}
					<PagedForm
						fields={form.fields}
						bind:answers
						{errors}
						disabled={sending}
						submitting={sending}
						onsubmit={submit}
					/>
				{/key}
			</div>
		{/if}
	</div>
</main>
