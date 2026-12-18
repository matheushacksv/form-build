<script lang="ts">
	import { page } from '$app/state';
	import { track } from '#lib/analytics.ts';
	import { publicFormPath, rememberAb } from '#lib/ab.ts';
	import { ApiError, api, apiPrefetched } from '#lib/api.ts';
	import FormRunner from '#lib/components/FormRunner.svelte';
	import ThemeFrame from '#lib/components/ThemeFrame.svelte';
	import type { Stage } from '#lib/runner.ts';
	import type { Answers } from '#lib/conditions.ts';
	import { hiddenAnswersFromUrl } from '#lib/pipe.ts';
	import { loadMeta, type Meta } from '#lib/tracking.ts';
	import { collectTracking, startPixel, trackConversion } from '#lib/meta-pixel.ts';
	import { answerErrors, buildSubmission, clientErrors, type PublicForm } from '#lib/responses.ts';

	let form = $state<PublicForm | null>(null);
	let loadError = $state('');
	let answers = $state<Answers>({});
	let errors = $state<Record<string, string>>({});
	let generalError = $state('');
	let sending = $state(false);
	let meta: Meta = {};
	let stage = $state<Stage>('form');
	// Only in memory: it is the key to book a meeting and must not outlive this answer.
	let bookingToken = $state<string>();
	// Bumped to restart the form (first page, fresh state) after "send another".
	let runKey = $state(0);

	// Funnel analytics: each event once per page load (the server dedupes per session too).
	const sent: Record<string, true> = {};
	function trackOnce(kind: 'view' | 'start' | 'step', stepKey = '') {
		if (!form) return;
		const id = `${kind}:${stepKey}`;
		if (sent[id]) return;
		sent[id] = true;
		track(form.id, kind, stepKey, form.experiment);
	}

	$effect(() => {
		const id = page.params.id;
		if (!id) return;
		apiPrefetched<PublicForm>(publicFormPath(id))
			.then((f) => {
				form = f;
				rememberAb(f.id, f.experiment);
				meta = loadMeta(f.id);
				trackOnce('view');
				if (f.meta_pixel_id) startPixel(f.meta_pixel_id);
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
		// Meta Ads: the same event_id goes to the API (Conversions API) and the Pixel.
		const tracking = form.meta_pixel_id ? collectTracking(meta.fbclid) : undefined;
		try {
			const saved = await api<{ booking_token?: string } | undefined>(
				`/public/forms/${form.id}/responses`,
				{
					method: 'POST',
					body: JSON.stringify({
						answers: buildSubmission(form.fields, answers),
						version: form.version,
						...(form.experiment ? { experiment: form.experiment.id } : {}),
						meta,
						tracking
					})
				}
			);
			bookingToken = saved?.booking_token;
			// Only after the response is stored: a conversion without a lead would
			// teach the campaign to optimize for nothing.
			if (tracking) {
				trackConversion(form.meta_event_name || 'Lead', tracking.event_id, {
					content_name: form.title
				});
			}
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
					form = await api<PublicForm>(publicFormPath(form.id));
					rememberAb(form.id, form.experiment);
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
		bookingToken = undefined;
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
			{bookingToken}
			onsubmit={submit}
			onrestart={answerAgain}
			onstart={() => trackOnce('start')}
			onstep={(key: string) => trackOnce('step', key)}
			oninteract={() => trackOnce('start')}
		/>
	{/key}
{:else}
	<ThemeFrame theme={{}}>
		{#if loadError}
			<p role="alert" class="text-center text-(--fb-muted)">{loadError}</p>
		{:else}
			<p class="text-center text-(--fb-subtle)">Carregando…</p>
		{/if}
	</ThemeFrame>
{/if}
