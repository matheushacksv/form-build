import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { api } from '#lib/api.ts';
import { toast } from '#lib/feedback.svelte.ts';
import type { Form } from '#lib/forms.ts';

/** Duplicates a form and opens the copy in the builder. Returns false on failure. */
export async function duplicateForm(id: string): Promise<boolean> {
	try {
		const copy = await api<Form>(`/forms/${id}/duplicate`, { method: 'POST' });
		toast.success('Formulário duplicado. Integrações não são copiadas.');
		await goto(resolve('/(app)/forms/[id]', { id: copy.id }));
		return true;
	} catch {
		toast.error('Não foi possível duplicar o formulário.');
		return false;
	}
}
