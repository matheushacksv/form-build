<script lang="ts">
	import './layout.css';
	import favicon from '#lib/assets/favicon.svg';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import Toaster from '#lib/components/Toaster.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{@render children()}

<ConfirmDialog />
<Toaster />
