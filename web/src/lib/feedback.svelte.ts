// Global feedback: a confirmation modal and toasts. ConfirmDialog and Toaster,
// mounted once in the root layout, render this state.

export interface ConfirmOptions {
	title: string;
	message?: string;
	/** Confirm button text; defaults to "Confirmar". */
	confirmLabel?: string;
	cancelLabel?: string;
	/** Red confirm button, for destructive actions. Focus starts on Cancel. */
	danger?: boolean;
}

interface PendingConfirm extends ConfirmOptions {
	resolve: (ok: boolean) => void;
}

class ConfirmState {
	current = $state<PendingConfirm | null>(null);

	/** Resolves true on confirm, false on cancel, Esc or when another dialog replaces it. */
	ask(options: ConfirmOptions): Promise<boolean> {
		this.current?.resolve(false);
		return new Promise((resolve) => {
			this.current = { ...options, resolve };
		});
	}

	answer(ok: boolean) {
		const pending = this.current;
		if (!pending) return;
		this.current = null;
		pending.resolve(ok);
	}
}

export const confirmState = new ConfirmState();

/** Asks for confirmation in the global modal. */
export const confirmDialog = (options: ConfirmOptions) => confirmState.ask(options);

export type ToastKind = 'success' | 'error' | 'info';

export interface Toast {
	id: number;
	kind: ToastKind;
	message: string;
	/** Optional button, e.g. "Ver no mapa". */
	action?: { label: string; run: () => void };
}

/** Errors stay longer: they usually ask the user to do something. */
export const TOAST_MS: Record<ToastKind, number> = { success: 3500, info: 3500, error: 6000 };
export const MAX_TOASTS = 3;

class ToastState {
	items = $state<Toast[]>([]);
	#next = 1;
	#timers = new Map<number, ReturnType<typeof setTimeout>>();

	show(kind: ToastKind, message: string, action?: Toast['action']): number {
		const id = this.#next++;
		this.items.push({ id, kind, message, action });
		// Oldest go first when too many pile up.
		while (this.items.length > MAX_TOASTS) this.dismiss(this.items[0].id);
		this.#timers.set(
			id,
			setTimeout(() => this.dismiss(id), action ? TOAST_MS[kind] * 2 : TOAST_MS[kind])
		);
		return id;
	}

	dismiss(id: number) {
		clearTimeout(this.#timers.get(id));
		this.#timers.delete(id);
		this.items = this.items.filter((t) => t.id !== id);
	}

	success = (message: string, action?: Toast['action']) => this.show('success', message, action);
	error = (message: string) => this.show('error', message);
	info = (message: string) => this.show('info', message);
}

export const toast = new ToastState();

/** Copies text and reports the result in a toast. */
export async function copyText(text: string, done = 'Copiado.'): Promise<void> {
	try {
		await navigator.clipboard.writeText(text);
		toast.success(done);
	} catch {
		toast.error('Não foi possível copiar. Selecione o texto e copie manualmente.');
	}
}
