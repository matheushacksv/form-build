<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import {
		bookingDetails,
		cleanHours,
		copyHoursToWeekdays,
		defaultHours,
		hoursError,
		hoursSummary,
		WEEKDAYS,
		type BookingSeller
	} from '#lib/booking.ts';
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import type { PdUser } from '#lib/integrations.ts';

	// Settings > "Agenda de reuniões": who takes meetings and when.
	let sellers = $state<BookingSeller[]>([]);
	let google = $state(true);
	let users = $state<PdUser[]>([]);
	let usersError = $state(false);
	let loading = $state(true);
	let loadError = $state(false);
	let draft = $state<BookingSeller | null>(null);
	let editingId = $state('');
	let saving = $state(false);
	let errors = $state<string[]>([]);

	const hoursProblem = $derived(draft ? hoursError(draft.hours) : '');
	const card = 'rounded-xl border border-gray-200 bg-white p-5';
	const input = 'mt-1 w-full rounded-lg border-gray-300 text-sm';
	const btnPrimary =
		'rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50';
	const btnSecondary =
		'rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50';
	const btnSmall =
		'rounded-md border border-gray-300 bg-white px-2 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50';

	async function load() {
		try {
			const res = await api<{ sellers: BookingSeller[]; google?: boolean }>('/booking/sellers');
			sellers = res.sellers ?? [];
			google = !!res.google;
		} catch {
			loadError = true;
		} finally {
			loading = false;
		}
	}

	async function loadUsers() {
		if (users.length) return;
		usersError = false;
		try {
			const res = await api<{ data: PdUser[] }>('/booking/pipedrive-users');
			users = res.data ?? [];
		} catch {
			usersError = true;
		}
	}

	function start(s?: BookingSeller) {
		editingId = s?.id ?? '';
		draft = s
			? structuredClone($state.snapshot(s))
			: { id: '', name: '', email: '', pipedrive_user_id: 0, hours: defaultHours(), active: true };
		errors = [];
		void loadUsers();
	}

	function pickUser(id: number) {
		if (!draft) return;
		draft.pipedrive_user_id = id;
		const u = users.find((x) => x.id === id);
		if (u) {
			draft.name = u.name;
			if (!draft.email) draft.email = u.email;
		}
	}

	async function save() {
		if (!draft || hoursProblem) return;
		saving = true;
		errors = [];
		try {
			const body = JSON.stringify({
				name: draft.name.trim(),
				email: draft.email.trim(),
				pipedrive_user_id: draft.pipedrive_user_id,
				hours: cleanHours(draft.hours),
				active: draft.active
			});
			await api(editingId ? `/booking/sellers/${editingId}` : '/booking/sellers', {
				method: editingId ? 'PUT' : 'POST',
				body
			});
			draft = null;
			toast.success('Atendente salvo.');
			await load();
		} catch (err) {
			errors =
				err instanceof ApiError && err.details.length
					? bookingDetails(err.details)
					: [
							err instanceof ApiError && err.status === 409
								? 'Esse usuário do Pipedrive já está na lista de atendentes.'
								: 'Não foi possível salvar. Tente de novo.'
						];
		} finally {
			saving = false;
		}
	}

	async function toggleActive(s: BookingSeller) {
		try {
			await api(`/booking/sellers/${s.id}`, {
				method: 'PUT',
				body: JSON.stringify({ ...s, active: !s.active })
			});
			await load();
		} catch {
			toast.error('Não foi possível alterar agora.');
		}
	}

	async function remove(s: BookingSeller) {
		const ok = await confirmDialog({
			title: `Excluir ${s.name}?`,
			message:
				'Essa pessoa deixa de receber reuniões. Reuniões já marcadas continuam no histórico.',
			confirmLabel: 'Excluir',
			danger: true
		});
		if (!ok) return;
		try {
			const res = await api<{ deactivated?: boolean } | undefined>(`/booking/sellers/${s.id}`, {
				method: 'DELETE'
			});
			toast.success(
				res?.deactivated ? 'Tem reuniões marcadas: foi desativado.' : 'Atendente excluído.'
			);
			await load();
		} catch {
			toast.error('Não foi possível excluir agora.');
		}
	}

	function setDay(key: string, on: boolean) {
		if (!draft) return;
		draft.hours[key] = on ? [['09:00', '12:00']] : [];
	}

	void load();
</script>

