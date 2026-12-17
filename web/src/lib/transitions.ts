// Entrance animation for form steps and screens, chosen in the theme (Theme.transition).
import { cubicOut } from 'svelte/easing';
import type { ThemeTransition } from './design.ts';

export interface StepInParams {
	kind: ThemeTransition;
	/** 1 = moving forward, -1 = going back (only 'side' uses it). */
	dir?: number;
	/** prefers-reduced-motion: no animation whatever the theme says. */
	reduce?: boolean;
}

/** CSS for progress t (0 = start, 1 = end); '' when there is nothing to animate. */
export function stepCss(kind: ThemeTransition, t: number, dir = 1): string {
	const u = 1 - t;
	switch (kind) {
		case 'up':
			return `opacity:${t};transform:translateY(${u * 14}px)`;
		case 'side':
			return `opacity:${t};transform:translateX(${u * 28 * dir}px)`;
		case 'fade':
			return `opacity:${t}`;
		case 'zoom':
			return `opacity:${t};transform:scale(${0.95 + 0.05 * t})`;
		default:
			return '';
	}
}

export function stepIn(_node: Element, { kind, dir = 1, reduce = false }: StepInParams) {
	const off = reduce || kind === 'none';
	return {
		duration: off ? 0 : kind === 'fade' ? 300 : 260,
		easing: cubicOut,
		css: (t: number) => stepCss(kind, t, dir)
	};
}

export const prefersReducedMotion = () =>
	typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
