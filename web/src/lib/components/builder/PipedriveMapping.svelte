<script lang="ts">
	import type { Field } from '#lib/forms.ts';
	import {
		GROUP_LABEL,
		LEAD_SOURCES,
		STANDARD_TARGETS,
		mappableQuestions,
		moveItem,
		cycleSummary,
		equalWeights,
		formatPercent,
		nextAssignments,
		nextOwnerName,
		parsePercent,
		weightedCycle,
		weightsTotal,
		optionMismatch,
		optionsHint,
		targetField,
		toggleUser,
		validateMappings,
		validateOwner
	} from '#lib/integrations.ts';
	import type {
		Mapping,
		OwnerConfig,
		OwnerMode,
		PdFields,
		PdUser,
		TargetGroup
	} from '#lib/integrations.ts';

	let {
		fields,
		mappings = $bindable(),
		owner = $bindable(),
		pdFields,
		users,
		fieldsError,
		usersError,
		nextUserId,
		nextPosition = null
	}: {
		fields: Field[];
		mappings: Mapping[];
		owner: OwnerConfig;
		pdFields: PdFields | null;
		users: PdUser[];
		fieldsError: string;
		usersError: string;
		nextUserId: unknown;
		nextPosition?: number | null;
	} = $props();

	const input = 'w-full rounded-lg border-gray-300 text-sm';
	const btnSmall =
		'rounded-md border border-gray-300 bg-white px-2 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-40';
	const questions = $derived(mappableQuestions(fields));
	const validation = $derived(validateMappings(mappings, pdFields));
	const ownerError = $derived(validateOwner(owner));
	const groups: TargetGroup[] = ['person', 'organization', 'deal'];
	const modes: { mode: OwnerMode; title: string; desc: string }[] = [
		{ mode: 'none', title: 'Não definir', desc: 'Usa o dono do token.' },
		{
			mode: 'single',
			title: 'Sempre o mesmo usuário',
			desc: 'Todo negócio vai para a mesma pessoa.'
		},
		{
			mode: 'round_robin',
			title: 'Distribuir em fila (rodízio)',
			desc: 'Cada lead vai para um usuário, em ordem.'
		}
	];
	const userName = (id: number) => users.find((u) => u.id === id)?.name ?? `Usuário ${id}`;
	const next = $derived(nextOwnerName(nextUserId, users));

	function add() {
		mappings.push({ field_id: '', target: '' });
	}
	function setMode(mode: OwnerMode) {
		owner = {
			mode,
			user_ids: mode === 'single' ? owner.user_ids.slice(0, 1) : owner.user_ids,
			...(mode === 'round_robin' && owner.weights ? { weights: owner.weights } : {})
		};
	}

	const COLORS = [
		'#2563eb',
		'#16a34a',
		'#d97706',
		'#9333ea',
		'#dc2626',
		'#0891b2',
		'#db2777',
		'#65a30d'
	];
	const weighted = $derived(owner.mode === 'round_robin' && !!owner.weights);
	const names = $derived(owner.user_ids.map(userName));
	const cycle = $derived(
		weightedCycle(owner.weights, owner.user_ids.length) // equal split without weights
	);
	const shares = $derived.by(() => {
		const n = owner.user_ids.length;
		const w = owner.weights;
		const valid = w && w.length === n && w.every((x) => Number.isFinite(x) && x > 0);
		return owner.user_ids.map((_, i) => (valid ? w[i] : 100 / n));
	});
	const total = $derived(weightsTotal(owner.weights ?? []));
	const missing = $derived(Math.round((100 - total) * 100) / 100);
	const totalOk = $derived(Math.abs(missing) <= 0.01);
	const ready = $derived(owner.user_ids.length >= 2 && (!weighted || totalOk));
	const upcoming = $derived(
		ready
			? nextAssignments(
					cycle,
					names,
					nextPosition,
					owner.user_ids.indexOf(typeof nextUserId === 'number' ? nextUserId : -1),
					Math.min(cycle.length, 8)
				)
			: []
	);
	// What the user is typing per user id; falls back to the stored number.
	let texts = $state<Record<number, string>>({});

	function setIds(ids: number[]) {
		texts = {};
		owner = { ...owner, user_ids: ids, ...(weighted ? { weights: equalWeights(ids.length) } : {}) };
	}
	function move(i: number, delta: number) {
		const ids = moveItem(owner.user_ids, i, delta);
		const w = owner.weights ? moveItem(owner.weights, i, delta) : undefined;
		owner = { ...owner, user_ids: ids, ...(w ? { weights: w } : {}) };
	}
	function setDistribution(w: boolean) {
		texts = {};
		const { weights: _drop, ...rest } = owner;
		void _drop;
		owner = w ? { ...rest, weights: equalWeights(owner.user_ids.length) } : rest;
	}
	function fillEqual() {
		texts = {};
		owner = { ...owner, weights: equalWeights(owner.user_ids.length) };
	}
	function typePercent(i: number, id: number, text: string) {
		texts[id] = text;
		const w = [...(owner.weights ?? [])];
		const v = parsePercent(text);
		w[i] = Number.isFinite(v) ? v : 0;
		owner = { ...owner, weights: w };
	}
