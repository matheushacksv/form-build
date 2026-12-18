// Short encouragement shown under the progress bar.

/** One line for this step, or '' when there is none. Needs at least 3 steps. */
export function progressPhrase(step: number, total: number): string {
	if (total < 3 || step < 1 || step > total) return '';
	if (step === total) return 'Última! Você chegou lá.';
	if (step === 1) return 'Vamos lá!';
	if (step === total - 1) return 'Falta só mais uma!';
	if (step === Math.ceil(total / 2)) return 'Metade já foi!';
	return '';
}
