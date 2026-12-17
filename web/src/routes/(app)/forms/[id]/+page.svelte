<script lang="ts">
	import { confirmDialog, copyText, toast } from '#lib/feedback.svelte.ts';
	import { tick } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { ApiError, api } from '#lib/api.ts';
	import { duplicateForm } from '#lib/duplicate.ts';
	import FieldEditor from '#lib/components/builder/FieldEditor.svelte';
	import FormPreview from '#lib/components/builder/FormPreview.svelte';
	import PageEditor from '#lib/components/builder/PageEditor.svelte';
	import EndingEditor from '#lib/components/builder/EndingEditor.svelte';
	import FlowMap from '#lib/components/builder/FlowMap.svelte';
	import FunnelTab from '#lib/components/builder/FunnelTab.svelte';
	import ResponsesTab from '#lib/components/builder/ResponsesTab.svelte';
	import IntegrationsTab from '#lib/components/builder/IntegrationsTab.svelte';
	import SettingsEditor from '#lib/components/builder/SettingsEditor.svelte';
	import ThemeEditor from '#lib/components/builder/ThemeEditor.svelte';
	import WelcomeEditor from '#lib/components/builder/WelcomeEditor.svelte';
	import type { RunnerForm, Stage } from '#lib/runner.ts';
	import {
		cleanSettings,
		cleanTheme,
		cleanWelcome,
		type Settings,
		type Theme,
		type Welcome
	} from '#lib/design.ts';
	import {
		cleanEnding,
		cleanEndingVariants,
		splitEndingProblems,
		type Ending,
		type EndingVariant
	} from '#lib/ending.ts';
	import {
		FIELD_TYPES,
		STATUS_LABEL,
		cleanField,
		conditionSummary,
		groupFieldErrors,
		isChoice,
		isPage,
		newOption,
		slugify,
		toEditorField,
		uniqueId,
		type EditorField,
		type FieldType,
		type Form
	} from '#lib/forms.ts';

	const AUTOSAVE_DELAY_MS = 800;

	let form = $state<Form | null>(null);
	let title = $state('');
	let description = $state('');
	let fields = $state<EditorField[]>([]);
	let ending = $state<Ending>({});
	let endings = $state<EndingVariant[]>([]);
	let theme = $state<Theme>({});
	let welcome = $state<Welcome>({});
	let settings = $state<Settings>({});
	// Left column: questions or design (theme, welcome, navigation).
	let section = $state<'questions' | 'design' | 'map'>('questions');
	// Open card: a field's _key, ENDING_KEY for the confirmation screen, or null.
	const ENDING_KEY = 'ending';

	let loadError = $state('');
	let saveState = $state<'idle' | 'saving' | 'saved' | 'error'>('idle');
	let publishing = $state(false);
	let tab = $state<'edit' | 'preview' | 'responses' | 'funnel' | 'integrations'>('edit');
	let expandedKey = $state<string | null>(null);
	let savedSnapshot = $state('');

	const payload = () => ({
		title: title.trim(),
		description: description.trim(),
		fields: fields.map(cleanField),
		ending: cleanEnding(ending),
		endings: cleanEndingVariants(endings),
		theme: cleanTheme(theme),
		welcome: cleanWelcome(welcome),
		settings: cleanSettings(settings)
	});

	let cleanFields = $derived(fields.map(cleanField));

	// Numbering: questions are counted without page markers; pages are counted
	// including the implicit first page when questions come before the first marker.
	let hasPages = $derived(fields.some(isPage));
	let implicitFirstPage = $derived(hasPages && fields.length > 0 && !isPage(fields[0]));
	let numbers = $derived.by(() => {
		let q = 0;
		let pg = implicitFirstPage ? 1 : 0;
		// Hidden fields are not questions: they keep the previous number (not shown).
		return fields.map((f) => (isPage(f) ? ++pg : f.type === 'hidden' ? q : ++q));
	});
	/** Questions before index i: the only valid condition targets for item i. */
	const candidatesFor = (i: number) => cleanFields.slice(0, i).filter((f) => !isPage(f));
	let dirty = $derived(form !== null && JSON.stringify(payload()) !== savedSnapshot);
	// Saved or unsaved edits that respondents do not see yet.
	let pendingChanges = $derived(
		form !== null && form.status !== 'draft' && (form.has_unpublished_changes || dirty)
	);

	// Problems come from the API after each save (the draft may be incomplete).
	let problems = $derived(groupFieldErrors(form?.problems ?? []));
	let endingSplit = $derived(splitEndingProblems(problems.other));
	// The preview follows the card being edited: the ending card shows the final screen.
	let previewScreen = $state<Stage>('form');
	// Problems of the design cards and conditional endings, by prefix.
	const startsWith = (prefix: string) => (p: string) => p.startsWith(prefix);
	let themeProblems = $derived(endingSplit.other.filter(startsWith('theme.')));
	let welcomeProblems = $derived(endingSplit.other.filter(startsWith('welcome.')));
	let settingsProblems = $derived(endingSplit.other.filter(startsWith('settings.')));
	let variantProblems = $derived(endingSplit.other.filter(startsWith('endings')));
	let designProblemCount = $derived(
		themeProblems.length + welcomeProblems.length + settingsProblems.length
	);
	let previewForm = $derived<RunnerForm>({
		title,
		description,
		fields: cleanFields,
		ending: cleanEnding(ending),
		endings: cleanEndingVariants(endings),
		theme: cleanTheme(theme),
		welcome: cleanWelcome(welcome),
		settings: cleanSettings(settings)
	});
	$effect(() => {
		// Opening a question card brings the preview back to the form.
		if (expandedKey !== null && expandedKey !== ENDING_KEY) previewScreen = 'form';
	});
	let problemCount = $derived((form?.problems ?? []).length);
	let formProblems = $derived(
		endingSplit.other
			.filter((p) => !/^(theme\.|welcome\.|settings\.|endings)/.test(p))
			.map((p) => (p.startsWith('title:') ? 'Dê um título ao formulário.' : p))
	);

	function applyForm(f: Form) {
		form = f;
		title = f.title;
		description = f.description;
		fields = f.fields.map((x) => toEditorField(x));
		ending = { ...f.ending };
		endings = structuredClone(f.endings ?? []);
		theme = { ...f.theme };
		welcome = { ...f.welcome };
		settings = { ...f.settings };
		savedSnapshot = JSON.stringify(payload());
		saveState = 'saved';
	}

	$effect(() => {
		const id = page.params.id;
		if (!id) return;
		api<Form>(`/forms/${id}`)
			.then(applyForm)
			.catch((err: unknown) => {
				loadError =
					err instanceof ApiError && err.status === 404
						? 'Formulário não encontrado.'
						: 'Não foi possível carregar o formulário.';
			});
	});

	// ---------- autosave ----------

	let saving: Promise<boolean> | null = null;

	/** Saves the current working copy. Concurrent calls wait and then save again if still dirty. */
	async function save(): Promise<boolean> {
		if (!form) return false;
		if (saving) {
			await saving;
			if (!dirty) return true;
		}
		const id = form.id;
		saving = (async () => {
			saveState = 'saving';
			const body = payload();
			try {
				form = await api<Form>(`/forms/${id}`, {
					method: 'PUT',
					body: JSON.stringify(body)
				});
				savedSnapshot = JSON.stringify(body);
				saveState = 'saved';
				return true;
			} catch {
				saveState = 'error';
				return false;
			}
		})();
		try {
			return await saving;
		} finally {
			saving = null;
		}
	}

	$effect(() => {
		// Track every edit; save shortly after the user stops typing.
		const snapshot = JSON.stringify(payload());
		if (!form || snapshot === savedSnapshot) return;
		const timer = setTimeout(() => void save(), AUTOSAVE_DELAY_MS);
		return () => clearTimeout(timer);
	});

	beforeNavigate((nav) => {
		if (!dirty || nav.type === 'leave' || !nav.to) return;
		// Finish saving before leaving the page instead of asking the user.
		nav.cancel();
		const target = nav.to.url.href;
		void save().then(async (ok) => {
			if (
				ok ||
				(await confirmDialog({
					title: 'Sair sem salvar?',
					message: 'Não foi possível salvar as últimas alterações. Se sair agora, elas se perdem.',
					confirmLabel: 'Sair mesmo assim',
					cancelLabel: 'Ficar',
					danger: true
				}))
			) {
				savedSnapshot = JSON.stringify(payload());
				// eslint-disable-next-line svelte/no-navigation-without-resolve -- target came from the router
				void goto(target);
			}
		});
	});

	function onBeforeUnload(e: BeforeUnloadEvent) {
		if (dirty) e.preventDefault();
	}

	function onKeydown(e: KeyboardEvent) {
		if ((e.ctrlKey || e.metaKey) && e.key === 's') {
			e.preventDefault();
			if (dirty) void save();
		}
	}

	// ---------- field ids ----------

	function takenIds(except?: EditorField): Set<string> {
		return new Set(fields.filter((f) => f !== except).map((f) => f.id));
	}

	/** Renames a field id and updates every rule that pointed to the old id. */
	function renameId(field: EditorField, nextId: string) {
		const prev = field.id;
		if (prev === nextId) return;
		field.id = nextId;
		for (const f of fields) {
			for (const r of f.condition?.rules ?? []) if (r.field === prev) r.field = nextId;
		}
	}

	function onLabelInput(field: EditorField) {
		if (!field._autoId) return;
		const fallback = isPage(field) ? 'etapa' : 'pergunta';
		renameId(field, uniqueId(slugify(field.label || fallback), takenIds(field)));
	}

	function onIdChange(field: EditorField, raw: string) {
		field._autoId = false;
		renameId(field, uniqueId(slugify(raw || field.label || 'pergunta'), takenIds(field)));
	}

	// ---------- field list ----------

	async function expand(key: string) {
		expandedKey = key;
		await tick();
		document
			.getElementById(`field-${key}`)
			?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
	}

	async function toggleEnding(open = expandedKey !== ENDING_KEY) {
		expandedKey = open ? ENDING_KEY : null;
		previewScreen = open ? 'ending' : 'form';
		if (!open) return;
		await tick();
		document
			.getElementById('ending-editor')
			?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
	}

	/** Opens the node clicked on the flow map in the editor. */
	async function openFlowNode(nodeId: string) {
		if (nodeId === 'welcome') {
			section = 'design';
			return;
		}
		section = 'questions';
		await tick();
		if (nodeId.startsWith('ending:')) return void toggleEnding(true);
		const key = nodeId.slice('page:'.length);
		// The implicit first page has no marker: open its first question.
		const target = key ? fields.find((f) => f.id === key) : fields.find((f) => !isPage(f));
		if (target) void expand(target._key);
	}

	function addField(type: FieldType) {
		const label = 'Nova pergunta';
		const field = toEditorField(
			{
				id: uniqueId(slugify(label), takenIds()),
				type,
				label,
				required: false,
				...(isChoice(type) ? { options: [newOption(1), newOption(2)] } : {})
			},
			true
		);
		fields.push(field);
		void expand(field._key);
	}

	function addPage() {
		// No default title: the "Etapa N" number is shown by the editor and follows the
		// page's position, so a title with a number would go stale after moving pages.
		const marker = toEditorField(
			{ id: uniqueId('etapa', takenIds()), type: 'page', label: '', required: false },
			true
		);
		fields.push(marker);
		void expand(marker._key);
	}

	function move(i: number, delta: -1 | 1) {
		const j = i + delta;
		[fields[i], fields[j]] = [fields[j], fields[i]];
	}

	function duplicate(i: number) {
		const src = fields[i];
		const copy = toEditorField(cleanField(src));
		copy.id = uniqueId(src.id, takenIds());
		copy.label = `${src.label} (cópia)`;
		fields.splice(i + 1, 0, copy);
		void expand(copy._key);
	}

	async function remove(i: number) {
		if (isPage(fields[i])) {
			// Its questions simply join the previous page.
			fields.splice(i, 1);
			return;
		}
		const id = fields[i].id;
		const dependents = fields.filter((f) => f.condition?.rules.some((r) => r.field === id));
		const n = dependents.length;
		const ok = await confirmDialog({
			title: `Excluir "${fields[i].label || 'pergunta sem título'}"?`,
			message: n
				? `${n} ${n === 1 ? 'pergunta usa' : 'perguntas usam'} esta pergunta em condições; essas regras também serão removidas.`
				: undefined,
			confirmLabel: 'Excluir',
			danger: true
		});
		// The list may have changed while the dialog was open.
		if (!ok || fields[i]?.id !== id) return;
		for (const f of dependents) {
			if (!f.condition) continue;
			f.condition.rules = f.condition.rules.filter((r) => r.field !== id);
			if (f.condition.rules.length === 0) f.condition = undefined;
		}
		fields.splice(i, 1);
	}

	function showFirstProblem() {
		const first = [...problems.byField.keys()].sort((a, b) => a - b)[0];
		tab = 'edit';
		if (first !== undefined && fields[first]) void expand(fields[first]._key);
		else if (endingSplit.ending.length || variantProblems.length) void toggleEnding(true);
		else if (designProblemCount) section = 'design';
	}

	// ---------- publish / close ----------

	async function setStatus(action: 'publish' | 'close') {
		if (!form) return;
		if (
			action === 'close' &&
			!(await confirmDialog({
				title: 'Encerrar o formulário?',
				message: 'Ele deixa de aceitar respostas. Você pode reabrir depois.',
				confirmLabel: 'Encerrar'
			}))
		)
			return;
		if (dirty && !(await save())) {
			toast.error('Não foi possível salvar as alterações. Tente novamente.');
			return;
		}
		if (action === 'publish' && problemCount > 0) {
			showFirstProblem();
			return;
		}
		publishing = true;
		try {
			form = await api<Form>(`/forms/${form.id}/${action}`, { method: 'POST' });
			toast.success(action === 'publish' ? 'Formulário publicado.' : 'Formulário encerrado.');
		} catch (err) {
			if (err instanceof ApiError && err.message === 'form has no fields')
				toast.error('Adicione ao menos uma pergunta antes de publicar.');
			else if (err instanceof ApiError && err.status === 422) {
				form.problems = err.details;
				showFirstProblem();
				toast.error('Corrija os itens destacados antes de publicar.');
			} else toast.error('Não foi possível concluir a ação. Tente novamente.');
		} finally {
			publishing = false;
		}
	}

	async function duplicateThisForm() {
		if (!form) return;
		if (dirty && !(await save())) {
			toast.error('Não foi possível salvar as alterações. Tente novamente.');
			return;
		}
		publishing = true;
		await duplicateForm(form.id);
		publishing = false;
	}

	let publicUrl = $derived(form ? `${page.url.origin}${resolve('/f/[id]', { id: form.id })}` : '');

	const primaryButton =
		'rounded-lg bg-brand-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50';
