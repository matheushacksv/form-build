<script lang="ts">
	// Wheel whose segments all show the same 🎁; spinning only adds suspense.
	let { reduce, onfinish }: { reduce: boolean; onfinish: () => void } = $props();

	const SEGMENTS = 8;
	const SPIN_MS = 3000;
	let angle = $state(0);
	let spinning = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;

	function spin() {
		if (spinning) return;
		if (reduce) {
			onfinish();
			return;
		}
		spinning = true;
		angle += 360 * 4 + Math.floor(Math.random() * 360);
		timer = setTimeout(onfinish, SPIN_MS);
	}

	$effect(() => () => clearTimeout(timer));

	const slice = (i: number) => {
		const a = (360 / SEGMENTS) * i;
		const b = a + 360 / SEGMENTS;
		const pt = (d: number, r: number) =>
			`${50 + r * Math.sin((d * Math.PI) / 180)},${50 - r * Math.cos((d * Math.PI) / 180)}`;
		return `M50,50 L${pt(a, 48)} A48,48 0 0 1 ${pt(b, 48)} Z`;
	};
	const icon = (i: number) => {
		const d = ((360 / SEGMENTS) * (i + 0.5) * Math.PI) / 180;
		return { x: 50 + 33 * Math.sin(d), y: 50 - 33 * Math.cos(d) };
	};
</script>

<div class="flex flex-col items-center gap-4">
	<div class="relative size-56 max-w-full">
		<div
			class="absolute -top-1 left-1/2 z-10 size-0 -translate-x-1/2 border-x-[10px] border-t-[18px] border-x-transparent border-t-(--fb-text)"
			aria-hidden="true"
		></div>
		<svg
			viewBox="0 0 100 100"
			class="size-full drop-shadow-md"
			style="transform: rotate({angle}deg); transition: {spinning
				? `transform ${SPIN_MS}ms cubic-bezier(0.17, 0.67, 0.2, 1)`
				: 'none'}"
			aria-hidden="true"
		>
			{#each Array.from({ length: SEGMENTS }, (_, i) => i) as i (i)}
				<path
					d={slice(i)}
					fill="var(--fb-primary)"
					fill-opacity={i % 2 ? 0.55 : 1}
					stroke="var(--fb-bg)"
					stroke-width="0.8"
				/>
				<text
					x={icon(i).x}
					y={icon(i).y}
					font-size="9"
					text-anchor="middle"
					dominant-baseline="central"
					transform="rotate({(360 / SEGMENTS) * (i + 0.5)} {icon(i).x} {icon(i).y})"
				>
					🎁
				</text>
			{/each}
			<circle
				cx="50"
				cy="50"
				r="5"
				fill="var(--fb-bg)"
				stroke="var(--fb-primary)"
				stroke-width="1.5"
			/>
		</svg>
	</div>
	<button
		type="button"
		class="min-h-11 cursor-pointer rounded-(--fb-radius) bg-(--fb-primary) px-8 text-base font-semibold text-(--fb-on-primary) transition hover:brightness-110 focus-visible:ring-2 focus-visible:ring-(--fb-primary-ring) focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60"
		disabled={spinning}
		onclick={spin}
	>
		{spinning ? 'Girando…' : 'Girar'}
	</button>
</div>
