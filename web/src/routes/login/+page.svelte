<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';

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
	<title>Entrar · Form Builder</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
	<div class="w-full max-w-sm">
		<h1 class="mb-6 text-center text-2xl font-semibold text-gray-900">Entrar</h1>

		<form
			onsubmit={submit}
			class="space-y-4 rounded-xl border border-gray-200 bg-white p-6 shadow-sm"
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
					class="w-full rounded-lg border-gray-300 focus:border-indigo-500 focus:ring-indigo-500"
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
					class="w-full rounded-lg border-gray-300 focus:border-indigo-500 focus:ring-indigo-500"
				/>
			</div>

			{#if error}
				<p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
			{/if}

			<button
				type="submit"
				disabled={loading || !email || !password}
				class="w-full rounded-lg bg-indigo-600 px-4 py-2 font-medium text-white hover:bg-indigo-700 disabled:cursor-not-allowed disabled:opacity-50"
			>
				{loading ? 'Entrando…' : 'Entrar'}
			</button>
		</form>
	</div>
</main>
