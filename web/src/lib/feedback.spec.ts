import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MAX_TOASTS, TOAST_MS, confirmDialog, confirmState, toast } from './feedback.svelte.ts';

describe('confirmDialog', () => {
	afterEach(() => confirmState.answer(false));

	it('resolves with the answer and closes', async () => {
		const p = confirmDialog({ title: 'Excluir?' });
		expect(confirmState.current?.title).toBe('Excluir?');
		confirmState.answer(true);
		await expect(p).resolves.toBe(true);
		expect(confirmState.current).toBeNull();
	});

	it('cancels the previous dialog when a new one opens', async () => {
		const first = confirmDialog({ title: 'A' });
		const second = confirmDialog({ title: 'B' });
		await expect(first).resolves.toBe(false);
		expect(confirmState.current?.title).toBe('B');
		confirmState.answer(true);
		await expect(second).resolves.toBe(true);
	});

	it('ignores answers with nothing open', () => {
		expect(() => confirmState.answer(true)).not.toThrow();
	});
});

describe('toast', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => {
		for (const t of [...toast.items]) toast.dismiss(t.id);
		vi.useRealTimers();
	});

	it('disappears after its timeout; errors stay longer', () => {
		toast.success('ok');
		toast.error('falhou');
		vi.advanceTimersByTime(TOAST_MS.success);
		expect(toast.items.map((t) => t.message)).toEqual(['falhou']);
		vi.advanceTimersByTime(TOAST_MS.error - TOAST_MS.success);
		expect(toast.items).toEqual([]);
	});

	it('keeps only the newest ones', () => {
		for (let i = 0; i <= MAX_TOASTS; i++) toast.info(`t${i}`);
		expect(toast.items).toHaveLength(MAX_TOASTS);
		expect(toast.items[0].message).toBe('t1');
	});

	it('dismisses by id', () => {
		const id = toast.info('x');
		toast.dismiss(id);
		expect(toast.items).toEqual([]);
	});
});