</script>

<svelte:window onkeydown={onKeydown} onbeforeunload={onBeforeUnload} />
<svelte:head><title>{title || 'Formulário'} · Grupo Enriquecedor</title></svelte:head>

{#if loadError}
	<main class="mx-auto max-w-3xl px-4 py-10">
		<p class="text-gray-700">{loadError}</p>
		<a href={resolve('/(app)')} class="mt-2 inline-block text-brand-800">← Voltar</a>
	</main>
{:else if !form}
	<main class="mx-auto max-w-3xl px-4 py-10 text-gray-500">Carregando…</main>
{:else}
	<div class="sticky top-0 z-10 border-b border-gray-200 bg-white/95 backdrop-blur">
		<div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
			<div class="flex flex-wrap items-center gap-3">
				<a href={resolve('/(app)')} class="text-sm text-gray-500 hover:text-gray-800">
					← Formulários
				</a>
				<span class="rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-700">
					{STATUS_LABEL[form.status]}{form.published_version ? ` · v${form.published_version}` : ''}
				</span>
				<span
					class="text-xs {saveState === 'error' ? 'text-red-600' : 'text-gray-500'}"
					aria-live="polite"
				>
					{#if saveState === 'error'}
						Não foi possível salvar.
						<button class="underline" onclick={() => void save()}>Tentar de novo</button>
					{:else if saveState === 'saving' || dirty}
						Salvando…
					{:else}
						Rascunho salvo
					{/if}
				</span>
			</div>

			<div class="flex items-center gap-2">
				<div class="mr-2 flex rounded-lg bg-gray-100 p-0.5 text-sm" role="tablist">
					<button
						role="tab"
						aria-selected={tab === 'edit' || tab === 'preview'}
						onclick={() => (tab = 'edit')}
						class="rounded-md px-3 py-1 {tab === 'edit' || tab === 'preview'
							? 'bg-white shadow-sm'
							: 'text-gray-600'}"
					>
						Editar
					</button>
					<button
						role="tab"
						aria-selected={tab === 'responses'}
						onclick={() => (tab = 'responses')}
						class="rounded-md px-3 py-1 {tab === 'responses'
							? 'bg-white shadow-sm'
							: 'text-gray-600'}"
					>
						Respostas
					</button>
					<button
						role="tab"
						aria-selected={tab === 'funnel'}
						onclick={() => (tab = 'funnel')}
						class="rounded-md px-3 py-1 {tab === 'funnel' ? 'bg-white shadow-sm' : 'text-gray-600'}"
					>
						Funil
					</button>
					<button
						role="tab"
						aria-selected={tab === 'integrations'}
						onclick={() => (tab = 'integrations')}
						class="rounded-md px-3 py-1 {tab === 'integrations'
							? 'bg-white shadow-sm'
							: 'text-gray-600'}"
					>
						Integrações
					</button>
				</div>

				{#if problemCount > 0 && form.status !== 'closed'}
					<button
						onclick={showFirstProblem}
						class="rounded-lg px-2 py-1.5 text-sm text-red-700 hover:bg-red-50"
					>
						{problemCount}
						{problemCount === 1 ? 'problema' : 'problemas'}
					</button>
				{/if}

				<button
					onclick={duplicateThisForm}
					disabled={publishing}
					class="rounded-lg px-2 py-1.5 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50"
				>
					Duplicar
				</button>

				{#if form.status === 'draft'}
					<button onclick={() => setStatus('publish')} disabled={publishing} class={primaryButton}>
						Publicar
					</button>
				{:else if form.status === 'published'}
					{#if pendingChanges}
						<button
							onclick={() => setStatus('publish')}
							disabled={publishing}
							class={primaryButton}
						>
							Publicar alterações
						</button>
					{/if}
					<button
						onclick={() => setStatus('close')}
						disabled={publishing}
						class="rounded-lg border border-amber-300 px-3 py-1.5 text-sm text-amber-800 hover:bg-amber-50 disabled:opacity-50"
					>
						Encerrar
					</button>
				{:else}
					<button onclick={() => setStatus('publish')} disabled={publishing} class={primaryButton}>
						{pendingChanges ? 'Reabrir com alterações' : 'Reabrir'}
					</button>
				{/if}
			</div>
		</div>
	</div>

	<main class="mx-auto max-w-6xl px-4 py-6">
		{#if form.status === 'published'}
			<div
				class="mb-4 flex flex-wrap items-center gap-2 rounded-lg border border-green-200 bg-green-50 px-3 py-2 text-sm"
			>
				<span class="font-medium text-green-800">Link público:</span>
				<a
					href={resolve('/f/[id]', { id: form.id })}
					target="_blank"
					rel="noopener"
					class="min-w-0 truncate text-green-900 underline"
				>
					{publicUrl}
				</a>
				<button
					onclick={() => copyText(publicUrl, 'Link copiado.')}
					class="ml-auto rounded-md border border-green-300 bg-white px-2 py-0.5 text-green-800 hover:bg-green-100"
				>
					Copiar
				</button>
			</div>
		{/if}

		{#if pendingChanges && (tab === 'edit' || tab === 'preview')}
			<p class="mb-4 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800">
				Quem responde ainda vê a versão {form.published_version}.
				{form.status === 'published' ? 'Publique' : 'Reabra'} para aplicar as alterações; as respostas
				já recebidas continuam ligadas à versão que foi respondida.
			</p>
		{/if}

		{#if tab === 'integrations'}
			<IntegrationsTab formId={form.id} fields={cleanFields} />
		{:else if tab === 'responses'}
			<ResponsesTab {form} />
		{:else if tab === 'funnel'}
			<FunnelTab {form} />
		{:else}
			<!-- Small screens switch between editor and preview; wide screens show both. -->
			<div class="mb-4 flex rounded-lg bg-gray-100 p-0.5 text-sm lg:hidden" role="tablist">
				<button
					role="tab"
					aria-selected={tab === 'edit'}
					onclick={() => (tab = 'edit')}
					class="flex-1 rounded-md px-3 py-1 {tab === 'edit'
						? 'bg-white shadow-sm'
						: 'text-gray-600'}"
				>
					Perguntas
				</button>
				<button
					role="tab"
					aria-selected={tab === 'preview'}
					onclick={() => (tab = 'preview')}
					class="flex-1 rounded-md px-3 py-1 {tab === 'preview'
						? 'bg-white shadow-sm'
						: 'text-gray-600'}"
				>
					Pré-visualizar
				</button>
			</div>

			<div
				class="gap-6 {section === 'map'
					? ''
					: 'lg:grid lg:grid-cols-[minmax(0,1fr)_minmax(0,26rem)]'}"
			>
				<div class="space-y-3 {tab === 'preview' ? 'hidden lg:block' : ''}">
					<div class="flex rounded-lg bg-gray-100 p-0.5 text-sm" role="tablist">
						<button
							role="tab"
							aria-selected={section === 'questions'}
							onclick={() => (section = 'questions')}
							class="flex-1 rounded-md px-3 py-1 {section === 'questions'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Perguntas
						</button>
						<button
							role="tab"
							aria-selected={section === 'design'}
							onclick={() => (section = 'design')}
							class="flex-1 rounded-md px-3 py-1 {section === 'design'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Aparência{#if designProblemCount}<span class="ml-1 text-red-600">
									({designProblemCount})
								</span>{/if}
						</button>
						<button
							role="tab"
							aria-selected={section === 'map'}
							onclick={() => (section = 'map')}
							class="flex-1 rounded-md px-3 py-1 {section === 'map'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Mapa
						</button>
					</div>

					{#if section === 'map'}
						<FlowMap
							fields={cleanFields}
							ending={previewForm.ending}
							endings={previewForm.endings ?? []}
							welcomeEnabled={!!welcome.enabled}
							welcomeTitle={welcome.title}
							onePerScreen={settings.layout === 'one_per_screen'}
							onopen={(id: string) => void openFlowNode(id)}
						/>
					{:else if section === 'design'}
						<ThemeEditor bind:theme problems={themeProblems} />
						<WelcomeEditor
							bind:welcome
							problems={welcomeProblems}
							onpreview={() => (previewScreen = 'welcome')}
						/>
						<SettingsEditor bind:settings problems={settingsProblems} />
					{:else}
						<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
							<input
								type="text"
								bind:value={title}
								maxlength="200"
								placeholder="Título do formulário"
								class="w-full border-0 border-b border-transparent px-0 text-xl font-semibold focus:border-brand-500 focus:ring-0"
								aria-label="Título do formulário"
							/>
							<textarea
								bind:value={description}
								maxlength="2000"
								rows="2"
								placeholder="Descrição (opcional)"
								class="mt-2 w-full resize-y rounded-lg border-gray-200 text-sm focus:border-brand-500 focus:ring-brand-500"
								aria-label="Descrição do formulário"></textarea>
							{#each formProblems as p, i (i)}
								<p class="mt-1 text-sm text-red-600">{p}</p>
							{/each}
						</div>

						{#if fields.length === 0}
							<p
								class="rounded-xl border border-dashed border-gray-300 p-6 text-center text-gray-500"
							>
								Comece escolhendo o tipo da primeira pergunta abaixo.
							</p>
						{/if}

						{#if implicitFirstPage}
							<p class="px-1 text-xs font-semibold tracking-wide text-brand-800 uppercase">
								Etapa 1
							</p>
						{/if}

						{#each fields as field, i (field._key)}
							{#if isPage(field)}
								<PageEditor
									bind:field={fields[i]}
									pageNumber={numbers[i]}
									index={i}
									total={fields.length}
									candidates={candidatesFor(i)}
									errors={problems.byField.get(i)}
									expanded={expandedKey === field._key}
									conditionText={conditionSummary(field.condition, cleanFields)}
									ontoggle={() => (expandedKey = expandedKey === field._key ? null : field._key)}
									onlabelinput={() => onLabelInput(field)}
									onmove={(d: -1 | 1) => move(i, d)}
									onremove={() => void remove(i)}
								/>
							{:else}
								<FieldEditor
									bind:field={fields[i]}
									index={i}
									number={numbers[i]}
									total={fields.length}
									candidates={candidatesFor(i)}
									errors={problems.byField.get(i)}
									expanded={expandedKey === field._key}
									conditionText={conditionSummary(field.condition, cleanFields)}
									ontoggle={() => (expandedKey = expandedKey === field._key ? null : field._key)}
									onlabelinput={() => onLabelInput(field)}
									onidchange={(id: string) => onIdChange(field, id)}
									onmove={(d: -1 | 1) => move(i, d)}
									onduplicate={() => duplicate(i)}
									onremove={() => void remove(i)}
								/>
							{/if}
						{/each}

						<div class="rounded-xl border border-dashed border-gray-300 bg-white p-4">
							<div class="mb-2 flex items-center justify-between gap-2">
								<p class="text-sm font-medium text-gray-700">Adicionar pergunta</p>
								<button
									type="button"
									onclick={addPage}
									class="rounded-lg border border-brand-200 bg-brand-50 px-3 py-1 text-sm text-brand-800 hover:bg-brand-100"
									title="Divide o formulário em páginas com Próximo/Voltar"
								>
									+ Nova etapa
								</button>
							</div>
							<div class="flex flex-wrap gap-2">
								{#each FIELD_TYPES as t (t.type)}
									<button
										type="button"
										onclick={() => addField(t.type)}
										class="rounded-lg border border-gray-300 px-3 py-1.5 text-sm hover:border-brand-400 hover:bg-brand-50"
									>
										{t.label}
									</button>
								{/each}
							</div>
						</div>

						<EndingEditor
							bind:ending
							bind:endings
							fields={cleanFields}
							expanded={expandedKey === ENDING_KEY}
							errors={endingSplit.ending}
							{variantProblems}
							ontoggle={() => void toggleEnding()}
						/>
					{/if}
				</div>

				<aside class={section === 'map' ? 'hidden' : tab === 'edit' ? 'hidden lg:block' : ''}>
					<div class="lg:sticky lg:top-20 lg:max-h-[calc(100vh-6rem)] lg:overflow-y-auto">
						<p
							class="mb-2 hidden text-xs font-medium tracking-wide text-gray-400 uppercase lg:block"
						>
							Pré-visualização
						</p>
						<FormPreview form={previewForm} bind:screen={previewScreen} />
					</div>
				</aside>
			</div>
		{/if}
	</main>
{/if}