</script>

<div class="mt-6 border-t border-gray-100 pt-5">
	<h4 class="font-semibold">O que vai para o Pipedrive</h4>
	<p class="mt-0.5 text-sm text-gray-500">
		Escolha qual resposta do formulário vai para cada campo do Pipedrive.
	</p>
	{#if fieldsError}
		<p class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800">{fieldsError}</p>
	{/if}
	<ul class="mt-3 space-y-3">
		{#each mappings as m, i (i)}
			{@const pd = targetField(m.target, pdFields)}
			{@const src = questions.find((q) => q.id === m.field_id)}
			<li>
				<div class="flex flex-wrap items-center gap-2">
					<select
						class="{input} min-w-0 flex-1 basis-40"
						bind:value={m.field_id}
						aria-label="Campo do formulário"
					>
						<option value="">Campo do formulário</option>
						<optgroup label="Perguntas">
							{#each questions as q (q.id)}<option value={q.id}>{q.label || q.id}</option>{/each}
						</optgroup>
						<optgroup label="Origem do lead">
							{#each LEAD_SOURCES as s (s.id)}<option value={s.id}>{s.label}</option>{/each}
						</optgroup>
					</select>
					<span class="text-gray-400" aria-hidden="true">→</span>
					<select
						class="{input} min-w-0 flex-1 basis-40"
						bind:value={m.target}
						aria-label="Campo do Pipedrive"
					>
						<option value="">Campo do Pipedrive</option>
						{#each groups as g (g)}
							<optgroup label={GROUP_LABEL[g]}>
								{#each STANDARD_TARGETS.filter((t) => t.group === g) as t (t.target)}
									<option value={t.target}>{t.label}</option>
								{/each}
								{#each pdFields?.[g] ?? [] as pf (pf.key)}
									<option value="{g}.custom:{pf.key}">{pf.name}</option>
								{/each}
								{#if m.target.startsWith(`${g}.custom:`) && !pd}
									<option value={m.target}>Campo personalizado</option>
								{/if}
							</optgroup>
						{/each}
					</select>
					<button
						type="button"
						class={btnSmall}
						aria-label="Remover campo"
						onclick={() => mappings.splice(i, 1)}
					>
						Remover
					</button>
				</div>
				{#if validation.rows[i]}
					<p class="mt-1 text-xs text-red-700">{validation.rows[i]}</p>
				{/if}
				{#if pd}
					<p class="mt-1 text-xs text-gray-500">
						{optionsHint(pd)}
					</p>
					{#if optionMismatch(src, pd)}
						<p class="mt-1 text-xs text-amber-700">
							⚠ As opções desta pergunta não batem com as opções do Pipedrive. A resposta pode não
							ser enviada.
						</p>
					{/if}
				{/if}
			</li>
		{/each}
	</ul>
	{#if validation.general}
		<p class="mt-2 text-sm text-red-700">{validation.general}</p>
	{/if}
	<button type="button" class="{btnSmall} mt-3" onclick={add}>+ Adicionar campo</button>
</div>

<div class="mt-6 border-t border-gray-100 pt-5">
	<h4 class="font-semibold">Responsável pelos negócios</h4>
	<p class="mt-0.5 text-sm text-gray-500">Quem fica com cada novo negócio no Pipedrive.</p>
	<div
		class="mt-3 grid gap-3 sm:grid-cols-3"
		role="radiogroup"
		aria-label="Responsável pelos negócios"
	>
		{#each modes as o (o.mode)}
			<label
				class="cursor-pointer rounded-xl border p-3 text-sm {owner.mode === o.mode
					? 'border-brand-600 bg-brand-50 ring-1 ring-brand-600'
					: 'border-gray-200 hover:bg-gray-50'}"
			>
				<input
					type="radio"
					class="sr-only"
					name="owner-mode"
					checked={owner.mode === o.mode}
					onchange={() => setMode(o.mode)}
				/>
				<span class="block font-medium">{o.title}</span>
				<span class="mt-0.5 block text-xs text-gray-500">{o.desc}</span>
			</label>
		{/each}
	</div>
	{#if owner.mode !== 'none'}
		{#if usersError}
			<p class="mt-3 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800">{usersError}</p>
		{/if}
		{#if owner.mode === 'single'}
			<select
				class="{input} mt-3"
				aria-label="Usuário responsável"
				value={owner.user_ids[0] ?? ''}
				onchange={(e) => {
					const v = Number(e.currentTarget.value);
					owner = { mode: 'single', user_ids: v ? [v] : [] };
				}}
			>
				<option value="">Escolha o usuário</option>
				{#each users as u (u.id)}<option value={u.id}>{u.name}</option>{/each}
			</select>
		{:else}
			<div class="mt-3 grid gap-4 sm:grid-cols-2">
				<div>
					<p class="text-sm font-medium">Quem entra na fila</p>
					<ul class="mt-1 max-h-56 space-y-1 overflow-y-auto text-sm">
						{#each users as u (u.id)}
							<li>
								<label class="flex items-center gap-2">
									<input
										type="checkbox"
										checked={owner.user_ids.includes(u.id)}
										onchange={() => setIds(toggleUser(owner.user_ids, u.id))}
									/>
									{u.name}
								</label>
							</li>
						{/each}
					</ul>
				</div>
				<div>
					<p class="text-sm font-medium">Ordem da fila</p>
					{#if !owner.user_ids.length}
						<p class="mt-1 text-sm text-gray-500">Marque pelo menos 2 usuários.</p>
					{:else}
						<ol class="mt-1 space-y-1 text-sm">
							{#each owner.user_ids as id, i (id)}
								<li class="flex items-center gap-2">
									<span class="w-5 text-gray-500">{i + 1}.</span>
									{#if weighted}
										<span
											class="size-2.5 shrink-0 rounded-full"
											style:background={COLORS[i % COLORS.length]}
										></span>
									{/if}
									<span class="min-w-0 flex-1 truncate">{userName(id)}</span>
									{#if weighted}
										<input
											type="text"
											inputmode="decimal"
											class="w-16 rounded-md border-gray-300 px-2 py-1 text-right text-sm"
											aria-label="Porcentagem de {userName(id)}"
											value={texts[id] ?? formatPercent(owner.weights?.[i] ?? 0)}
											oninput={(e) => typePercent(i, id, e.currentTarget.value)}
										/>
										<span class="text-gray-500">%</span>
									{/if}
									<button
										type="button"
										class={btnSmall}
										aria-label="Subir"
										disabled={i === 0}
										onclick={() => move(i, -1)}
									>
										↑
									</button>
									<button
										type="button"
										class={btnSmall}
										aria-label="Descer"
										disabled={i === owner.user_ids.length - 1}
										onclick={() => move(i, 1)}
									>
										↓
									</button>
								</li>
							{/each}
						</ol>
					{/if}
				</div>
			</div>
			{#if owner.user_ids.length >= 2}
				<fieldset class="mt-4">
					<legend class="text-sm font-medium">Como dividir os leads?</legend>
					<div class="mt-1 flex flex-wrap gap-2 text-sm">
						{#each [{ w: false, t: 'Dividir igualmente' }, { w: true, t: 'Definir porcentagens' }] as d (d.t)}
							<label
								class="cursor-pointer rounded-lg border px-3 py-1.5 {weighted === d.w
									? 'border-brand-600 bg-brand-50 ring-1 ring-brand-600'
									: 'border-gray-200 hover:bg-gray-50'}"
							>
								<input
									type="radio"
									class="sr-only"
									name="owner-distribution"
									checked={weighted === d.w}
									onchange={() => setDistribution(d.w)}
								/>
								{d.t}
							</label>
						{/each}
					</div>
				</fieldset>
				{#if weighted}
					<div class="mt-3 flex flex-wrap items-center gap-3 text-sm">
						<button type="button" class={btnSmall} onclick={fillEqual}>Igualar porcentagens</button>
						{#if totalOk}
							<span class="font-medium text-green-700">Total: {formatPercent(total)}% ✓</span>
						{:else}
							<span class="font-medium text-amber-700">
								Total: {formatPercent(total)}% — {missing > 0 ? 'faltam' : 'passou'}
								{formatPercent(Math.abs(missing))}%
							</span>
						{/if}
					</div>
				{/if}
				{#if ready}
					<div
						class="mt-3 flex h-3 w-full overflow-hidden rounded-full bg-gray-100"
						role="img"
						aria-label="Proporção de leads por usuário"
					>
						{#each shares as sh, i (i)}
							<div style:width="{sh}%" style:background={COLORS[i % COLORS.length]}></div>
						{/each}
					</div>
					<ul class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-700">
						{#each names as n, i (i)}
							<li class="flex items-center gap-1.5">
								<span class="size-2.5 rounded-full" style:background={COLORS[i % COLORS.length]}
								></span>
								{n} — {formatPercent(Math.round(shares[i] * 100) / 100)}%
							</li>
						{/each}
					</ul>
					<p class="mt-2 text-sm font-medium">{cycleSummary(cycle, names)}</p>
					<p class="mt-1 text-sm text-gray-700">Próximos leads: {upcoming.join(' → ')} → …</p>
				{/if}
			{/if}
			{#if next}
				<p class="mt-2 text-sm font-medium">Próximo da fila: {next}</p>
			{/if}
			<p class="mt-1 text-xs text-gray-500">
				Cada novo lead vai para o próximo usuário da fila, na ordem mostrada.
			</p>
		{/if}
		{#if ownerError}
			<p class="mt-2 text-sm text-red-700">{ownerError}</p>
		{/if}
	{/if}
</div>
