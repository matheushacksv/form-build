<script lang="ts">
	import {
		assetUrl,
		isHttpUrl,
		isUploadPath,
		videoEmbed,
		type Ending,
		type EndingVariant
	} from '#lib/ending.ts';
	import type { Field } from '#lib/forms.ts';
	import { IMAGE_TYPES, uploadImage } from '#lib/uploads.ts';
	import ConditionEditor from './ConditionEditor.svelte';
	import { conditionSummary } from '#lib/forms.ts';

	// TODO(worker D): conditional endings (endings, fields, variantProblems).
	let {
		ending = $bindable(),
		endings = $bindable(),
		fields,
		expanded,
		errors = [],
		variantProblems = [],
		ontoggle
	}: {
		ending: Ending;
		/** Conditional endings, checked in order before the default one. */
		endings: EndingVariant[];
		/** Cleaned questions, for conditions (pages excluded by the editor if needed). */
		fields: Field[];
		expanded: boolean;
		/** Translated problems of the default ending. */
		errors?: string[];
		/** Raw API problems starting with "endings[". */
		variantProblems?: string[];
		ontoggle: () => void;
	} = $props();
	let candidates = $derived(fields.filter((f) => f.type !== 'page'));
	let expandedVariants = $state(new Set<number>());
	function problemList(i: number) {
		return variantProblems
			.filter((p) => p.startsWith(`endings[${i}].`))
			.map((p) =>
				p
					.replace(/^endings\[\d+\]\.ending\./, '')
					.replace(/^endings\[\d+\]\.condition\./, 'Condição: ')
			);
	}
	function move(i: number, delta: -1 | 1) {
		const j = i + delta;
		if (j < 0 || j >= endings.length) return;
		[endings[i], endings[j]] = [endings[j], endings[i]];
	}

	let summary = $derived.by(() => {
		if (ending.type === 'redirect')
			return ending.redirect_url ? `Redireciona para ${ending.redirect_url}` : 'Redirecionamento';
		const custom =
			ending.title ||
			ending.message ||
			ending.image_url ||
			ending.video_url ||
			ending.button_url ||
			ending.hide_submit_another;
		return custom ? 'Mensagem personalizada' : 'Padrão da plataforma';
	});

	// Instant hints while typing; the API problems (errors) are the source of truth.
	const linkHint = (v: string | undefined) =>
		v && !isHttpUrl(v.trim()) ? 'Use um endereço completo, começando com https://' : '';
	let videoHint = $derived(
		ending.video_url && !videoEmbed(ending.video_url.trim())
			? 'Use um link do YouTube, do Vimeo ou de um arquivo .mp4/.webm.'
			: ''
	);

	let uploading = $state(false);
	let uploadError = $state('');
	let fileInput: HTMLInputElement | undefined = $state();

	async function onFile(e: Event & { currentTarget: HTMLInputElement }) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = ''; // allow choosing the same file again
		if (!file) return;
		uploadError = '';
		uploading = true;
		try {
			ending.image_url = (await uploadImage(file)).url;
		} catch (err) {
			uploadError = err instanceof Error ? err.message : 'Não foi possível enviar a imagem.';
		} finally {
			uploading = false;
		}
	}

	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-indigo-500 focus:ring-indigo-500';
	const hintClass = 'mt-1 block text-xs text-amber-700';
</script>

<div
	id="ending-editor"
	class="rounded-xl border bg-white shadow-sm {errors.length
		? 'border-red-300'
		: expanded
			? 'border-indigo-300'
			: 'border-gray-200'}"
