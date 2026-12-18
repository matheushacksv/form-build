// Full-screen effects (models.Effect in app/internal/models/effect.go): a short reward
// for an answer, on entering a stage or on the final screen.

export type EffectKind = 'money' | 'emoji' | 'confetti' | 'fireworks';

export interface Effect {
	kind: EffectKind;
	/** kind 'emoji' only: what falls. */
	emoji?: string;
}

export const EFFECTS: { kind: EffectKind; label: string }[] = [
	{ kind: 'confetti', label: 'Confete' },
	{ kind: 'money', label: 'Chuva de dinheiro' },
	{ kind: 'emoji', label: 'Chuva de emoji' },
	{ kind: 'fireworks', label: 'Fogos' }
];

export const DEFAULT_EFFECT_EMOJI = '🎉';

/** API payload; undefined when there is no effect. */
export function cleanEffect(e: Effect | undefined): Effect | undefined {
	if (!e?.kind) return undefined;
	const emoji = e.emoji?.trim();
	return e.kind === 'emoji' && emoji ? { kind: e.kind, emoji } : { kind: e.kind };
}

/** Most pieces on screen at once and how long the whole effect may last. */
export const MAX_PIECES = 45;
export const MAX_DURATION_MS = 2500;
/** Firework sparks are tiny dots, and a burst needs many to read as one. */
export const MAX_SPARKS = 90;

export interface FallPiece {
	/** Start, % of the width. */
	left: number;
	/** Horizontal travel in px; for money also the sway. */
	drift: number;
	spin: number;
	delay: number;
	duration: number;
	/** 0..1, picks a color or size. */
	pick: number;
}

/** Random plan for falling pieces; delay + duration never pass MAX_DURATION_MS. */
export function fallPlan(
	count: number,
	rng: () => number = Math.random,
	maxDuration = MAX_DURATION_MS
): FallPiece[] {
	const n = Math.min(Math.max(0, Math.floor(count)), MAX_PIECES);
	const total = maxDuration / 1000;
	return Array.from({ length: n }, () => {
		const delay = rng() * 0.5;
		const duration = Math.min(1.8 + rng() * 0.7, total - delay);
		return {
			left: rng() * 100,
			drift: Math.round((rng() - 0.5) * 160),
			spin: Math.round(360 + rng() * 720),
			delay,
			duration,
			pick: rng()
		};
	});
}

export interface Burst {
	/** Center, % of the viewport. */
	x: number;
	y: number;
	delay: number;
	/** Distance in px and angle in degrees of each particle. */
	particles: { dx: number; dy: number }[];
}

/** 4 or 5 bursts at different places and moments, at most MAX_SPARKS particles in all. */
export function burstPlan(rng: () => number = Math.random): Burst[] {
	const bursts = rng() < 0.5 ? 4 : 5;
	const per = Math.floor(MAX_SPARKS / bursts);
	return Array.from({ length: bursts }, (_, b) => {
		const radius = 70 + rng() * 60;
		const offset = rng() * Math.PI;
		return {
			x: 15 + ((b + rng() * 0.8) / bursts) * 70,
			y: 15 + rng() * 40,
			delay: b * 0.32 + rng() * 0.1,
			particles: Array.from({ length: per }, (_, i) => {
				const a = offset + (i / per) * Math.PI * 2;
				const r = radius * (0.75 + rng() * 0.25);
				return { dx: Math.round(Math.cos(a) * r), dy: Math.round(Math.sin(a) * r) };
			})
		};
	});
}

const CONFETTI_COLORS = [
	'var(--fb-primary)',
	'var(--fb-primary)',
	'var(--fb-primary)',
	'#f59e0b',
	'#ec4899',
	'#10b981',
	'#3b82f6'
];

let layer: HTMLElement | undefined;
let timer: ReturnType<typeof setTimeout> | undefined;

function clearLayer() {
	clearTimeout(timer);
	layer?.remove();
	layer = undefined;
}

function piece(css: string, text?: string): HTMLElement {
	const el = document.createElement('span');
	el.style.cssText = `position:absolute;display:block;will-change:transform,opacity;${css}`;
	if (text) el.textContent = text;
	return el;
}

function fall(el: HTMLElement, frames: Keyframe[], p: { delay: number; duration: number }) {
	el.animate(frames, {
		delay: p.delay * 1000,
		duration: p.duration * 1000,
		easing: 'cubic-bezier(0.3, 0.3, 0.8, 0.9)',
		fill: 'both'
	});
}

function confetti(root: HTMLElement) {
	fallPlan(40).forEach((p, i) => {
		const color = CONFETTI_COLORS[i % CONFETTI_COLORS.length];
		const el = piece(
			`top:-12px;left:${p.left}%;width:8px;height:12px;background:${color};border-radius:${i % 3 === 0 ? '9999px' : '1px'}`
		);
		fall(
			el,
			[
				{ transform: 'translate(0,0) rotate(0deg)', opacity: 1 },
				{ transform: `translate(${p.drift}px,105vh) rotate(${p.spin}deg)`, opacity: 0.6 }
			],
			p
		);
		root.append(el);
	});
}

