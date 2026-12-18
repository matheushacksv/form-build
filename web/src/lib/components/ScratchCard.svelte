<script lang="ts">
	// Gift text under a canvas cover; scratching erases it. At ~45% it clears and finishes once.
	let { text, onfinish }: { text: string; onfinish: () => void } = $props();

	const THRESHOLD = 0.45;
	let box = $state<HTMLDivElement>();
	let canvas = $state<HTMLCanvasElement>();
	let drawing = false;
	let done = false;
	let last: { x: number; y: number } | null = null;
	let erased = 0;

	function paint() {
		if (!box || !canvas || done) return;
		const dpr = window.devicePixelRatio || 1;
		const w = box.clientWidth;
		const h = box.clientHeight;
		canvas.width = Math.max(1, Math.round(w * dpr));
		canvas.height = Math.max(1, Math.round(h * dpr));
		const ctx = canvas.getContext('2d');
		if (!ctx) return;
		ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
		ctx.globalCompositeOperation = 'source-over';
		// Theme color from the --fb-primary variable, in tones of one hue.
		const base = getComputedStyle(canvas).color;
		const g = ctx.createLinearGradient(0, 0, w, h);
		g.addColorStop(0, base);
		g.addColorStop(0.5, 'rgba(255,255,255,0.55)');
		g.addColorStop(1, base);
		ctx.fillStyle = base;
		ctx.fillRect(0, 0, w, h);
		ctx.fillStyle = g;
		ctx.fillRect(0, 0, w, h);
		ctx.fillStyle = 'rgba(255,255,255,0.18)';
		for (let i = 0; i < w; i += 6) ctx.fillRect(i, 0, 1, h);
		ctx.font = '600 15px system-ui, sans-serif';
		ctx.textAlign = 'center';
		ctx.textBaseline = 'middle';
		ctx.fillStyle = 'rgba(0,0,0,0.75)';
		ctx.fillText('Raspe aqui', w / 2, h / 2);
		erased = 0;
	}

	$effect(() => {
		if (!box) return;
		void text;
		paint();
		const ro = new ResizeObserver(paint);
		ro.observe(box);
		return () => ro.disconnect();
	});

	function pos(e: PointerEvent) {
		const r = canvas!.getBoundingClientRect();
		return { x: e.clientX - r.left, y: e.clientY - r.top };
	}

	function erase(e: PointerEvent) {
		const ctx = canvas?.getContext('2d');
		if (!ctx || !canvas) return;
		const p = pos(e);
		ctx.globalCompositeOperation = 'destination-out';
		ctx.lineCap = 'round';
		ctx.lineJoin = 'round';
		ctx.lineWidth = 36;
		ctx.beginPath();
		ctx.moveTo(last?.x ?? p.x, last?.y ?? p.y);
		ctx.lineTo(p.x + 0.01, p.y);
		ctx.stroke();
		last = p;
	}

	// Share of cleared pixels, sampled on a coarse grid to stay cheap.
	function clearedShare(): number {
		const ctx = canvas?.getContext('2d');
		if (!ctx || !canvas) return 0;
		const { width, height } = canvas;
		const data = ctx.getImageData(0, 0, width, height).data;
		let clear = 0;
		let total = 0;
		const gap = Math.max(1, Math.round(Math.min(width, height) / 24));
		for (let y = 0; y < height; y += gap) {
			for (let x = 0; x < width; x += gap) {
				total++;
				if (data[(y * width + x) * 4 + 3] < 128) clear++;
			}
		}
		return total ? clear / total : 0;
	}

	function finish() {
		if (done) return;
		done = true;
		onfinish();
	}

	function down(e: PointerEvent) {
		if (done) return;
		drawing = true;
		last = null;
		canvas?.setPointerCapture(e.pointerId);
		erase(e);
	}

	function move(e: PointerEvent) {
		if (!drawing || done) return;
		erase(e);
		erased++;
		if (erased % 6 === 0 && clearedShare() >= THRESHOLD) finish();
	}

	function up() {
		if (!drawing) return;
		drawing = false;
		last = null;
		if (!done && clearedShare() >= THRESHOLD) finish();
	}
</script>

<div
	bind:this={box}
	class="relative w-full overflow-hidden rounded-(--fb-radius) border border-(--fb-primary) bg-(--fb-primary-soft)"
>
	<p
		class="px-4 py-8 text-lg leading-relaxed font-semibold [overflow-wrap:anywhere] whitespace-pre-line text-(--fb-text) select-none"
		aria-hidden="true"
	>
		{text}
	</p>
	<canvas
		bind:this={canvas}
		class="absolute inset-0 size-full cursor-crosshair touch-none text-(--fb-primary)"
		aria-hidden="true"
		onpointerdown={down}
		onpointermove={move}
		onpointerup={up}
		onpointercancel={up}
	></canvas>
</div>
