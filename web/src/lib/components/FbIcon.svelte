<script lang="ts">
	// Tiny stroke icons for the public form (lucide paths).
	let {
		name,
		class: klass = 'size-5'
	}: { name: 'arrow-right' | 'arrow-left' | 'check' | 'lock' | 'whatsapp'; class?: string } =
		$props();

	const paths = {
		'arrow-right': 'M5 12h14M13 5l7 7-7 7',
		'arrow-left': 'M19 12H5M11 19l-7-7 7-7',
		check: 'M20 6 9 17l-5-5',
		whatsapp:
			'M7.9 20A9 9 0 1 0 4 16.1L2 22zM9 10a5 5 0 0 0 5 5l1.5-1.5-2-1-1 .5a3 3 0 0 1-1.5-1.5l.5-1-1-2z',
		lock: 'M7 11V7a5 5 0 0 1 10 0v4M5 11h14v10H5z'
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
