<script lang="ts">
	import type { Answer } from '#lib/conditions.ts';
	import type { Ending, EndingVariant } from '#lib/ending.ts';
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
	import type { Field } from '#lib/forms.ts';

	let {
		fields,
		ending,
		endings,
		welcomeEnabled,
		welcomeTitle = '',
		onePerScreen,
		onopen
	}: {
		fields: Field[];
		ending: Ending;
		endings: EndingVariant[];
		welcomeEnabled: boolean;
		welcomeTitle?: string;
		onePerScreen: boolean;
		onopen: (nodeId: string) => void;
	} = $props();

	type Col = {
		id: string;
		label: string;
		dashed?: boolean;
		on: boolean;
		page?: FlowPage;
		ending?: FlowEnding;
	};

	let flow = $derived(buildFlow(fields, ending, endings));
	let warnings = $derived(flowWarnings(fields, ending, endings));
	let asked = $derived(conditionFields(fields, endings));

	// ---------- simulator ----------
	let answers = $state<Record<string, Answer>>({});
	let picked = $derived(Object.keys(answers).filter((k) => asked.some((f) => f.id === k)));
	let sim = $derived(
		picked.length
			? simulate(fields, ending, endings, Object.fromEntries(picked.map((k) => [k, answers[k]])))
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
	const rowOn = (r: FlowRow) => (r.kind === 'single' ? pageOn(r.page) : true);
	const dim = (on: boolean) => (sim && !on ? 'opacity-40' : '');
	const lineColor = (on: boolean) => (!sim ? 'bg-gray-300' : on ? 'bg-brand-500' : 'bg-gray-200');
	const nodeBorder = (on: boolean) =>
		sim && on ? 'border-brand-500 ring-2 ring-brand-200' : 'border-gray-200';

	function columns(r: Extract<FlowRow, { kind: 'branch' }>): Col[] {
		const cols: Col[] = r.pages.map((p) => ({
			id: p.nodeId,
			label: p.edgeLabel,
			on: pageOn(p),
			page: p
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
		flow.endings.map((e) => ({
			id: e.nodeId,
			label: e.edgeLabel,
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
</script>

{#snippet pageNode(p: FlowPage)}
	{@const on = pageOn(p)}
	<button
		type="button"
		onclick={() => onopen(p.nodeId)}
		aria-label={`Abrir ${p.title} no editor`}
		class="w-56 rounded-xl border bg-white p-3 text-left shadow-sm transition hover:border-brand-400 focus-visible:outline-2 focus-visible:outline-brand-500 {nodeBorder(
			on
		)} {dim(on)}"
	>
		<span class="block text-sm font-semibold text-gray-900">{p.title}</span>
		<span class="block text-xs text-gray-500">
			{p.questionCount}
			{onePerScreen
				? p.questionCount === 1
					? 'tela'
					: 'telas'
				: p.questionCount === 1
					? 'pergunta'
					: 'perguntas'}
		</span>
		{#if p.labels.length}
			<ul class="mt-1.5 space-y-0.5 text-xs text-gray-700">
				{#each p.labels as l, i (i)}
					<li class="truncate">• {l}</li>
				{/each}
				{#if p.questionCount > p.labels.length}
					<li class="text-gray-400">… e mais {p.questionCount - p.labels.length}</li>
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
{/snippet}

{#snippet endingNode(e: FlowEnding)}
	<button
		type="button"
		onclick={() => onopen(e.nodeId)}
		aria-label={`Abrir final "${e.title}" no editor`}
		class="w-56 rounded-xl border bg-green-50 p-3 text-left shadow-sm transition hover:border-green-500 focus-visible:outline-2 focus-visible:outline-green-600 {sim &&
		sim.endingIndex === e.index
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

{#snippet stem(on: boolean, tall = false)}
	<span class="mx-auto block w-0.5 {tall ? 'h-6' : 'h-4'} {lineColor(on)}"></span>
{/snippet}

{#snippet fan(cols: Col[], rejoin: boolean)}
	<div class="flex min-w-max justify-center">
		{#each cols as c, i (c.id)}
			<div class="relative flex w-60 flex-col items-center px-2">
				<span class="absolute top-0 h-0.5 {barClass(i, cols.length)} {lineColor(c.on)}"></span>
				<span class="mt-0 h-4 w-0.5 {lineColor(c.on)}"></span>
				<span
					class="max-w-56 rounded-full border px-2 py-0.5 text-center text-[11px] leading-tight {c.dashed
						? 'border-dashed border-gray-300 text-gray-500'
						: 'border-gray-300 bg-white text-gray-700'} {dim(c.on)}"
				>
					{c.label}
				</span>
				<span class="h-3 w-0.5 {lineColor(c.on)}"></span>
				{#if c.page}
					{@render pageNode(c.page)}
				{:else if c.ending}
					{@render endingNode(c.ending)}
				{:else}
					<span class="min-h-8 w-0 flex-1 border-l-2 border-dashed border-gray-300"></span>
				{/if}
				{#if rejoin}
					<span class="min-h-3 w-0.5 flex-1 {lineColor(c.on)}"></span>
				{/if}
				{#if rejoin}
					<span class="absolute bottom-0 h-0.5 {barClass(i, cols.length)} {lineColor(c.on)}"></span>
				{/if}
			</div>
		{/each}
	</div>
{/snippet}

<div class="space-y-4">
	{#if fields.length === 0}
		<p class="rounded-xl border border-dashed border-gray-300 p-6 text-center text-gray-500">
			Adicione perguntas para ver o mapa do formulário.
		</p>
	{:else}
		<p class="text-sm text-gray-600">
			Veja por quais telas cada pessoa passa. Clique em uma tela para editá-la.
		</p>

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

		<div class="gap-4 xl:grid xl:grid-cols-[minmax(0,1fr)_16rem]">
			<div class="overflow-x-auto rounded-xl border border-gray-200 bg-gray-50 p-4">
				<div class="flex min-w-max flex-col items-center">
					{#if welcomeEnabled}
						<button
							type="button"
							onclick={() => onopen(WELCOME_NODE)}
							aria-label="Abrir boas-vindas na aparência"
							class="w-56 rounded-xl border bg-white p-3 text-left shadow-sm hover:border-brand-400 focus-visible:outline-2 focus-visible:outline-brand-500 {nodeBorder(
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

					{#each flow.rows as row, i (row.kind === 'single' ? row.page.nodeId : row.pages[0].nodeId)}
						{@const prevOn = i === 0 ? true : rowOn(flow.rows[i - 1])}
						{#if row.kind === 'single'}
							{@render stem(!!sim && prevOn && rowOn(row), true)}
							{@render pageNode(row.page)}
						{:else}
							{@render stem(!!sim && prevOn, false)}
							<div class="w-full">{@render fan(columns(row), true)}</div>
						{/if}
					{/each}

					{@render stem(!!sim, false)}
					<div class="w-full">{@render fan(endingCols, false)}</div>
				</div>
			</div>

			<section class="mt-4 rounded-xl border border-gray-200 bg-white p-3 xl:mt-0 xl:self-start">
				<div class="flex items-center justify-between gap-2">
					<h3 class="text-sm font-semibold text-gray-900">Testar um caminho</h3>
					{#if picked.length}
						<button
							type="button"
							onclick={() => (answers = {})}
							class="text-xs text-brand-800 underline"
						>
							Limpar
						</button>
					{/if}
				</div>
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
			</section>
		</div>
	{/if}
</div>
