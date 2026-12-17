<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import logo from '#lib/assets/logo-grupo-enriquecedor.webp';

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let loading = $state(false);

	// Only allow same-site paths, so ?redirect= cannot send users to another site.
	function redirectTarget(): string {
		const target = page.url.searchParams.get('redirect') ?? '/';
		return target.startsWith('/') && !target.startsWith('//') ? target : '/';
	}

	function goBack() {
		// Target is validated by redirectTarget() to be a same-site path.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		return goto(redirectTarget(), { replaceState: true });
	}

	if (auth.isLoggedIn) void goBack();

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		loading = true;
		try {
			await auth.login(email.trim(), password);
			await goBack();
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) error = 'Email ou senha inválidos.';
			else if (err instanceof ApiError && err.status === 400)
				error = 'Informe um email válido e a senha.';
			else error = 'Não foi possível entrar agora. Tente novamente.';
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Entrar · Formulários · Grupo Enriquecedor</title>
</svelte:head>

<header class="border-b border-[#202620] bg-black">
	<div class="mx-auto flex h-16 max-w-6xl items-center px-4">
		<img src={logo} alt="Grupo Enriquecedor" width="184" height="24" class="h-6 w-auto" />
	</div>
</header>

<main class="flex min-h-[calc(100vh-4rem)] items-center justify-center px-4 py-12">
	<div class="w-full max-w-sm">
		<p
			class="flex items-center justify-center gap-2.5 text-xs font-bold tracking-[0.115em] text-brand-800 uppercase before:h-0.5 before:w-5 before:bg-brand-600"
		>
			Formulários
		</p>
		<h1 class="mt-3 mb-6 text-center text-3xl font-semibold tracking-tight text-gray-900">
			Entrar
		</h1>

		<form
			onsubmit={submit}
			class="space-y-4 rounded-[14px] border border-gray-200 bg-white p-6 shadow-[0_16px_45px_rgba(0,0,0,0.09)]"
			novalidate
		>
			<div>
				<label for="email" class="mb-1 block text-sm font-medium text-gray-700">Email</label>
				<input
					id="email"
					type="email"
					autocomplete="email"
					required
					bind:value={email}
					class="w-full rounded-lg border-gray-300 focus:border-brand-500 focus:ring-brand-500"
				/>
			</div>

			<div>
				<label for="password" class="mb-1 block text-sm font-medium text-gray-700">Senha</label>
				<input
					id="password"
					type="password"
					autocomplete="current-password"
					required
					bind:value={password}
					class="w-full rounded-lg border-gray-300 focus:border-brand-500 focus:ring-brand-500"
				/>
			</div>

			{#if error}
				<p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
			{/if}

			<button
				type="submit"
				disabled={loading || !email || !password}
				class="min-h-12 w-full rounded-[10px] bg-brand-600 px-4 py-2.5 font-bold text-white shadow-[0_7px_18px_rgba(23,184,103,0.1)] transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
			>
				{loading ? 'Entrando…' : 'Entrar'}
			</button>
		</form>
	</div>
</main>
