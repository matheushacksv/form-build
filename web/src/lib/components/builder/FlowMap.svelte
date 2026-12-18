<script lang="ts">
	import type { Answer } from '#lib/conditions.ts';
	import type { Ending, EndingVariant } from '#lib/ending.ts';
	import { canMovePage, type FlowPoint } from '#lib/flow-edit.ts';
	import {
		WELCOME_NODE,
		buildFlow,
		conditionFields,
		flowWarnings,
		simulate,
		type FlowEnding,
		type FlowPage,
		type FlowRow
	} from '#lib/flow.ts';
	import type { Condition, Field } from '#lib/forms.ts';
	import type { Scoring } from '#lib/score.ts';
	import AddMenu from './AddMenu.svelte';
	import MenuPopover from './MenuPopover.svelte';

	let {
		fields,
		ending,
		endings,
		welcomeEnabled,
		welcomeTitle = '',
		onePerScreen,
		scoring,
		selected = null,
		onopen,
		onaddpage,
		onsplit,
		onend,
		onmove,
		ondelete,
		onpreview
	}: {
		fields: Field[];
		ending: Ending;
		endings: EndingVariant[];
		welcomeEnabled: boolean;
		welcomeTitle?: string;
		onePerScreen: boolean;
		/** Set when the form gives points: the simulator then picks the ending by score too. */
		scoring?: Scoring;
		/** Node id of the open editor panel. */
		selected?: string | null;
		onopen: (nodeId: string) => void;
		onaddpage: (point: FlowPoint) => void;
		onsplit: (point: FlowPoint, questionId: string, values: string[]) => void;
		onend: (point: FlowPoint) => void;
		onmove: (key: string, dir: -1 | 1) => void;
		ondelete: (key: string) => void;
		onpreview: () => void;
	} = $props();

	type Col = {
		id: string;
		label: string;
		/** Full sentence, shown as tooltip when the label is shortened. */
		full?: string;
		dashed?: boolean;
		on: boolean;
		lane?: FlowPage[];
		ending?: FlowEnding;
		/** Conditional ending that closes this lane right under its pages. */
		ended?: FlowEnding;
	};

	let flow = $derived(buildFlow(fields, ending, endings));
	let warnings = $derived(flowWarnings(fields, ending, endings));
	let asked = $derived(conditionFields(fields, endings, scoring));

	// Wider than the screen (phones, big branches): start centered on the flow.
	let scroller = $state<HTMLElement>();
	$effect(() => {
		if (scroller) scroller.scrollLeft = (scroller.scrollWidth - scroller.clientWidth) / 2;
	});

	// ---------- simulator ----------
	let simOpen = $state(false);
	let answers = $state<Record<string, Answer>>({});
	let picked = $derived(Object.keys(answers).filter((k) => asked.some((f) => f.id === k)));
	let sim = $derived(
		simOpen && picked.length
			? simulate(
					fields,
					ending,
					endings,
					Object.fromEntries(picked.map((k) => [k, answers[k]])),
					scoring
				)
			: null
	);
	let reached = $derived(
		sim ? (sim.endingIndex < 0 ? flow.endings.at(-1) : flow.endings[sim.endingIndex]) : undefined
	);

	function setAnswer(id: string, v: Answer) {
		if (v === undefined || v === '' || (Array.isArray(v) && v.length === 0)) delete answers[id];
		else answers[id] = v;
	}
	const multi = (id: string): string[] => {
		const a = answers[id];
		return Array.isArray(a) ? a : [];
	};
	function toggleOption(id: string, value: string, on: boolean) {
		const cur = multi(id);
		setAnswer(id, on ? [...cur, value] : cur.filter((x) => x !== value));
	}

	// ---------- node state ----------
	const pageOn = (p: FlowPage) => !!sim?.pages.has(p.nodeId);
	// A branch is "on" for what follows when someone on a lane that continues (or the skip path) gets there.
	const rowOn = (r: FlowRow) =>
		r.kind === 'single'
			? pageOn(r.page)
			: r.lanes.some((l, i) => r.laneEndings[i] < 0 && l.some(pageOn)) ||
				(r.canSkip && !r.pages.some(pageOn));
	const dim = (on: boolean) => (sim && !on ? 'opacity-40' : '');
	const lineColor = (on: boolean) => (!sim ? 'bg-gray-300' : on ? 'bg-brand-500' : 'bg-gray-200');
	const nodeBorder = (id: string, on: boolean) =>
		selected === id
			? 'border-brand-600 ring-2 ring-brand-300'
			: sim && on
				? 'border-brand-500 ring-2 ring-brand-200'
				: 'border-gray-200';

	function columns(r: Extract<FlowRow, { kind: 'branch' }>): Col[] {
		const cols: Col[] = r.lanes.map((lane, li) => ({
			id: lane[0].nodeId,
			label: r.question && lane[0].answerLabel ? lane[0].answerLabel : lane[0].edgeLabel,
			full: lane[0].edgeLabel,
			on: lane.some(pageOn),
			lane,
			ended: r.laneEndings[li] >= 0 ? flow.endings[r.laneEndings[li]] : undefined
		}));
		if (r.canSkip)
			cols.push({
				id: `skip:${r.pages[0].nodeId}`,
				label: 'Senão: pula',
				dashed: true,
				on: !!sim && !r.pages.some(pageOn)
			});
		return cols;
	}
	let endingCols = $derived<Col[]>(
		flow.endings
			.filter((e) => !e.inline)
			.map((e) => ({
				id: e.nodeId,
				label: flow.endingQuestion && e.answerLabel ? e.answerLabel : e.edgeLabel,
				full: e.edgeLabel,
				on: !!sim && sim.endingIndex === e.index,
				ending: e
			}))
	);
	const barClass = (i: number, n: number) =>
		n === 1
			? 'hidden'
			: i === 0
				? 'left-1/2 right-0'
				: i === n - 1
					? 'left-0 right-1/2'
					: 'inset-x-0';

	const firstIndex = (r: FlowRow) => (r.kind === 'single' ? r.page.index : r.pages[0].index);
	const laneCondition = (lane: FlowPage[]): Condition | undefined => lane[0].condition;