function money(root: HTMLElement) {
	fallPlan(26).forEach((p, i) => {
		const coin = i % 4 === 3;
		const el = coin
			? piece(
					'top:-40px;left:' +
						p.left +
						'%;width:18px;height:18px;border-radius:9999px;background:#fbbf24;border:2px solid #d97706;box-shadow:inset 0 0 0 2px #fcd34d'
				)
			: piece(
					`top:-40px;left:${p.left}%;width:48px;height:24px;border-radius:5px;background:#16a34a;border:2px solid #14532d;box-shadow:inset 0 0 0 2px #4ade80;color:#dcfce7;font:700 11px/20px system-ui,sans-serif;text-align:center`,
					'R$'
				);
		const sway = Math.round(p.drift / 2);
		const flip = coin ? 'rotateY' : 'rotateX';
		fall(
			el,
			[
				{ transform: `translate(0,0) ${flip}(0deg) rotate(0deg)`, opacity: 1, offset: 0 },
				{
					transform: `translate(${sway}px,35vh) ${flip}(${p.spin / 2}deg) rotate(${p.spin / 12}deg)`,
					opacity: 1,
					offset: 0.35
				},
				{
					transform: `translate(${-sway}px,70vh) ${flip}(${p.spin}deg) rotate(${-p.spin / 12}deg)`,
					opacity: 1,
					offset: 0.7
				},
				{
					transform: `translate(${sway}px,105vh) ${flip}(${p.spin * 1.5}deg) rotate(${p.spin / 12}deg)`,
					opacity: 0.8,
					offset: 1
				}
			],
			p
		);
		root.append(el);
	});
}

function emojis(root: HTMLElement, emoji: string) {
	fallPlan(28).forEach((p) => {
		const size = Math.round(20 + p.pick * 28);
		const el = piece(`top:-60px;left:${p.left}%;font-size:${size}px;line-height:1`, emoji);
		const sway = Math.round(p.drift / 3);
		fall(
			el,
			[
				{ transform: 'translate(0,0) rotate(-12deg)', opacity: 1, offset: 0 },
				{ transform: `translate(${sway}px,50vh) rotate(12deg)`, opacity: 1, offset: 0.5 },
				{ transform: `translate(${-sway}px,110vh) rotate(-12deg)`, opacity: 0.8, offset: 1 }
			],
			p
		);
		root.append(el);
	});
}

function fireworks(root: HTMLElement) {
	burstPlan().forEach((b, bi) => {
		b.particles.forEach((q, i) => {
			const color = CONFETTI_COLORS[(bi + i) % CONFETTI_COLORS.length];
			const el = piece(
				`left:${b.x}%;top:${b.y}%;width:7px;height:7px;margin:-3px 0 0 -3px;border-radius:9999px;background:${color}`
			);
			el.animate(
				[
					{ transform: 'translate(0,0) scale(1)', opacity: 1 },
					{
						transform: `translate(${q.dx * 0.9}px,${q.dy * 0.9}px) scale(1)`,
						opacity: 1,
						offset: 0.5
					},
					{ transform: `translate(${q.dx}px,${q.dy + 24}px) scale(0.4)`, opacity: 0, offset: 1 }
				],
				{
					delay: b.delay * 1000,
					duration: 1100,
					easing: 'cubic-bezier(0.1,0.7,0.3,1)',
					fill: 'both'
				}
			);
			root.append(el);
		});
	});
}

/**
 * Plays one effect over the whole page and cleans up after itself. Does nothing with
 * reduced motion; a new effect replaces the one still playing. `from` is any element
 * of the form, used to read the theme color.
 */
export function playEffect(effect: Effect | undefined, from?: Element | null): void {
	if (!effect?.kind || typeof document === 'undefined') return;
	if (typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches)
		return;
	clearLayer();
	// On <body>: the form card clips its content, and a step in transition would trap a fixed child.
	const root = document.createElement('div');
	root.setAttribute('aria-hidden', 'true');
	root.style.cssText = 'position:fixed;inset:0;pointer-events:none;z-index:50;overflow:hidden';
	const primary = from ? getComputedStyle(from).getPropertyValue('--fb-primary').trim() : '';
	if (primary) root.style.setProperty('--fb-primary', primary);
	else root.style.setProperty('--fb-primary', '#6366f1');
	if (effect.kind === 'confetti') confetti(root);
	else if (effect.kind === 'money') money(root);
	else if (effect.kind === 'emoji') emojis(root, effect.emoji?.trim() || DEFAULT_EFFECT_EMOJI);
	else if (effect.kind === 'fireworks') fireworks(root);
	else return;
	document.body.append(root);
	layer = root;
	timer = setTimeout(clearLayer, MAX_DURATION_MS + 100);
}