<section class="mt-6 space-y-4">
	<h2 class="text-xl font-semibold">Agenda de reuniões</h2>
	<div class={card}>
		<p class="text-sm text-gray-500">
			Os horários livres vêm do Google Agenda e do Pipedrive de cada atendente.
		</p>
		{#if !loading && !loadError && !google}
			<p class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900">
				O Google ainda não está conectado: a reunião sai sem link do Meet e a agenda considera só o
				Pipedrive.
			</p>
		{/if}

		{#if loading}
			<p class="mt-3 text-sm text-gray-500">Carregando…</p>
		{:else if loadError}
			<p class="mt-3 text-sm text-red-700">Não foi possível carregar agora. Tente de novo.</p>
		{:else}
			<ul class="mt-4 divide-y divide-gray-100">
				{#each sellers as s (s.id)}
					<li class="flex flex-wrap items-center gap-x-3 gap-y-1 py-3 text-sm">
						<div class="min-w-0 flex-1">
							<p class="font-medium {s.active ? '' : 'text-gray-400'}">{s.name}</p>
							<p class="truncate text-xs text-gray-500">{s.email} · {hoursSummary(s.hours)}</p>
						</div>
						<button
							type="button"
							role="switch"
							aria-checked={s.active}
							aria-label="Ativo: {s.name}"
							onclick={() => toggleActive(s)}
							class="flex min-h-9 items-center gap-2 text-gray-700"
						>
							Ativo
							<span
								class="relative h-5 w-9 rounded-full transition-colors {s.active
									? 'bg-brand-600'
									: 'bg-gray-300'}"
							>
								<span
									class="absolute top-0.5 left-0.5 size-4 rounded-full bg-white shadow transition-transform {s.active
										? 'translate-x-4'
										: ''}"
								></span>
							</span>
						</button>
						<button type="button" class={btnSmall} onclick={() => start(s)}>Editar</button>
						<button type="button" class="{btnSmall} text-red-700" onclick={() => remove(s)}>
							Excluir
						</button>
					</li>
				{:else}
					<li class="py-3 text-sm text-gray-500">Nenhum atendente ainda.</li>
				{/each}
			</ul>
			{#if !draft}
				<button type="button" class="{btnSecondary} mt-3" onclick={() => start()}>
					Adicionar atendente
				</button>
			{/if}
		{/if}

		{#if draft}
			<form
				class="mt-4 space-y-4 border-t border-gray-100 pt-4"
				onsubmit={(e) => {
					e.preventDefault();
					void save();
				}}
			>
				<h3 class="font-semibold">{editingId ? 'Editar atendente' : 'Novo atendente'}</h3>
				<label class="block text-sm font-medium">
					Usuário do Pipedrive
					<select
						class={input}
						value={draft.pipedrive_user_id || ''}
						onchange={(e) => pickUser(Number(e.currentTarget.value))}
					>
						<option value="">Escolha quem recebe os negócios</option>
						{#each users as u (u.id)}<option value={u.id}>{u.name}</option>{/each}
					</select>
					{#if usersError}
						<span class="mt-1 block text-xs font-normal text-red-700">
							Não foi possível ler os usuários. Confira se o Pipedrive está conectado.
						</span>
					{/if}
				</label>
				<div class="grid gap-3 sm:grid-cols-2">
					<label class="block text-sm font-medium">
						Nome
						<input class={input} bind:value={draft.name} maxlength="120" />
					</label>
					<label class="block text-sm font-medium">
						E-mail do Google
						<input class={input} type="email" bind:value={draft.email} />
						<span class="mt-1 block text-xs font-normal text-gray-500">
							A conta cuja agenda será consultada.
						</span>
					</label>
				</div>

				<fieldset class="space-y-2">
					<legend class="text-sm font-medium">Horários de atendimento</legend>
					{#each WEEKDAYS as { key, label } (key)}
						{@const ranges = draft.hours[key] ?? []}
						<div class="flex flex-wrap items-start gap-x-3 gap-y-1 text-sm">
							<label class="flex min-h-9 w-28 items-center gap-2">
								<input
									type="checkbox"
									checked={ranges.length > 0}
									onchange={(e) => setDay(key, e.currentTarget.checked)}
									class="rounded border-gray-300 text-brand-800"
								/>
								{label}
							</label>
							<div class="space-y-1">
								{#each ranges as r, i (i)}
									<div class="flex flex-wrap items-center gap-2">
										<input
											type="time"
											aria-label="{label}: início"
											bind:value={r[0]}
											class="rounded-lg border-gray-300 text-sm"
										/>
										<span aria-hidden="true">às</span>
										<input
											type="time"
											aria-label="{label}: fim"
											bind:value={r[1]}
											class="rounded-lg border-gray-300 text-sm"
										/>
										<button
											type="button"
											class={btnSmall}
											aria-label="Remover faixa de {label}"
											onclick={() => draft?.hours[key].splice(i, 1)}
										>
											Remover
										</button>
									</div>
								{/each}
								{#if ranges.length}
									<div class="flex flex-wrap gap-2">
										<button
											type="button"
											class={btnSmall}
											onclick={() => draft?.hours[key].push(['14:00', '18:00'])}
										>
											+ Outra faixa
										</button>
										<button
											type="button"
											class={btnSmall}
											onclick={() => draft && (draft.hours = copyHoursToWeekdays(draft.hours, key))}
										>
											Copiar para os outros dias úteis
										</button>
									</div>
								{/if}
							</div>
						</div>
					{/each}
					{#if hoursProblem}<p role="alert" class="text-sm text-red-700">{hoursProblem}</p>{/if}
				</fieldset>

				<label class="flex items-center gap-2 text-sm">
					<input
						type="checkbox"
						bind:checked={draft.active}
						class="rounded border-gray-300 text-brand-800"
					/>
					Ativo (recebe reuniões)
				</label>

				{#if errors.length}
					<ul role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
						{#each errors as e, i (i)}<li>{e}</li>{/each}
					</ul>
				{/if}
				<div class="flex gap-2">
					<button
						type="submit"
						class={btnPrimary}
						disabled={saving || !!hoursProblem || !draft.pipedrive_user_id || !draft.name.trim()}
					>
						{saving ? 'Salvando…' : 'Salvar'}
					</button>
					<button type="button" class={btnSecondary} onclick={() => (draft = null)}>
						Cancelar
					</button>
				</div>
			</form>
		{/if}
	</div>
</section>