</script>

{#snippet addButton(point: FlowPoint, allowEnd: boolean, label: string, active = false)}
	<AddMenu
		{fields}
		{point}
		{allowEnd}
		{label}
		{active}
		onpage={() => onaddpage(point)}
		onsplit={(q: string, values: string[]) => onsplit(point, q, values)}
		onend={() => onend(point)}
	/>
{/snippet}

{#snippet pageNode(p: FlowPage)}
	{@const on = pageOn(p)}
	<div class="relative w-56 {dim(on)}">
		<button
			type="button"
			id="node-{p.nodeId}"
			onclick={() => onopen(p.nodeId)}
			aria-label={p.edgeLabel ? `Editar ${p.title}. ${p.edgeLabel}` : `Editar ${p.title}`}
			title={p.edgeLabel || p.note || undefined}
			aria-pressed={selected === p.nodeId}
			class="w-full rounded-xl border bg-white p-3 pr-9 text-left shadow-sm transition hover:border-brand-400 focus-visible:outline-2 focus-visible:outline-brand-500 {nodeBorder(
				p.nodeId,
				on
			)}"
		>
			<span class="block text-sm font-semibold text-gray-900">{p.title}</span>
			<span class="block text-xs text-gray-500">
				{#if p.questionCount === 0 && p.itemCount > 0}
					Só conteúdo
				{:else}
					{p.questionCount}
					{onePerScreen
						? p.questionCount === 1
							? 'tela'
							: 'telas'
						: p.questionCount === 1
							? 'pergunta'
							: 'perguntas'}
				{/if}
			</span>
			{#if p.labels.length}
				<ul class="mt-1.5 space-y-0.5 text-xs text-gray-700">
					{#each p.labels as l, i (i)}
						<li class="truncate">• {l}</li>
					{/each}
					{#if p.itemCount > p.labels.length}
						<li class="text-gray-400">… e mais {p.itemCount - p.labels.length}</li>
					{/if}
				</ul>
			{/if}
			{#if p.conditional || p.someQuestionConditional}
				<span class="mt-2 flex flex-wrap gap-1">
					{#if p.conditional}
						<span class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] text-amber-800">
							condicional
						</span>
					{/if}
					{#if p.someQuestionConditional}
						<span class="rounded-full bg-sky-100 px-2 py-0.5 text-[11px] text-sky-800">
							algumas perguntas condicionais
						</span>
					{/if}
				</span>
			{/if}
		</button>
		<div class="absolute top-1.5 right-1.5">
			<MenuPopover
				label={`Mais ações de ${p.title}`}
				role="menu"
				triggerClass="flex size-7 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-gray-900 focus-visible:outline-2 focus-visible:outline-brand-500"
			>
				{#snippet trigger()}
					<span aria-hidden="true" class="text-lg leading-none">⋯</span>
				{/snippet}
				{#snippet children(close: (refocus?: boolean) => void)}
					{@const itemClass =
						'block w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-gray-100 focus-visible:bg-gray-100 focus-visible:outline-2 focus-visible:outline-brand-500 disabled:opacity-40 disabled:hover:bg-transparent'}
					<button
						type="button"
						role="menuitem"
						class={itemClass}
						disabled={!canMovePage(fields, p.key, -1, endings)}
						onclick={() => {
							close();
							onmove(p.key, -1);
						}}
					>
						Mover para cima
					</button>
					<button
						type="button"
						role="menuitem"
						class={itemClass}
						disabled={!canMovePage(fields, p.key, 1, endings)}
						onclick={() => {
							close();
							onmove(p.key, 1);
						}}
					>
						Mover para baixo
					</button>
					<button
						type="button"
						role="menuitem"
						class="{itemClass} text-red-700 hover:bg-red-50"
						onclick={() => {
							close(false);
							ondelete(p.key);
						}}
					>
						Excluir etapa
					</button>
				{/snippet}
			</MenuPopover>
		</div>
	</div>
{/snippet}

{#snippet endingNode(e: FlowEnding)}
	<button
		type="button"
		id="node-{e.nodeId}"
		onclick={() => onopen(e.nodeId)}
		aria-label={`Editar final "${e.title}". ${e.edgeLabel}`}
		title={e.edgeLabel}
		aria-pressed={selected === e.nodeId}
		class="w-56 rounded-xl border bg-green-50 p-3 text-left shadow-sm transition hover:border-green-500 focus-visible:outline-2 focus-visible:outline-green-600 {selected ===
		e.nodeId
			? 'border-green-700 ring-2 ring-green-300'
			: sim && sim.endingIndex === e.index
				? 'border-green-600 ring-2 ring-green-200'
				: 'border-green-200'} {dim(sim?.endingIndex === e.index)}"
	>
		<span class="block text-xs font-medium text-green-800">Final</span>
		<span class="block text-sm font-semibold text-gray-900">{e.title}</span>
		{#if e.redirectHost}
			<span class="block truncate text-xs text-gray-600">Redireciona para {e.redirectHost}</span>
		{/if}
	</button>
{/snippet}

{#snippet edge(on: boolean, point: FlowPoint | null, allowEnd: boolean, label: string)}
	<span class="relative mx-auto block h-10 w-0.5 {lineColor(on)}">
		{#if point}
			<!-- no transform here: a transformed ancestor would become the containing block of the fixed popover -->
			<span class="absolute inset-y-0 left-1/2 flex w-0 items-center justify-center">
				{@render addButton(point, allowEnd, label, on)}
			</span>
		{/if}
	</span>
{/snippet}

{#snippet fan(cols: Col[], rejoin: boolean, question?: string)}
	{#if question}
		<div class="flex justify-center">
			<span
				title={question}
				class="mb-1 max-w-xs truncate rounded-full border border-gray-300 bg-white px-3 py-0.5 text-xs text-gray-600"
			>
				Pergunta: <strong class="font-medium text-gray-800">{question}</strong>
			</span>
		</div>
	{/if}
	<div class="relative mx-auto flex w-max">
		{#each cols as c, i (c.id)}
			<div class="relative flex w-60 flex-col items-center px-2">
				<span class="absolute top-0 h-0.5 {barClass(i, cols.length)} {lineColor(c.on)}"></span>
				<span class="mt-0 h-4 w-0.5 {lineColor(c.on)}"></span>
				<span
					title={c.full}
					class="max-w-56 rounded-full border px-2 py-0.5 text-center text-[11px] leading-tight {c.dashed
						? 'border-dashed border-gray-300 text-gray-500'
						: 'border-gray-300 bg-white text-gray-700'} {dim(c.on)}"
				>
					{c.label}
				</span>
				<span class="h-3 w-0.5 {lineColor(c.on)}"></span>
				{#if c.lane}
					{@const lane = c.lane}
					{#each lane as p, k (p.nodeId)}
						{#if k > 0}
							{@render edge(
								c.on,
								{ before: p.index, condition: laneCondition(lane) },
								true,
								`Adicionar antes de ${p.title}`
							)}
						{/if}
						{@render pageNode(p)}
					{/each}
					{@render edge(
						c.on,
						{ before: lane[lane.length - 1].index + 1, condition: laneCondition(lane) },
						!c.ended,
						`Adicionar depois de ${lane[lane.length - 1].title}, neste caminho`
					)}
					{#if c.ended}
						{@render endingNode(c.ended)}
					{/if}
				{:else if c.ending}
					{@render endingNode(c.ending)}
				{:else}
					<span class="min-h-8 w-0 flex-1 border-l-2 border-dashed border-gray-300"></span>
				{/if}
				{#if rejoin && !c.ended}
					<span class="min-h-3 w-0.5 flex-1 {lineColor(c.on)}"></span>
				{/if}
			</div>
		{/each}
		<!-- Lanes that continue join the line below at the middle of the row; ended ones do not. -->
		{#if rejoin}
			{#each cols as c, i (c.id)}
				{#if !c.ended}
					<span
						class="absolute bottom-0 h-0.5 {lineColor(c.on)}"
						style="left:{Math.min(i + 0.5, cols.length / 2) * 15}rem;width:{Math.abs(
							i + 0.5 - cols.length / 2
						) * 15}rem"
					></span>
				{/if}
			{/each}
		{/if}
	</div>
{/snippet}

<div class="space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<p class="text-sm text-gray-600">
			Clique em uma tela para editá-la. Use o <strong>+</strong> para adicionar etapas, dividir o caminho
			ou encerrar.
		</p>
		<button
			type="button"
			onclick={onpreview}
			class="rounded-lg border border-gray-300 bg-white px-3 py-1 text-sm text-gray-800 hover:border-brand-400 hover:bg-brand-50"
		>
			Pré-visualizar
		</button>
	</div>

	{#if warnings.length}
		<div class="rounded-xl border border-amber-200 bg-amber-50 p-3">
			<p class="text-sm font-medium text-amber-900">Atenção</p>
			<ul class="mt-1 space-y-1">
				{#each warnings as w (w.id)}
					<li>
						<button
							type="button"
							onclick={() => onopen(w.nodeId)}
							class="text-left text-sm text-amber-900 underline decoration-amber-400 hover:decoration-amber-700"
						>
							{w.text}
						</button>
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	<details bind:open={simOpen} class="rounded-xl border border-gray-200 bg-white p-3">
		<summary class="cursor-pointer text-sm font-semibold text-gray-900">
			Testar um caminho
			<span class="ml-1 text-xs font-normal text-gray-500">
				escolha respostas e veja por onde a pessoa passa
			</span>
		</summary>
		<div class="mt-2">
			{#if picked.length}
				<button
					type="button"
					onclick={() => (answers = {})}
					class="mb-2 text-xs text-brand-800 underline"
				>
					Limpar respostas
				</button>
			{/if}
			{#if asked.length === 0}
				<p class="mt-2 text-sm text-gray-500">
					Nenhuma pergunta é usada em condições, então todo mundo faz o mesmo caminho.
				</p>
			{:else}
				<p class="mt-1 text-xs text-gray-500">
					Responda as perguntas que mudam o caminho e veja o destaque no mapa.
				</p>
				<div class="mt-2 space-y-3">
					{#each asked as f (f.id)}
						<div>
							{#if f.type === 'multiple_choice'}
								<fieldset>
									<legend class="text-sm font-medium text-gray-800">{f.label}</legend>
									{#each f.options ?? [] as o (o.value)}
										<label class="mt-1 flex items-center gap-2 text-sm">
											<input
												type="checkbox"
												checked={multi(f.id).includes(o.value)}
												onchange={(e) => toggleOption(f.id, o.value, e.currentTarget.checked)}
												class="rounded border-gray-300 text-brand-600"
											/>
											{o.label}
										</label>
									{/each}
								</fieldset>
							{:else}
								<label class="block text-sm font-medium text-gray-800">
									{f.label}
									{#if f.type === 'single_choice'}
										<select
											class="mt-1 w-full rounded-lg border-gray-300 text-sm"
											value={(answers[f.id] as string | undefined) ?? ''}
											onchange={(e) => setAnswer(f.id, e.currentTarget.value)}
										>
											<option value="">Sem resposta</option>
											{#each f.options ?? [] as o (o.value)}
												<option value={o.value}>{o.label}</option>
											{/each}
										</select>
									{:else if f.type === 'checkbox'}
										<select
											class="mt-1 w-full rounded-lg border-gray-300 text-sm"
											value={answers[f.id] === undefined ? '' : String(answers[f.id])}
											onchange={(e) => {
												const v = e.currentTarget.value;
												setAnswer(f.id, v === '' ? undefined : v === 'true');
											}}
										>
											<option value="">Sem resposta</option>
											<option value="true">Sim (marcada)</option>
											<option value="false">Não (desmarcada)</option>
										</select>
									{:else if f.type === 'number'}
										<input
											type="number"
											class="mt-1 w-full rounded-lg border-gray-300 text-sm"
											value={answers[f.id] ?? ''}
											oninput={(e) => {
												const raw = e.currentTarget.value;
												setAnswer(f.id, raw === '' ? undefined : Number(raw));
											}}
										/>
									{:else}
										<input
											type={f.type === 'date' ? 'date' : 'text'}
											class="mt-1 w-full rounded-lg border-gray-300 text-sm"
											value={(answers[f.id] as string | undefined) ?? ''}
											oninput={(e) => setAnswer(f.id, e.currentTarget.value)}
										/>
									{/if}
								</label>
							{/if}
						</div>
					{/each}
				</div>
				{#if sim && reached}
					<p
						class="mt-3 rounded-lg bg-green-50 px-2 py-1.5 text-sm text-green-900"
						aria-live="polite"
					>
						Termina em: <strong>{reached.title}</strong>
					</p>
				{/if}
			{/if}
		</div>
	</details>

	<div
		bind:this={scroller}
		class="overflow-x-auto rounded-xl border border-gray-200 bg-gray-50 p-4"
	>
		<div class="flex min-w-max flex-col items-center">
			{#if welcomeEnabled}
				<button
					type="button"
					id="node-{WELCOME_NODE}"
					onclick={() => onopen(WELCOME_NODE)}
					aria-label="Editar boas-vindas"
					aria-pressed={selected === WELCOME_NODE}
					class="w-56 rounded-xl border bg-white p-3 text-left shadow-sm hover:border-brand-400 focus-visible:outline-2 focus-visible:outline-brand-500 {nodeBorder(
						WELCOME_NODE,
						true
					)}"
				>
					<span class="block text-xs font-medium text-brand-800">Início</span>
					<span class="block text-sm font-semibold text-gray-900">Boas-vindas</span>
					{#if welcomeTitle}
						<span class="block truncate text-xs text-gray-600">{welcomeTitle}</span>
					{/if}
				</button>
			{:else}
				<span class="rounded-full bg-gray-200 px-3 py-0.5 text-xs text-gray-600">Início</span>
			{/if}

			{#if flow.rows.length === 0}
				{@render edge(false, null, false, '')}
				<button
					type="button"
					onclick={() => onaddpage({ before: 0 })}
					class="rounded-xl border-2 border-dashed border-brand-300 bg-white px-6 py-4 text-base font-semibold text-brand-800 hover:border-brand-500 hover:bg-brand-50 focus-visible:outline-2 focus-visible:outline-brand-500"
				>
					+ Adicionar a primeira etapa
				</button>
			{/if}

			{#each flow.rows as row, i (row.kind === 'single' ? row.page.nodeId : row.pages[0].nodeId)}
				{@const prevOn = i === 0 ? true : rowOn(flow.rows[i - 1])}
				{@render edge(
					!!sim && prevOn && (row.kind === 'single' ? rowOn(row) : true),
					{ before: firstIndex(row) },
					false,
					i === 0 ? 'Adicionar etapa no início' : 'Adicionar etapa aqui'
				)}
				{#if row.kind === 'single'}
					{@render pageNode(row.page)}
				{:else}
					<div class="w-full">{@render fan(columns(row), true, row.question)}</div>
				{/if}
			{/each}

			{@render edge(
				!!sim && (flow.rows.length === 0 || rowOn(flow.rows[flow.rows.length - 1])),
				flow.rows.length ? { before: flow.pageCount } : null,
				true,
				'Adicionar depois da última etapa'
			)}
			<div class="w-full">{@render fan(endingCols, false, flow.endingQuestion)}</div>
		</div>
	</div>
</div>
