<script lang="ts">
	import { onMount } from 'svelte';
	import { prefersReducedMotion } from '#lib/transitions.ts';

	// One short burst of CSS pieces; removes itself when done and never plays with reduced motion.
	const COLORS = [
		'var(--fb-primary)',
		'var(--fb-primary)',
		'var(--fb-primary)',
		'#f59e0b',
		'#ec4899',
		'#10b981',
		'#3b82f6'
	];
	const pieces = Array.from({ length: 40 }, (_, i) => ({
		left: Math.random() * 100,
		drift: Math.round((Math.random() - 0.5) * 160),
		spin: Math.round(360 + Math.random() * 720),
		delay: Math.random() * 0.5,
		duration: 1.8 + Math.random() * 0.7,
		color: COLORS[i % COLORS.length],
		round: i % 3 === 0
	}));

	let visible = $state(!prefersReducedMotion());

	// The form card has a backdrop filter, which would trap (and clip) a fixed element:
	// play from <body>, keeping the theme color that is only defined inside the form.
	function toBody(node: HTMLElement) {
		const primary = getComputedStyle(node).getPropertyValue('--fb-primary');
		document.body.append(node);
		node.style.setProperty('--fb-primary', primary);
	}

	onMount(() => {
		const timer = setTimeout(() => (visible = false), 2600);
		return () => clearTimeout(timer);
	});
</script>

{#if visible}
	<div use:toBody aria-hidden="true" class="pointer-events-none fixed inset-0 z-50 overflow-hidden">
		{#each pieces as p, i (i)}
			<span
				class="fb-confetti absolute -top-3 h-3 w-2 {p.round ? 'rounded-full' : 'rounded-[1px]'}"
				style:left="{p.left}%"
				style:background={p.color}
				style:--drift="{p.drift}px"
				style:--spin="{p.spin}deg"
				style:animation-delay="{p.delay}s"
				style:animation-duration="{p.duration}s"
			></span>
		{/each}
	</div>
{/if}

<style>
	.fb-confetti {
		animation-name: fb-confetti-fall;
		animation-timing-function: ease-in;
		animation-fill-mode: both;
	}
	@keyframes fb-confetti-fall {
		to {
			transform: translate(var(--drift), 105vh) rotate(var(--spin));
			opacity: 0.6;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fb-confetti {
			display: none;
		}
	}
</style>
