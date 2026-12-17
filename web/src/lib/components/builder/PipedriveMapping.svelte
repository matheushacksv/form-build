<script lang="ts">
	import type { Field } from '#lib/forms.ts';
	import {
		GROUP_LABEL,
		LEAD_SOURCES,
		STANDARD_TARGETS,
		mappableQuestions,
		moveItem,
		nextOwnerName,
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
		nextUserId
	}: {
		fields: Field[];
		mappings: Mapping[];
		owner: OwnerConfig;
		pdFields: PdFields | null;
		users: PdUser[];
		fieldsError: string;
		usersError: string;
		nextUserId: unknown;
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
		owner = { mode, user_ids: mode === 'single' ? owner.user_ids.slice(0, 1) : owner.user_ids };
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
										onchange={() =>
											(owner = { ...owner, user_ids: toggleUser(owner.user_ids, u.id) })}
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
									<span class="min-w-0 flex-1 truncate">{userName(id)}</span>
									<button
										type="button"
										class={btnSmall}
										aria-label="Subir"
										disabled={i === 0}
										onclick={() =>
											(owner = { ...owner, user_ids: moveItem(owner.user_ids, i, -1) })}
									>
										↑
									</button>
									<button
										type="button"
										class={btnSmall}
										aria-label="Descer"
										disabled={i === owner.user_ids.length - 1}
										onclick={() => (owner = { ...owner, user_ids: moveItem(owner.user_ids, i, 1) })}
									>
										↓
									</button>
								</li>
							{/each}
						</ol>
					{/if}
				</div>
			</div>
			{#if next}
				<p class="mt-3 text-sm font-medium">Próximo da fila: {next}</p>
			{/if}
			<p class="mt-1 text-xs text-gray-500">
				Cada novo lead vai para o próximo usuário da lista, em ordem.
			</p>
		{/if}
		{#if ownerError}
			<p class="mt-2 text-sm text-red-700">{ownerError}</p>
		{/if}
	{/if}
</div>
