<script lang="ts">
	import type { Settings } from '#lib/design.ts';
	import { progressPhrase } from '#lib/progress.ts';

	// Progress at the top of each step: plain bar, a character on a track or a piggy bank.
	let {
		step,
		total,
		settings,
		unit
	}: {
		/** 1-based. */
		step: number;
		total: number;
		settings: Settings;
		/** "Etapa" or "Pergunta". */
		unit: string;
	} = $props();
	let percent = $derived(Math.round((step / Math.max(total, 1)) * 100));
	let label = $derived(`${unit} ${step} de ${total}`);
	let style = $derived(settings.progress_style);
	let emoji = $derived(settings.progress_emoji?.trim() || '🚀');
	let phrase = $derived(settings.progress_phrases ? progressPhrase(step, total) : '');

	// The coin drops again each time the step goes up.
	let coinRun = $state(0);
	let lastStep = 0;
	$effect(() => {
		if (step > lastStep && lastStep > 0) coinRun++;
		lastStep = step;
	});
</script>

{#snippet bar()}
	<div
		class="h-1.5 overflow-hidden rounded-full bg-(--fb-track)"
		role="progressbar"
		aria-label="Progresso"
		aria-valuemin={0}
		aria-valuemax={100}
		aria-valuenow={percent}
	>
		<div
			class="h-full rounded-full bg-(--fb-primary) transition-[width] duration-500 ease-out"
			style="width: {percent}%"
		></div>
	</div>
{/snippet}

<div class="flex flex-col gap-2" data-style={style}>
	{#if style === 'piggy'}
		<div
			class="flex items-center gap-3"
			role="progressbar"
			aria-label="Progresso"
			aria-valuemin={0}
			aria-valuemax={100}
			aria-valuenow={percent}
		>
			<div class="relative h-[72px] w-[84px] shrink-0" aria-hidden="true">
				{#key coinRun}
					{#if coinRun > 0}<span class="fb-coin absolute top-0 left-[34px] size-3.5"></span>{/if}
				{/key}
				<svg viewBox="0 0 84 72" class="absolute inset-0 size-full" fill="none">
					<defs>
						<clipPath id="fb-pig-body">
							<ellipse cx="38" cy="44" rx="28" ry="22" />
						</clipPath>
					</defs>
					<!-- ears, legs, tail and snout -->
					<path d="M47 25 L57 11 L61 32 Z" fill="var(--fb-primary)" />
					<rect x="22" y="58" width="9" height="12" rx="3" fill="var(--fb-primary)" />
					<rect x="46" y="58" width="9" height="12" rx="3" fill="var(--fb-primary)" />
					<path d="M11 42 Q1 40 5 31" stroke="var(--fb-primary)" stroke-width="3" />
					<rect x="60" y="38" width="18" height="14" rx="6" fill="var(--fb-primary)" />
					<ellipse cx="38" cy="44" rx="28" ry="22" fill="var(--fb-track)" />
					<rect
						x="0"
						y={66 - (44 * percent) / 100}
						width="84"
						height="44"
						fill="var(--fb-primary)"
						clip-path="url(#fb-pig-body)"
						style="transition: y 500ms ease-out"
					/>
					<ellipse cx="38" cy="44" rx="28" ry="22" stroke="var(--fb-primary)" stroke-width="2.5" />
					<rect x="30" y="21" width="16" height="3.5" rx="1.75" fill="var(--fb-bg)" />
					<circle cx="58" cy="36" r="2.5" fill="var(--fb-text)" />
				</svg>
			</div>
			<div class="flex flex-col text-xs text-(--fb-muted)">
				<span>{label}</span>
				<span class="text-lg font-bold text-(--fb-text) tabular-nums">{percent}%</span>
			</div>
		</div>
	{:else if style === 'runner'}
		<div class="flex items-center justify-between text-xs text-(--fb-muted)">
			<span>{label}</span>
			<span>{percent}%</span>
		</div>
		<div class="relative pt-6">
			<div
				class="absolute top-0 text-xl leading-none transition-[left] duration-500 ease-out"
				style="left: {percent}%; transform: translateX(-{percent}%)"
				aria-hidden="true"
			>
				{emoji}
			</div>
			{#if percent < 100}
				<span class="absolute -top-0.5 right-0 text-sm leading-none" aria-hidden="true">🏁</span>
			{/if}
			{@render bar()}
		</div>
	{:else}
		<div class="flex items-center justify-between text-xs text-(--fb-muted)">
			<span>{label}</span>
			<span>{percent}%</span>
		</div>
		{@render bar()}
	{/if}
	{#if settings.progress_phrases && total >= 3}
		<p class="min-h-4 text-xs font-medium text-(--fb-text)" aria-live="polite">{phrase}</p>
	{/if}
</div>

<style>
	.fb-coin {
		border-radius: 9999px;
		background: #fbbf24;
		border: 2px solid #d97706;
		animation: fb-coin-drop 600ms ease-in both;
	}
	@keyframes fb-coin-drop {
		from {
			transform: translateY(-4px);
			opacity: 1;
		}
		70% {
			opacity: 1;
		}
		to {
			transform: translateY(26px);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fb-coin {
			display: none;
		}
	}
</style>
