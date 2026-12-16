<script lang="ts">
	import { page } from '$app/state';
	import { ApiError, api } from '#lib/api.ts';
	import FormRunner from '#lib/components/FormRunner.svelte';
	import type { Stage } from '#lib/runner.ts';
	import type { Answers } from '#lib/conditions.ts';
	import { hiddenAnswersFromUrl } from '#lib/pipe.ts';
	import { answerErrors, buildSubmission, clientErrors, type PublicForm } from '#lib/responses.ts';

	let form = $state<PublicForm | null>(null);
	let loadError = $state('');
	let answers = $state<Answers>({});
	let errors = $state<Record<string, string>>({});
	let generalError = $state('');
	let sending = $state(false);
	let stage = $state<Stage>('form');
	// Bumped to restart the form (first page, fresh state) after "send another".
	let runKey = $state(0);

	$effect(() => {
		const id = page.params.id;
		if (!id) return;
		api<PublicForm>(`/public/forms/${id}`)
			.then((f) => {
				form = f;
				answers = hiddenAnswersFromUrl(f.fields, page.url.searchParams);
				stage = f.welcome.enabled ? 'welcome' : 'form';
			})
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
			stage = 'ending';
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
		if (!form) return;
		answers = hiddenAnswersFromUrl(form.fields, page.url.searchParams);
		errors = {};
		generalError = '';
		stage = form.welcome.enabled ? 'welcome' : 'form';
		runKey++;
	}
</script>

<svelte:head><title>{form?.title ?? 'Formulário'}</title></svelte:head>

{#if form}
	{#key runKey}
		<FormRunner
			{form}
			bind:answers
			bind:stage
			{errors}
			{generalError}
			submitting={sending}
			onsubmit={submit}
			onrestart={answerAgain}
		/>
	{/key}
{:else}
	<main class="min-h-screen bg-gray-50 px-4 py-10">
		<div class="mx-auto max-w-2xl">
			{#if loadError}
				<div class="rounded-xl border border-gray-200 bg-white p-8 text-center shadow-sm">
					<p class="text-gray-700">{loadError}</p>
				</div>
			{:else}
				<p class="text-center text-gray-500">Carregando…</p>
			{/if}
		</div>
	</main>
{/if}
