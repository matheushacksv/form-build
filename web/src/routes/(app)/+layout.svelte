<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import type { LayoutProps } from './$types';

	type User = { id: string; name: string; email: string };

	let { children }: LayoutProps = $props();
	let user = $state<User | null>(null);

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
		<header class="border-b border-gray-200 bg-white">
			<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
				<a href={resolve('/(app)')} class="font-semibold text-gray-900">Form Builder</a>
				<div class="flex items-center gap-3 text-sm">
					{#if user}<span class="text-gray-600">{user.name}</span>{/if}
					<button
						onclick={() => auth.logout()}
						class="rounded-lg border border-gray-300 px-3 py-1.5 hover:bg-gray-100"
					>
						Sair
					</button>
				</div>
			</div>
		</header>
		{@render children()}
	</div>
{/if}