>
	{#each endings as variant, i (i)}
		<section class="border-b p-4">
			<button
				type="button"
				class="font-medium"
				onclick={() =>
					expandedVariants.has(i) ? expandedVariants.delete(i) : expandedVariants.add(i)}
			>
				Tela condicional {i + 1}: {conditionSummary(variant.condition ?? undefined, fields) ||
					'Sem condição'}
			</button>
			<div class="float-right flex gap-2">
				<button
					type="button"
					aria-label="Mover para cima"
					disabled={i === 0}
					onclick={() => move(i, -1)}
				>
					↑
				</button>
				<button
					type="button"
					aria-label="Mover para baixo"
					disabled={i === endings.length - 1}
					onclick={() => move(i, 1)}
				>
					↓
				</button>
				<button
					type="button"
					aria-label="Remover tela condicional"
					onclick={() => endings.splice(i, 1)}
				>
					Remover
				</button>
			</div>
			{#if expandedVariants.has(i)}
				<ConditionEditor
					bind:condition={variant.condition}
					{candidates}
					label="Mostrar esta tela quando…"
				/>
				<label class="block text-sm">
					Título<input class="mt-1 w-full rounded border p-2" bind:value={variant.ending.title} />
				</label>
				{#each problemList(i) as p, pi (pi)}<p class="text-sm text-red-700">{p}</p>{/each}
			{/if}
		</section>
	{/each}
	<button
		type="button"
		class="m-4 text-indigo-700"
		onclick={() => {
			endings.push({ condition: { logic: 'all', rules: [] }, ending: {} });
			expandedVariants.add(endings.length - 1);
		}}
	>
		+ Tela condicional
	</button>
	<button
		type="button"
		onclick={ontoggle}
		aria-expanded={expanded}
		class="flex w-full items-start justify-between gap-3 p-4 text-left"
	>
		<span class="min-w-0">
			<span class="block text-xs font-semibold tracking-wide text-emerald-700 uppercase">
				Tela final
			</span>
			<span class="block truncate text-sm text-gray-700">{summary}</span>
			{#if errors.length}
				<span class="mt-1 inline-block rounded bg-red-50 px-1.5 py-0.5 text-xs text-red-700">
					{errors.length}
					{errors.length === 1 ? 'problema' : 'problemas'}
				</span>
			{/if}
		</span>
		<span aria-hidden="true" class="text-gray-500">{expanded ? '▲' : '▼'}</span>
	</button>

	{#if expanded}
		<div class="space-y-4 border-t border-gray-100 p-4">
			<fieldset class="space-y-2">
				<legend class="mb-1 text-sm font-medium text-gray-700">Depois de enviar…</legend>
				<label class="flex items-start gap-2 text-sm text-gray-700">
					<input
						type="radio"
						name="ending-type"
						checked={ending.type !== 'redirect'}
						onchange={() => (ending.type = undefined)}
						class="mt-0.5 text-indigo-600"
					/>
					<span>
						Mostrar uma mensagem
						<span class="block text-xs text-gray-500">
							Título, texto, imagem, vídeo e botão, tudo opcional.
						</span>
					</span>
				</label>
				<label class="flex items-start gap-2 text-sm text-gray-700">
					<input
						type="radio"
						name="ending-type"
						checked={ending.type === 'redirect'}
						onchange={() => (ending.type = 'redirect')}
						class="mt-0.5 text-indigo-600"
					/>
					<span>
						Levar para outro site
						<span class="block text-xs text-gray-500">Quem responde é redirecionado na hora.</span>
					</span>
				</label>
			</fieldset>

			{#if ending.type === 'redirect'}
				<label class="block text-sm text-gray-700">
					Endereço
					<input
						type="url"
						bind:value={ending.redirect_url}
						placeholder="https://seusite.com/obrigado"
						class="mt-1 {inputClass}"
					/>
					{#if linkHint(ending.redirect_url)}
						<span class={hintClass}>{linkHint(ending.redirect_url)}</span>
					{/if}
				</label>
			{:else}
				<label class="block text-sm text-gray-700">
					Título
					<input
						type="text"
						bind:value={ending.title}
						maxlength="200"
						placeholder="Resposta enviada"
						class="mt-1 {inputClass}"
					/>
				</label>
				<label class="block text-sm text-gray-700">
					Mensagem
					<textarea
						bind:value={ending.message}
						maxlength="5000"
						rows="3"
						placeholder="Obrigado por responder!"
						class="mt-1 {inputClass}"></textarea>
				</label>
				<div class="text-sm text-gray-700">
					<span class="block">Imagem</span>
					{#if assetUrl(ending.image_url)}
						<div class="mt-1 flex items-center gap-3">
							<img
								src={assetUrl(ending.image_url)}
								alt="Imagem da tela final"
								class="h-16 w-24 rounded border border-gray-200 object-cover"
							/>
							<button
								type="button"
								onclick={() => fileInput?.click()}
								disabled={uploading}
								class="text-indigo-600 hover:text-indigo-800 disabled:opacity-50"
							>
								Trocar
							</button>
							<button
								type="button"
								onclick={() => (ending.image_url = '')}
								class="text-red-600 hover:text-red-800"
							>
								Remover
							</button>
						</div>
					{/if}
					{#if !isUploadPath(ending.image_url)}
						<div class="mt-1 flex gap-2">
							<button
								type="button"
								onclick={() => fileInput?.click()}
								disabled={uploading}
								class="shrink-0 rounded-lg border border-gray-300 px-3 py-1.5 hover:border-indigo-400 hover:bg-indigo-50 disabled:opacity-50"
							>
								{uploading ? 'Enviando…' : 'Enviar imagem'}
							</button>
							<input
								type="url"
								bind:value={ending.image_url}
								placeholder="ou cole um link https://…"
								aria-label="Link da imagem"
								class={inputClass}
							/>
						</div>
						{#if linkHint(ending.image_url)}
							<span class={hintClass}>{linkHint(ending.image_url)}</span>
						{/if}
					{/if}
					<span class="mt-1 block text-xs text-gray-500">PNG, JPEG, GIF ou WebP, até 5 MB.</span>
					{#if uploadError}<span class="mt-1 block text-xs text-red-600">{uploadError}</span>{/if}
					<input
						bind:this={fileInput}
						type="file"
						accept={IMAGE_TYPES.join(',')}
						onchange={onFile}
						class="hidden"
						aria-label="Arquivo da imagem"
					/>
				</div>
				<label class="block text-sm text-gray-700">
					Vídeo (YouTube, Vimeo ou arquivo)
					<input
						type="url"
						bind:value={ending.video_url}
						placeholder="https://youtu.be/…"
						class="mt-1 {inputClass}"
					/>
					{#if videoHint}<span class={hintClass}>{videoHint}</span>{/if}
				</label>
				<div class="grid gap-3 sm:grid-cols-2">
					<label class="block text-sm text-gray-700">
						Texto do botão
						<input
							type="text"
							bind:value={ending.button_label}
							maxlength="60"
							placeholder="Visite nosso site"
							class="mt-1 {inputClass}"
						/>
					</label>
					<label class="block text-sm text-gray-700">
						Link do botão
						<input
							type="url"
							bind:value={ending.button_url}
							placeholder="https://seusite.com"
							class="mt-1 {inputClass}"
						/>
						{#if linkHint(ending.button_url)}
							<span class={hintClass}>{linkHint(ending.button_url)}</span>
						{/if}
					</label>
				</div>
				<label class="flex items-center gap-2 text-sm text-gray-700">
					<input
						type="checkbox"
						checked={!ending.hide_submit_another}
						onchange={(e) => (ending.hide_submit_another = !e.currentTarget.checked)}
						class="rounded border-gray-300 text-indigo-600"
					/>
					Mostrar "Enviar outra resposta"
				</label>
			{/if}

			{#if errors.length}
				<ul class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
					{#each errors as e, i (i)}<li>{e}</li>{/each}
				</ul>
			{/if}
		</div>
	{/if}
</div>
