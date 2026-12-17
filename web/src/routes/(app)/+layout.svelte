<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import logo from '#lib/assets/logo-grupo-enriquecedor.webp';
	import type { LayoutProps } from './$types';

	type User = { id: string; name: string; email: string };

	let { children }: LayoutProps = $props();
	let user = $state<User | null>(null);

	// Sessions renew themselves while the app is open or comes back to the screen, so
	// people are not asked to log in again (only after ~30 days away).
	$effect(() => {
		const renew = () => void auth.renew();
		const onVisible = () => {
			if (document.visibilityState === 'visible') renew();
		};
		const onStorage = (e: StorageEvent) => {
			if (e.key === 'auth' || e.key === null) auth.syncFromStorage();
		};
		renew();
		const timer = setInterval(renew, 30 * 60 * 1000);
		document.addEventListener('visibilitychange', onVisible);
		window.addEventListener('storage', onStorage);
		return () => {
			clearInterval(timer);
			document.removeEventListener('visibilitychange', onVisible);
			window.removeEventListener('storage', onStorage);
		};
	});

	// Every page in (app) requires a session.
	$effect(() => {
		if (!auth.isLoggedIn) {
			void goto(resolve('/login'), { replaceState: true });
			return;
		}
		api<User>('/auth/me')
			.then((u) => (user = u))
			.catch(() => {
				// 401 already logs out via api(); this effect then redirects to /login.
			});
	});
</script>

{#if auth.isLoggedIn}
	<div class="min-h-screen bg-gray-50">
		<header class="sticky top-0 z-40 border-b border-[#202620] bg-black">
			<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
				<a href={resolve('/(app)')} class="flex items-center gap-3">
					<img src={logo} alt="Grupo Enriquecedor" width="184" height="24" class="h-6 w-auto" />
					<span
						class="hidden border-l border-[#344337] pl-3 text-sm font-medium text-[#dee7e0] sm:inline"
					>
						Formulários
					</span>
				</a>
				<div class="flex items-center gap-3 text-sm">
					{#if user}<span class="hidden text-[#b7c3b9] sm:inline">{user.name}</span>{/if}
					<a
						href={resolve('/(app)/settings')}
						class="rounded-lg px-3 py-1.5 font-medium text-[#dee7e0] hover:text-brand-600"
					>
						Configurações
					</a>
					<button
						onclick={() => auth.logout()}
						class="rounded-lg border border-[#344337] px-3 py-1.5 font-medium text-[#dee7e0] hover:border-brand-600 hover:text-brand-600"
					>
						Sair
					</button>
				</div>
			</div>
		</header>
		{@render children()}
	</div>
{/if}
