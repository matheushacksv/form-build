<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api, ApiError } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import { roleName, type User } from '#lib/team.ts';
	let token = '';
	let info = $state<{ name: string; role: User['role'] }>();
	let error = $state('');
	let busy = $state(false);
	let name = $state('');
	let email = $state('');
	let password = $state('');
	const field = 'mt-1 w-full rounded-lg border-gray-300 text-sm';
	function handleError(e: unknown) {
		if (e instanceof ApiError) {
			if (e.status === 409) return 'Este e-mail já tem uma conta. Use outro e-mail.';
			if (e.status === 400)
				return 'Confira os dados e a senha. Use pelo menos 8 caracteres e até 72 bytes.';
			if (e.status === 404)
				return 'Este convite expirou, foi revogado ou já foi usado. Peça outro link ao administrador.';
		}
		return 'Não foi possível verificar o convite. Tente novamente.';
	}
	onMount(() => {
		token = location.hash.slice(1);
		if (!token) {
			error = 'Link incompleto. Peça outro convite.';
			return;
		}
		api<typeof info>('/invites/preview', { method: 'POST', body: JSON.stringify({ token }) })
			.then((data) => (info = data))
			.catch((e) => (error = handleError(e)));
	});
	async function join(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			await auth.acceptInvite(token, name.trim(), email.trim(), password);
			await goto(resolve('/(app)'), { replace: true });
		} catch (e) {
			error = handleError(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Convite para a equipe · Formulários</title></svelte:head>
<main class="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-10">
	<div class="w-full max-w-sm space-y-4 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
		<h1 class="text-2xl font-semibold break-words">
			{info ? 'Entrar em ' + info.name : 'Convite para a equipe'}
		</h1>
		{#if info}
			<p class="text-sm text-gray-600">
				Crie sua conta de {roleName(info.role).toLowerCase()} para acessar os formulários e respostas
				da equipe.
			</p>
			{#if auth.isLoggedIn}<p class="text-sm text-amber-800">
					Você já está conectado. Criar esta conta trocará a sessão neste navegador.
				</p>{/if}
			<form onsubmit={join} class="space-y-4 text-sm">
				<label class="block">
					Nome<input required autocomplete="name" class={field} bind:value={name} />
				</label>
				<label class="block">
					E-mail<input
						required
						type="email"
						autocomplete="email"
						class={field}
						bind:value={email}
					/>
				</label>
				<label class="block">
					Senha (mínimo 8 caracteres)<input
						required
						type="password"
						minlength="8"
						autocomplete="new-password"
						class={field}
						bind:value={password}
					/>
				</label>
				<button
					disabled={busy || !name.trim()}
					class="w-full rounded-lg bg-brand-600 py-2 font-medium text-white hover:bg-brand-700 disabled:opacity-50"
				>
					{busy ? 'Entrando…' : 'Criar conta e entrar'}
				</button>
			</form>
		{:else if !error}<p>Verificando convite…</p>{/if}
		{#if error}<p role="alert" class="text-sm text-red-700">{error}</p>{/if}
	</div>
</main>
