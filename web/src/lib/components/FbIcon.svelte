<script lang="ts">
	// Tiny stroke icons for the public form (lucide paths).
	let {
		name,
		class: klass = 'size-5'
	}: { name: 'arrow-right' | 'arrow-left' | 'check'; class?: string } = $props();

	const paths = {
		'arrow-right': 'M5 12h14M13 5l7 7-7 7',
		'arrow-left': 'M19 12H5M11 19l-7-7 7-7',
		check: 'M20 6 9 17l-5-5'
	};
</script>

<svg
	aria-hidden="true"
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width="2"
	stroke-linecap="round"
	stroke-linejoin="round"
	class="shrink-0 {klass}"
>
	<path d={paths[name]} />
</svg>
