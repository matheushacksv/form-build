<script lang="ts">
	import { currentUser } from '#lib/team.ts';
	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');

	import { confirmDialog, copyText, toast } from '#lib/feedback.svelte.ts';
	import { tick, untrack } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { ApiError, api } from '#lib/api.ts';
	import { duplicateForm } from '#lib/duplicate.ts';
	import BlockCard from '#lib/components/builder/BlockCard.svelte';
	import FieldEditor from '#lib/components/builder/FieldEditor.svelte';
	import FieldPalette from '#lib/components/builder/FieldPalette.svelte';
	import FormPreview from '#lib/components/builder/FormPreview.svelte';
	import PageEditor from '#lib/components/builder/PageEditor.svelte';
	import EndingEditor from '#lib/components/builder/EndingEditor.svelte';
	import ConditionEditor from '#lib/components/builder/ConditionEditor.svelte';
	import EndingFields from '#lib/components/builder/EndingFields.svelte';
	import FlowPanel from '#lib/components/builder/FlowPanel.svelte';
	import FlowMap from '#lib/components/builder/FlowMap.svelte';
	import FunnelTab from '#lib/components/builder/FunnelTab.svelte';
	import ExperimentTab from '#lib/components/builder/ExperimentTab.svelte';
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
		endingCandidates,
		splitEndingProblems,
		variantEndingErrors,
		type Ending,
		type EndingVariant
	} from '#lib/ending.ts';
	import { calcFields } from '#lib/calc.ts';
	import {
		canCreatePaths,
		createPathsForQuestion,
		deletePage,
		endPathHere,
		existingPathValues,
		insertPage,
		movePage,
		pageRanges,
		pageUsage,
		splitPath,
		stripCalc,
		type FlowPoint
	} from '#lib/flow-edit.ts';
	import { WELCOME_NODE, endingNodeId, pageNodeId } from '#lib/flow.ts';
	import {
		STATUS_LABEL,
		cleanField,
		conditionSummary,
		fieldTitle,
		groupFieldErrors,
		isChoice,
		isPage,
		isQuestion,
		newOption,
		slugify,
		toEditorField,
		uniqueId,
		type EditorField,
		type FieldType,
		type Field,
		type Form
	} from '#lib/forms.ts';
	import { isBlock, newBlock, type BlockKind } from '#lib/blocks.ts';

	type FieldPreset = Pick<Field, 'display' | 'min' | 'max' | 'step'>;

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
	// Map (default, editable flow), list of questions, or design (theme, welcome, navigation).
	type View = 'map' | 'list' | 'design';
	const VIEW_KEY = 'form-builder:view';
	function loadView(): View {
		try {
			const v = localStorage.getItem(VIEW_KEY);
			if (v === 'map' || v === 'list' || v === 'design') return v;
		} catch {
			// no storage (private mode): use the default
		}
		return 'map';
	}
	let view = $state<View>(loadView());
	function setView(next: View) {
		view = next;
		panel = null;
		try {
			localStorage.setItem(VIEW_KEY, next);
		} catch {
			// not remembered
		}
	}
	// Side panel of the map: the thing being edited.
	type Panel =
		| { kind: 'welcome' }
		| { kind: 'page'; key: string }
		| { kind: 'ending'; index: number }
		| { kind: 'preview' };
	let panel = $state<Panel | null>(null);
	// Open card: a field's _key, ENDING_KEY for the confirmation screen, or null.
	const ENDING_KEY = 'ending';

	let loadError = $state('');
	let saveState = $state<'idle' | 'saving' | 'saved' | 'error'>('idle');
	let publishing = $state(false);
	let tab = $state<'edit' | 'preview' | 'responses' | 'funnel' | 'experiment' | 'integrations'>(
		'edit'
	);
	// Hidden form that holds version B of a test: edited here, never published on its own.
	let isVariant = $derived(!!form?.variant_of);
	// Settings kept per form (booking, integrations) belong to the form under test.
	let settingsId = $derived(form?.variant_of ?? form?.id ?? '');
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
		return fields.map((f) => (isPage(f) ? ++pg : f.type === 'hidden' || isBlock(f) ? q : ++q));
	});
	/** Questions before index i: the only valid condition targets for item i. */
	const candidatesFor = (i: number) => cleanFields.slice(0, i).filter(isQuestion);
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
		// Going from a form to its version B (or back) reuses this page: start clean.
		untrack(() => {
			form = null;
			loadError = '';
			panel = null;
			expandedKey = null;
			previewScreen = 'form';
			// ?tab=teste opens the A/B test tab (the way back from editing version B).
			tab = page.url.searchParams.get('tab') === 'teste' ? 'experiment' : 'edit';
		});
		api<Form>(`/forms/${id}`)
			.then((f) => {
				if (page.params.id === id) applyForm(f);
			})
			.catch((err: unknown) => {
				loadError =
					err instanceof ApiError && err.status === 404
						? 'Formulário não encontrado.'
						: 'Não foi possível carregar o formulário.';
			});
	});

	/** After a test ended with version B: load the new content so the old copy is never saved over it. */
	async function reloadAfterTest(replaced: boolean) {
		if (!replaced || !form) return;
		try {
			applyForm(await api<Form>(`/forms/${form.id}`));
		} catch {
			toast.error('O teste terminou, mas não foi possível recarregar. Atualize a página.');
		}
	}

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
		for (const v of endings) {
			for (const r of v.condition?.rules ?? []) if (r.field === prev) r.field = nextId;
		}
		for (const f of fields) {
			const calc = f.block?.calc;
			if (!calc) continue;
			if (calc.field === prev) calc.field = nextId;
			for (const s of calc.steps ?? []) if (s.field === prev) s.field = nextId;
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

	/** Opens the node clicked on the flow map in the side panel. */
	function openFlowNode(nodeId: string) {
		if (nodeId === WELCOME_NODE) panel = { kind: 'welcome' };
		else if (nodeId.startsWith('ending:')) {
			const n = nodeId.slice('ending:'.length);
			panel = { kind: 'ending', index: n === 'default' ? -1 : Number(n) };
		} else {
			// The implicit first page has no marker (key '').
			const id = nodeId.slice('page:'.length);
			panel = { kind: 'page', key: fields.find((f) => isPage(f) && f.id === id)?._key ?? '' };
			// A page with a single question opens with it ready to edit.
			const range = pageRanges(fields).find((r) => r.key === id);
			const questions = range ? fields.slice(range.start, range.end).filter((f) => !isPage(f)) : [];
			if (questions.length === 1) expandedKey = questions[0]._key;
		}
	}

	function closePanel() {
		panel = null;
	}

	function addField(
		type: FieldType,
		preset?: Pick<Field, 'display' | 'min' | 'max' | 'step'>,
		at = fields.length
	) {
		const label = 'Nova pergunta';
		const field = toEditorField(
			{
				id: uniqueId(slugify(label), takenIds()),
				type,
				label,
				required: false,
				...(isChoice(type) ? { options: [newOption(1), newOption(2)] } : {}),
				...(preset ?? {})
			},
			true
		);
		fields.splice(at, 0, field);
		void expand(field._key);
	}

	function addBlock(kind: BlockKind, at = fields.length) {
		const field = toEditorField({
			id: uniqueId(`bloco_${kind}`, takenIds()),
			type: 'block',
			label: '',
			required: false,
			block: newBlock(kind)
		});
		if (kind === 'calculator' && field.block) {
			// Preselect the closest earlier number question.
			const near = fields.slice(0, at).findLast((f) => f.type === 'number');
			if (near) field.block.calc = { field: near.id };
		}
		fields.splice(at, 0, field);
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
		if (!isBlock(src)) copy.label = `${src.label} (cópia)`;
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
		const calcUsers = fields.filter((f) => f.block?.calc && calcFields(f.block.calc).includes(id));
		const n = dependents.length;
		const ok = await confirmDialog({
			title: `Excluir "${fieldTitle(fields[i]) || (isBlock(fields[i]) ? 'conteúdo' : 'pergunta sem título')}"?`,
			message:
				[
					n
						? `${n} ${n === 1 ? 'pergunta usa' : 'perguntas usam'} ${isBlock(fields[i]) ? 'este conteúdo' : 'esta pergunta'} em condições; essas regras também serão removidas.`
						: '',
					calcUsers.length
						? `${calcUsers.length === 1 ? 'Uma calculadora usa' : `${calcUsers.length} calculadoras usam`} esta pergunta; as contas que dependem dela serão removidas.`
						: ''
				]
					.filter(Boolean)
					.join(' ') || undefined,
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
		for (const f of calcUsers) {
			if (f.block) f.block.calc = stripCalc(f.block.calc, new Set([id]));
		}
		fields.splice(i, 1);
	}

	// ---------- map edits ----------

	let panelInfo = $derived.by(() => {
		const p = panel;
		if (!p) return null;
		if (p.kind === 'welcome')
			return {
				id: 'welcome',
				title: 'Boas-vindas',
				subtitle: 'Primeira tela, antes das perguntas'
			};
		if (p.kind === 'preview') return { id: 'preview', title: 'Pré-visualização', subtitle: '' };
		if (p.kind === 'ending') {
			if (p.index < 0)
				return {
					id: 'ending:default',
					title: 'Tela final padrão',
					subtitle: 'Para quem não combina com nenhuma condição'
				};
			const v = endings[p.index];
			if (!v) return null;
			return {
				id: `ending:${p.index}`,
				title: 'Tela final condicional',
				subtitle: conditionSummary(v.condition, cleanFields)
			};
		}
		const ranges = pageRanges(fields);
		const i = ranges.findIndex((r) => (p.key === '' ? !r.marker : r.marker?._key === p.key));
		if (i < 0) return null;
		return {
			id: `page:${p.key}`,
			title: `Etapa ${i + 1}`,
			subtitle: ranges[i].marker?.label ?? ''
		};
	});
	/** Map node of the open panel, to highlight it. */
	let panelNode = $derived.by(() => {
		const p = panel;
		if (!p || !panelInfo) return null;
		if (p.kind === 'welcome') return WELCOME_NODE;
		if (p.kind === 'ending') return endingNodeId(p.index);
		if (p.kind === 'page')
			return pageNodeId(fields.find((f) => f._key === p.key && isPage(f))?.id ?? '');
		return null;
	});

	/** Plain copy of the fields for the pure edit operations. */
	const snapFields = () => $state.snapshot(fields);
	const snapEndings = () => $state.snapshot(endings);
	/** Keeps editor fields as they are and wraps the ones the operations created. */
	const adopt = (list: Field[]): EditorField[] =>
		list.map((f) => ('_key' in f ? (f as EditorField) : toEditorField(f, true)));

	async function showNode(nodeId: string) {
		await tick();
		const el = document.getElementById(`node-${nodeId}`);
		el?.scrollIntoView({ block: 'nearest', inline: 'center', behavior: 'smooth' });
		return el;
	}

	function addStage(point: FlowPoint) {
		const r = insertPage(snapFields(), point);
		fields = adopt(r.fields);
		const marker = fields.find((f) => f.id === r.pageKey);
		panel = { kind: 'page', key: marker?._key ?? '' };
		expandedKey = fields.find((f) => f.id === r.questionId)?._key ?? null;
		toast.success('Etapa adicionada.');
		void showNode(pageNodeId(r.pageKey));
	}

	async function splitStage(point: FlowPoint, questionId: string, values: string[]) {
		const r = splitPath(snapFields(), point, questionId, values);
		if (!r.ok) {
			toast.error(r.error);
			return;
		}
		fields = adopt(r.fields);
		toast.success(r.pageKeys.length === 1 ? 'Caminho criado.' : 'Caminhos criados.');
		(await showNode(pageNodeId(r.pageKeys[0])))?.focus({ preventScroll: true });
	}

	/** "Criar um caminho para cada opção" on a question (list or map panel). */
	function createPathsFor(questionId: string, values: string[], withEndings: boolean) {
		const r = createPathsForQuestion(snapFields(), snapEndings(), questionId, values, withEndings);
		if (!r.ok) {
			toast.error(r.error);
			return;
		}
		fields = adopt(r.fields);
		endings = r.endings;
		toast.success(
			'Caminhos criados.',
			view === 'list'
				? {
						label: 'Ver no mapa',
						run: () => {
							setView('map');
							void showNode(pageNodeId(r.pageKeys[0]));
						}
					}
				: undefined
		);
		if (view === 'map') void showNode(pageNodeId(r.pageKeys[0]));
	}
	/** Option values of a question that already have a path (only worked out for the open card). */
	const pathsDoneFor = (f: EditorField) =>
		expandedKey === f._key && canCreatePaths(f) ? existingPathValues(snapFields(), f.id) : [];

	async function endStage(point: FlowPoint) {
		// At the end of the flow, "the end" is the default confirmation screen.
		if (!point.condition) return openFlowNode(endingNodeId(-1));
		const r = endPathHere(snapFields(), snapEndings(), point);
		if (!r.ok) {
			await confirmDialog({
				title: 'Não foi possível encerrar aqui',
				message: r.error,
				confirmLabel: 'Entendi',
				cancelLabel: 'Fechar'
			});
			return;
		}
		if (r.changedPages.length) {
			const who = conditionSummary(point.condition, cleanFields);
			const ok = await confirmDialog({
				title: 'Encerrar este caminho aqui?',
				message: `Quem estiver em "${who}" termina aqui e não vê as etapas seguintes (${r.changedPages.join(', ')}). Para isso, essas etapas passam a ter uma condição que exclui esse caminho.`,
				confirmLabel: 'Encerrar aqui'
			});
			if (!ok) return;
		}
		fields = adopt(r.fields);
		endings = r.endings;
		panel = { kind: 'ending', index: 0 };
		toast.success('Tela final criada para este caminho.');
	}

	function moveStage(key: string, dir: -1 | 1) {
		const before = snapFields();
		const after = movePage(before, key, dir, snapEndings());
		if (after === before) return;
		fields = adopt(after);
		if (panel?.kind === 'page' && panel.key === '') panel = null;
		toast.success(dir === -1 ? 'Etapa movida para cima.' : 'Etapa movida para baixo.');
		if (key) void showNode(pageNodeId(key));
	}

	async function deleteStage(key: string) {
		const ranges = pageRanges(fields);
		const range = ranges.find((r) => r.key === key);
		if (!range) return;
		const questions = fields.slice(range.start, range.end).filter((f) => !isPage(f)).length;
		const name = range.marker?.label.trim() || `Etapa ${ranges.indexOf(range) + 1}`;
		const usage = pageUsage(snapFields(), snapEndings(), key);
		const used = usage.fields + usage.endings;
		const lines = [
			questions
				? `${questions === 1 ? 'A pergunta desta etapa também será excluída' : `As ${questions} perguntas desta etapa também serão excluídas`}.`
				: '',
			used
				? 'Há condições (de etapas, perguntas ou telas finais) que usam respostas desta etapa; essas regras também serão removidas.'
				: ''
		].filter(Boolean);
		const ok = await confirmDialog({
			title: `Excluir "${name}"?`,
			message: lines.join(' ') || undefined,
			confirmLabel: 'Excluir etapa',
			danger: true
		});
		if (!ok) return;
		const r = deletePage(snapFields(), snapEndings(), key);
		fields = adopt(r.fields);
		endings = r.endings;
		panel = null;
		toast.success('Etapa excluída.');
	}

	/** Moves a question inside its page (between `lo` and `hi` in the flat list). */
	function moveInPage(i: number, delta: -1 | 1, lo: number, hi: number) {
		const j = i + delta;
		if (j < lo || j >= hi) return;
		move(i, delta);
	}

	async function removeVariant(i: number) {
		const ok = await confirmDialog({
			title: 'Remover esta tela final?',
			message: 'Quem chegava a ela passa a ver a tela padrão.',
			confirmLabel: 'Remover',
			danger: true
		});
		if (!ok) return;
		endings.splice(i, 1);
		panel = null;
		toast.success('Tela final removida.');
	}

	function showFirstProblem() {
		const first = [...problems.byField.keys()].sort((a, b) => a - b)[0];
		tab = 'edit';
		if (view === 'map') {
			if (first !== undefined && fields[first]) openFieldOnMap(first);
			else if (endingSplit.ending.length) openFlowNode(endingNodeId(-1));
			else if (variantProblems.length)
				openFlowNode(endingNodeId(Number(/^endings\[(\d+)\]/.exec(variantProblems[0])?.[1] ?? 0)));
			else if (welcomeProblems.length) openFlowNode(WELCOME_NODE);
			else if (designProblemCount) setView('design');
			return;
		}
		if (first !== undefined && fields[first]) {
			view = 'list';
			void expand(fields[first]._key);
		} else if (endingSplit.ending.length || variantProblems.length) {
			view = 'list';
			void toggleEnding(true);
		} else if (designProblemCount) view = 'design';
	}

	/** Opens the page panel that holds field `i` and expands the field. */
	function openFieldOnMap(i: number) {
		const range = pageRanges(fields).find((r) => i >= r.start && i < r.end);
		panel = { kind: 'page', key: range?.marker?._key ?? '' };
		if (!isPage(fields[i])) void expand(fields[i]._key);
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
			else if (err instanceof ApiError && err.message === 'experiment_running')
				toast.error('Há um teste A/B rodando. Encerre o teste para publicar mudanças.');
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

			<div class="flex max-w-full flex-wrap items-center gap-2">
				<div
					class="mr-2 flex max-w-full overflow-x-auto rounded-lg bg-gray-100 p-0.5 text-sm whitespace-nowrap"
					role="tablist"
				>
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
					{#if !isVariant}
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
							class="rounded-md px-3 py-1 {tab === 'funnel'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Funil
						</button>
						<button
							role="tab"
							aria-selected={tab === 'experiment'}
							onclick={() => (tab = 'experiment')}
							class="rounded-md px-3 py-1 {tab === 'experiment'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Teste A/B
						</button>
						{#if admin}<button
								role="tab"
								aria-selected={tab === 'integrations'}
								onclick={() => (tab = 'integrations')}
								class="rounded-md px-3 py-1 {tab === 'integrations'
									? 'bg-white shadow-sm'
									: 'text-gray-600'}"
							>
								Integrações
							</button>{/if}
					{/if}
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

				{#if !isVariant}
					<button
						onclick={duplicateThisForm}
						disabled={publishing}
						class="rounded-lg px-2 py-1.5 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50"
					>
						Duplicar
					</button>

					{#if form.status === 'draft'}
						<button
							onclick={() => setStatus('publish')}
							disabled={publishing}
							class={primaryButton}
						>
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
						<button
							onclick={() => setStatus('publish')}
							disabled={publishing}
							class={primaryButton}
						>
							{pendingChanges ? 'Reabrir com alterações' : 'Reabrir'}
						</button>
					{/if}
				{/if}
			</div>
		</div>
	</div>

	<main class="mx-auto max-w-6xl px-4 py-6">
		{#if isVariant}
			<div
				class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
			>
				<span class="font-medium">Você está editando a versão B de um teste.</span>
				<!-- eslint-disable svelte/no-navigation-without-resolve -- resolve() plus a query -->
				<a
					href={`${resolve('/(app)/forms/[id]', { id: form.variant_of ?? '' })}?tab=teste`}
					class="font-medium underline"
				>
					Voltar ao teste
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			</div>
		{:else if form.status === 'published'}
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

		{#if admin && tab === 'integrations' && !isVariant}
			<IntegrationsTab formId={settingsId} fields={cleanFields} />
		{:else if tab === 'experiment' && !isVariant}
			<ExperimentTab
				{form}
				beforeFinish={async () => !dirty || (await save())}
				onfinished={reloadAfterTest}
			/>
		{:else if tab === 'responses' && !isVariant}
			<ResponsesTab {form} />
		{:else if tab === 'funnel' && !isVariant}
			<FunnelTab {form} />
		{:else}
			<!-- Small screens switch between editor and preview (map view has its own preview button). -->
			{#if view !== 'map'}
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
			{/if}

			{#snippet titleCard()}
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
			{/snippet}

			{#snippet panelBody()}
				{#if panel?.kind === 'welcome'}
					<WelcomeEditor
						bind:welcome
						problems={welcomeProblems}
						onpreview={() => (previewScreen = 'welcome')}
					/>
				{:else if panel?.kind === 'preview'}
					<FormPreview form={previewForm} bind:screen={previewScreen} />
				{:else if panel?.kind === 'ending'}
					{@const idx = panel.index}
					{#if idx < 0}
						<div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
							<EndingFields
								bind:ending
								fields={cleanFields}
								formId={settingsId}
								scoring={settings.scoring}
								errors={endingSplit.ending}
							/>
						</div>
					{:else if endings[idx]}
						<div class="space-y-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
							<ConditionEditor
								bind:condition={endings[idx].condition}
								candidates={endingCandidates(
									cleanFields,
									!!settings.scoring,
									endings[idx].condition
								)}
								label="Mostrar esta tela quando…"
							/>
							<EndingFields
								bind:ending={endings[idx].ending}
								fields={cleanFields}
								formId={settingsId}
								scoring={settings.scoring}
								errors={variantEndingErrors(variantProblems, idx)}
							/>
							<div class="flex justify-end border-t border-gray-100 pt-3">
								<button
									type="button"
									class="rounded px-2 py-1 text-sm text-red-600 hover:bg-red-50"
									onclick={() => void removeVariant(idx)}
								>
									Remover esta tela final
								</button>
							</div>
						</div>
					{/if}
				{:else if panel?.kind === 'page'}
					{@const pageKey = panel.key}
					{@const ranges = pageRanges(fields)}
					{@const ri = ranges.findIndex((r) =>
						pageKey === '' ? !r.marker : r.marker?._key === pageKey
					)}
					{#if ri >= 0}
						{@const range = ranges[ri]}
						{@const first = range.marker ? range.start + 1 : range.start}
						{@const idxs = Array.from({ length: range.end - first }, (_, k) => first + k)}
						{#if range.marker}
							<PageEditor
								embedded
								bind:field={fields[range.start]}
								pageNumber={ri + 1}
								index={range.start}
								total={fields.length}
								candidates={candidatesFor(range.start)}
								errors={problems.byField.get(range.start)}
								expanded={true}
								conditionText={conditionSummary(fields[range.start].condition, cleanFields)}
								ontoggle={() => {}}
								onlabelinput={() => onLabelInput(fields[range.start])}
								onmove={() => {}}
								onremove={() => void deleteStage(range.key)}
							/>
						{:else}
							<div
								class="flex items-center justify-between gap-2 rounded-xl border-2 border-brand-200 bg-brand-50/60 p-3"
							>
								<p class="text-sm text-gray-700">Primeira etapa: todos passam por ela.</p>
								<button
									type="button"
									class="rounded px-2 py-1 text-sm text-red-600 hover:bg-red-50"
									onclick={() => void deleteStage(range.key)}
								>
									Excluir etapa
								</button>
							</div>
						{/if}

						<h3 class="px-1 text-xs font-semibold tracking-wide text-gray-500 uppercase">
							Perguntas e conteúdos desta etapa
						</h3>
						{#if idxs.length === 0}
							<p
								class="rounded-xl border border-dashed border-gray-300 p-4 text-center text-sm text-gray-500"
							>
								Esta etapa ainda não tem perguntas ou conteúdos. Escolha abaixo.
							</p>
						{/if}
						{#each idxs as gi, k (fields[gi]._key)}
							{#if isBlock(fields[gi])}
								<BlockCard
									bind:field={fields[gi]}
									index={k}
									total={idxs.length}
									candidates={candidatesFor(gi)}
									errors={problems.byField.get(gi)}
									expanded={expandedKey === fields[gi]._key}
									conditionText={conditionSummary(fields[gi].condition, cleanFields)}
									ontoggle={() =>
										(expandedKey = expandedKey === fields[gi]._key ? null : fields[gi]._key)}
									onmove={(d: -1 | 1) => moveInPage(gi, d, first, range.end)}
									onduplicate={() => duplicate(gi)}
									onremove={() => void remove(gi)}
								/>
							{:else}
								<FieldEditor
									bind:field={fields[gi]}
									index={k}
									number={numbers[gi]}
									total={idxs.length}
									candidates={candidatesFor(gi)}
									errors={problems.byField.get(gi)}
									expanded={expandedKey === fields[gi]._key}
									conditionText={conditionSummary(fields[gi].condition, cleanFields)}
									scoring={!!settings.scoring}
									ontoggle={() =>
										(expandedKey = expandedKey === fields[gi]._key ? null : fields[gi]._key)}
									onlabelinput={() => onLabelInput(fields[gi])}
									onidchange={(id: string) => onIdChange(fields[gi], id)}
									onmove={(d: -1 | 1) => moveInPage(gi, d, first, range.end)}
									pathsDone={pathsDoneFor(fields[gi])}
									oncreatepaths={(v: string[], e: boolean) => createPathsFor(fields[gi].id, v, e)}
									onduplicate={() => duplicate(gi)}
									onremove={() => void remove(gi)}
								/>
							{/if}
						{/each}
						<div class="rounded-xl border border-dashed border-gray-300 bg-white p-3">
							<p class="mb-2 text-sm font-medium text-gray-700">Adicionar nesta etapa</p>
							<FieldPalette
								onfield={(t: FieldType, preset?: FieldPreset) => addField(t, preset, range.end)}
								onblock={(k: BlockKind) => addBlock(k, range.end)}
							/>
						</div>
					{/if}
				{/if}
			{/snippet}

			<div
				class="gap-6 {view === 'map'
					? panel
						? 'lg:grid lg:grid-cols-[minmax(0,1fr)_26rem]'
						: ''
					: 'lg:grid lg:grid-cols-[minmax(0,1fr)_minmax(0,26rem)]'}"
			>
				<div
					class="min-w-0 space-y-3 {tab === 'preview' && view !== 'map' ? 'hidden lg:block' : ''}"
				>
					<div class="flex rounded-lg bg-gray-100 p-0.5 text-sm" role="tablist">
						<button
							role="tab"
							aria-selected={view === 'map'}
							onclick={() => setView('map')}
							class="flex-1 rounded-md px-3 py-1 {view === 'map'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Mapa
						</button>
						<button
							role="tab"
							aria-selected={view === 'list'}
							onclick={() => setView('list')}
							class="flex-1 rounded-md px-3 py-1 {view === 'list'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Lista
						</button>
						<button
							role="tab"
							aria-selected={view === 'design'}
							onclick={() => setView('design')}
							class="flex-1 rounded-md px-3 py-1 {view === 'design'
								? 'bg-white shadow-sm'
								: 'text-gray-600'}"
						>
							Aparência{#if designProblemCount}<span class="ml-1 text-red-600">
									({designProblemCount})
								</span>{/if}
						</button>
					</div>

					{#if view === 'map'}
						{@render titleCard()}
						<FlowMap
							fields={cleanFields}
							ending={previewForm.ending}
							endings={previewForm.endings ?? []}
							welcomeEnabled={!!welcome.enabled}
							welcomeTitle={welcome.title}
							onePerScreen={settings.layout === 'one_per_screen'}
							scoring={settings.scoring}
							selected={panelNode}
							onopen={openFlowNode}
							onaddpage={(point: FlowPoint) => addStage(point)}
							onsplit={(point: FlowPoint, q: string, values: string[]) =>
								void splitStage(point, q, values)}
							onend={(point: FlowPoint) => void endStage(point)}
							onmove={(key: string, dir: -1 | 1) => moveStage(key, dir)}
							ondelete={(key: string) => void deleteStage(key)}
							onpreview={() => {
								previewScreen = 'form';
								panel = { kind: 'preview' };
							}}
						/>
					{:else if view === 'design'}
						<ThemeEditor bind:theme problems={themeProblems} />
						<WelcomeEditor
							bind:welcome
							problems={welcomeProblems}
							onpreview={() => (previewScreen = 'welcome')}
						/>
						<SettingsEditor bind:settings fields={cleanFields} problems={settingsProblems} />
					{:else}
						{@render titleCard()}

						{#if fields.length === 0}
							<p
								class="rounded-xl border border-dashed border-gray-300 p-6 text-center text-gray-500"
							>
								Comece escolhendo abaixo a primeira pergunta ou conteúdo.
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
							{:else if isBlock(field)}
								<BlockCard
									bind:field={fields[i]}
									index={i}
									total={fields.length}
									candidates={candidatesFor(i)}
									errors={problems.byField.get(i)}
									expanded={expandedKey === field._key}
									conditionText={conditionSummary(field.condition, cleanFields)}
									ontoggle={() => (expandedKey = expandedKey === field._key ? null : field._key)}
									onmove={(d: -1 | 1) => move(i, d)}
									onduplicate={() => duplicate(i)}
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
									scoring={!!settings.scoring}
									ontoggle={() => (expandedKey = expandedKey === field._key ? null : field._key)}
									onlabelinput={() => onLabelInput(field)}
									onidchange={(id: string) => onIdChange(field, id)}
									onmove={(d: -1 | 1) => move(i, d)}
									pathsDone={pathsDoneFor(fields[i])}
									oncreatepaths={(v: string[], e: boolean) => createPathsFor(fields[i].id, v, e)}
									onduplicate={() => duplicate(i)}
									onremove={() => void remove(i)}
								/>
							{/if}
						{/each}

						<div class="rounded-xl border border-dashed border-gray-300 bg-white p-4">
							<div class="mb-2 flex items-center justify-between gap-2">
								<p class="text-sm font-medium text-gray-700">Adicionar</p>
								<button
									type="button"
									onclick={addPage}
									class="rounded-lg border border-brand-200 bg-brand-50 px-3 py-1 text-sm text-brand-800 hover:bg-brand-100"
									title="Divide o formulário em páginas com Próximo/Voltar"
								>
									+ Nova etapa
								</button>
							</div>
							<FieldPalette
								onfield={(t: FieldType, preset?: FieldPreset) => addField(t, preset)}
								onblock={(k: BlockKind) => addBlock(k)}
							/>
						</div>

						<EndingEditor
							bind:ending
							bind:endings
							fields={cleanFields}
							formId={settingsId}
							scoring={settings.scoring}
							expanded={expandedKey === ENDING_KEY}
							errors={endingSplit.ending}
							{variantProblems}
							ontoggle={() => void toggleEnding()}
						/>
					{/if}
				</div>

				{#if view === 'map'}
					{#if panelInfo}
						{#key panelInfo.id}
							<FlowPanel
								title={panelInfo.title}
								subtitle={panelInfo.subtitle}
								focusField={panel?.kind !== 'preview'}
								onclose={closePanel}
							>
								{@render panelBody()}
							</FlowPanel>
						{/key}
					{/if}
				{:else}
					<aside class={tab === 'edit' ? 'hidden lg:block' : ''}>
						<div class="lg:sticky lg:top-20 lg:max-h-[calc(100vh-6rem)] lg:overflow-y-auto">
							<p
								class="mb-2 hidden text-xs font-medium tracking-wide text-gray-400 uppercase lg:block"
							>
								Pré-visualização
							</p>
							<FormPreview form={previewForm} bind:screen={previewScreen} />
						</div>
					</aside>
				{/if}
			</div>
		{/if}
	</main>
{/if}
