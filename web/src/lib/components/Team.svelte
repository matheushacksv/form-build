<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import { currentUser, roleName, type User } from '#lib/team.ts';
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	type Role = User['role'];
	type TeamData = {
		name: string;
		members: User[];
		invites: { id: string; role: Role; expires_at: string }[];
	};
	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');
	let team = $state<TeamData>();
	let name = $state('');
	let role = $state<Role>('member');
	let link = $state('');
	let latest = $state('');
	let busy = $state(false);
	let failed = $state(false);
	const primary =
		'rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50';
	async function load() {
		failed = false;
		try {
			team = await api<TeamData>('/team');
			name = team.name;
			if (!team.invites.some((i) => i.id === latest)) link = '';
		} catch {
			failed = true;
		}
	}
	onMount(() => {
		void load();
	});
	async function change(path: string, method: string, body?: object) {
		busy = true;
		try {
			const result = await api<{ id: string; token: string } | undefined>('/team' + path, {
				method,
				body: JSON.stringify(body)
			});
			if (result) {
				latest = result.id;
				link = location.origin + '/convite#' + result.token;
				role = 'member';
			}
			await load();
		} catch {
			toast.error('Não foi possível atualizar a equipe. Tente novamente.');
		} finally {
			busy = false;
		}
	}
	async function remove(member: User) {
		if (
			await confirmDialog({
				title: 'Remover ' + member.name + '?',
				message: 'A pessoa perderá o acesso. Os formulários e as respostas continuarão na empresa.',
				danger: true,
				confirmLabel: 'Remover'
			})
		)
			await change('/members/' + member.id, 'DELETE');
	}
	async function copy() {
		try {
			await navigator.clipboard.writeText(link);
			toast.success('Link copiado.');
		} catch {
			toast.error('Selecione o link e copie manualmente.');
		}
	}
</script>

<section class="mt-6 space-y-4">
	<h2 class="text-xl font-semibold">Equipe</h2>
	{#if failed}<p>
			Erro ao carregar a equipe. <button class="underline" onclick={load}>Tentar novamente</button>
		</p>{/if}
	{#if team}
		<div class="space-y-4 rounded-xl border border-gray-200 bg-white p-5 text-sm">
			{#if admin}
				<form
					class="flex items-end gap-2"
					onsubmit={(e) => {
						e.preventDefault();
						void change('', 'PATCH', { name: name.trim() });
					}}
				>
					<label class="min-w-0 flex-1 font-medium">
						Empresa<input
							class="mt-1 w-full rounded-lg border-gray-300 text-sm"
							required
							maxlength="120"
							bind:value={name}
						/>
					</label>
					<button class={primary} disabled={busy || !name.trim() || name.trim() === team.name}>
						Salvar
					</button>
				</form>
			{:else}<h3 class="font-semibold">{team.name}</h3>{/if}
			<p class="text-gray-600">
				Todos da equipe podem criar, editar e publicar formulários e consultar as respostas.
			</p>
			<ul class="divide-y divide-gray-100">
				{#each team.members as member (member.id)}
					<li class="flex items-center justify-between gap-2 py-3">
						<div class="min-w-0 break-words">
							<strong>{member.name}</strong>
							{member.id === viewer()?.id ? '(você)' : ''} · {roleName(member.role)}
							<div class="text-gray-500">{member.email}</div>
						</div>
						{#if admin && member.id !== viewer()?.id}<button
								class="text-red-700"
								disabled={busy}
								onclick={() => remove(member)}
							>
								Remover
							</button>{/if}
					</li>
				{/each}
			</ul>
			{#if admin}
				<h3 class="font-semibold">Convidar alguém</h3>
				<div class="flex flex-wrap items-center gap-2">
					<select
						aria-label="Permissão do convite"
						class="rounded-lg border-gray-300 text-sm"
						bind:value={role}
					>
						<option value="member">Membro</option><option value="admin">Administrador</option>
					</select>
					<button
						class={primary}
						disabled={busy}
						onclick={() => change('/invites', 'POST', { role })}
					>
						Gerar link de convite
					</button>
				</div>
				{#if role === 'admin'}<p class="text-amber-800">
						Administradores podem remover pessoas, gerenciar integrações e excluir formulários e
						respostas.
					</p>{/if}
				<p class="text-gray-600">
					Quem tiver o link poderá entrar. Envie em particular. O link vale por 7 dias e funciona
					uma vez.
				</p>
				{#if link}
					<div class="flex gap-2">
						<input
							class="min-w-0 flex-1 rounded-lg border-gray-300 text-sm"
							aria-label="Link de convite"
							readonly
							value={link}
							onfocus={(e) => e.currentTarget.select()}
						/><button class={primary} onclick={copy}>Copiar</button>
					</div>
					<p class="text-gray-500">Copie agora. O link não aparecerá de novo ao sair desta tela.</p>
				{/if}
				{#if team.invites.length}
					<h3 class="font-semibold">Convites pendentes</h3>
					{#each team.invites as invite (invite.id)}
						<div class="flex justify-between gap-2">
							<span>
								{roleName(invite.role)} · expira em {new Date(invite.expires_at).toLocaleString(
									'pt-BR'
								)}
								{invite.id === latest ? '(novo)' : ''}
							</span><button
								class="text-red-700"
								disabled={busy}
								onclick={() => change('/invites/' + invite.id, 'DELETE')}
							>
								Revogar
							</button>
						</div>
					{/each}
				{/if}
			{/if}
		</div>
	{:else if !failed}<p>Carregando…</p>{/if}
</section>
