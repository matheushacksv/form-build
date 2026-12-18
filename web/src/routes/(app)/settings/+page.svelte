<script lang="ts">
	import { currentUser } from '#lib/team.ts';
	const viewer = currentUser();
	const admin = $derived(viewer()?.role === 'admin');

	import { api } from '#lib/api.ts';
	import { confirmDialog, toast } from '#lib/feedback.svelte.ts';
	import { accountStatusText, connectError, tokenTail } from '#lib/integrations.ts';
	import type { PipedriveAccount } from '#lib/integrations.ts';

	import BookingSellers from '#lib/components/BookingSellers.svelte';
	import Team from '#lib/components/Team.svelte';
	const path = '/me/integrations/pipedrive';
	let account = $state<PipedriveAccount | null>(null);
	let loading = $state(true);
	let loadFailed = $state(false);
	let token = $state('');
	let replacing = $state(false);
	let busy = $state(false);
	let error = $state('');

	const showForm = $derived(!account?.connected || replacing);
	const btnPrimary =
		'rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50';
	const btnSecondary =
		'rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50';

	$effect(() => {
		if (!admin) return;
		api<PipedriveAccount>(path)
			.then((a) => (account = a))
			.catch(() => (loadFailed = true))
			.finally(() => (loading = false));
	});

	async function connect(e: SubmitEvent) {
		e.preventDefault();
		if (!token.trim()) return;
		busy = true;
		error = '';
		try {
			account = await api<PipedriveAccount>(path, {
				method: 'PUT',
				body: JSON.stringify({ api_token: token.trim() })
			});
			token = '';
			replacing = false;
			toast.success('Pipedrive conectado.');
		} catch (err) {
			error = connectError(err);
		} finally {
			busy = false;
		}
	}

	async function disconnect() {
		const ok = await confirmDialog({
			title: 'Desconectar o Pipedrive?',
			message: 'Os formulários com Pipedrive param de enviar leads até você conectar de novo.',
			confirmLabel: 'Desconectar',
			danger: true
		});
		if (!ok) return;
		busy = true;
		try {
			await api(path, { method: 'DELETE' });
			account = { ...account!, connected: false, token_last4: null };
			replacing = false;
			toast.success('Pipedrive desconectado.');
		} catch {
			toast.error('Não foi possível desconectar agora.');
		} finally {
			busy = false;
		}
	}
</script>

<main class="mx-auto max-w-3xl px-4 py-8">
	<h1 class="text-2xl font-semibold">Configurações</h1>
	<Team />{#if admin}<section class="mt-6 space-y-4">
			<h2 class="text-xl font-semibold">Integrações</h2>
			<div class="rounded-xl border border-gray-200 bg-white p-5">
				<h3 class="font-semibold">Pipedrive</h3>
				{#if loading}
					<p class="mt-2 text-sm text-gray-500">Carregando…</p>
				{:else if loadFailed}
					<p class="mt-2 text-sm text-red-700">Não foi possível carregar agora. Tente de novo.</p>
				{:else}
					{#if account?.connected}
						<p class="mt-2 text-sm font-medium text-green-700">{accountStatusText(account)}</p>
						<p class="mt-0.5 text-xs text-gray-500">Token {tokenTail(account.token_last4)}</p>
						{#if !replacing}
							<div class="mt-4 flex flex-wrap gap-2">
								<button type="button" class={btnSecondary} onclick={() => (replacing = true)}>
									Trocar token
								</button>
								<button
									type="button"
									class="{btnSecondary} text-red-700"
									disabled={busy}
									onclick={disconnect}
								>
									Desconectar
								</button>
							</div>
						{/if}
					{:else}
						<p class="mt-1 text-sm text-gray-500">
							Conecte uma vez e use em todos os formulários da empresa.
						</p>
					{/if}
					{#if showForm}
						<form class="mt-4" onsubmit={connect}>
							<label class="block text-sm font-medium">
								Token da API
								<input
									class="mt-1 w-full rounded-lg border-gray-300 text-sm"
									type="password"
									autocomplete="off"
									bind:value={token}
								/>
								<span class="mt-1 block text-xs font-normal text-gray-500">
									Onde encontro? Pipedrive → Configurações pessoais → API
								</span>
							</label>
							{#if error}<p class="mt-2 text-sm text-red-700">{error}</p>{/if}
							<div class="mt-3 flex gap-2">
								<button type="submit" class={btnPrimary} disabled={busy || !token.trim()}>
									{busy ? 'Conectando…' : 'Conectar'}
								</button>
								{#if replacing}
									<button
										type="button"
										class={btnSecondary}
										onclick={() => {
											replacing = false;
											token = '';
											error = '';
										}}
									>
										Cancelar
									</button>
								{/if}
							</div>
						</form>
					{/if}
				{/if}
			</div>
		</section>
		<BookingSellers />{/if}
</main>
