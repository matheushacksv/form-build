<script lang="ts">
	import { isHttpUrl, videoEmbed, videoLink, type Ending } from '#lib/ending.ts';
	import type { Field } from '#lib/forms.ts';
	import type { Scoring } from '#lib/score.ts';
	import PhoneInput from '../PhoneInput.svelte';
	import BookingEditor from './BookingEditor.svelte';
	import EffectPicker from './EffectPicker.svelte';
	import ImageInput from './ImageInput.svelte';
	import VariablesHint from './VariablesHint.svelte';
	let {
		ending = $bindable(),
		fields,
		formId,
		scoring,
		errors = []
	}: {
		ending: Ending;
		fields: Field[];
		formId: string;
		scoring?: Scoring;
		errors?: string[];
	} = $props();
	let radioId = $state(Math.random().toString(36).slice(2));
	const linkHint = (v: string | undefined) =>
		v && !isHttpUrl(v.trim()) ? 'Use um endereço completo, começando com https://' : '';
	let videoHint = $derived(
		ending.video_url && !videoEmbed(ending.video_url.trim())
			? 'Use um link do YouTube, Vimeo, Panda Video ou de um arquivo .mp4/.webm.'
			: ''
	);
	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
	const hintClass = 'mt-1 block text-xs text-amber-700';
	function insertText(key: 'title' | 'message' | 'whatsapp_message', value: string) {
		ending[key] = `${ending[key] ?? ''}${value}`;
	}
</script>

<div class="space-y-4">
	<fieldset class="space-y-2">
		<legend class="mb-1 text-sm font-medium text-gray-700">Depois de enviar…</legend>
		<label class="flex items-start gap-2 text-sm text-gray-700">
			<input
				type="radio"
				name="ending-type-{radioId}"
				checked={ending.type !== 'redirect'}
				onchange={() => (ending.type = undefined)}
				class="mt-0.5 text-brand-800"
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
				name="ending-type-{radioId}"
				checked={ending.type === 'redirect'}
				onchange={() => (ending.type = 'redirect')}
				class="mt-0.5 text-brand-800"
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
		<p class="text-xs text-gray-500">
			Variáveis {'{id}'} só funcionam na query string do endereço.
		</p>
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
		<VariablesHint {fields} oninsert={(v: string) => insertText('title', v)} />
		<label class="block text-sm text-gray-700">
			Mensagem
			<textarea
				bind:value={ending.message}
				maxlength="5000"
				rows="3"
				placeholder="Obrigado por responder!"
				class="mt-1 {inputClass}"></textarea>
		</label>
		<VariablesHint {fields} oninsert={(v: string) => insertText('message', v)} />
		<ImageInput bind:value={ending.image_url} label="Imagem da tela final" />
		<label class="block text-sm text-gray-700">
			Vídeo (YouTube, Vimeo, Panda Video ou arquivo)
			<input
				type="url"
				bind:value={() => ending.video_url, (v) => (ending.video_url = v && videoLink(v))}
				placeholder="Cole o link ou o código de incorporação"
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
			<p class="text-xs text-gray-500">
				Variáveis {'{id}'} só funcionam na query string do endereço.
			</p>
		</div>
		<fieldset class="space-y-3 rounded-lg border border-gray-200 p-3">
			<legend class="px-1 text-sm font-medium text-gray-700">Botão do WhatsApp</legend>
			<div class="text-sm text-gray-700">
				<label for="ending-wa-{radioId}">Telefone</label>
				<!-- PhoneInput is themed with the public form's --fb-* variables; give it builder values. -->
				<div
					style="--fb-radius:0.5rem;--fb-field:#fff;--fb-field-line:#d1d5db;--fb-text:#111827;--fb-subtle:#6b7280;--fb-primary:#2563eb;--fb-primary-ring:#bfdbfe"
				>
					<PhoneInput
						id="ending-wa-{radioId}"
						value={ending.whatsapp_number}
						inputClass="mt-1 {inputClass}"
						onchange={(v: string) => (ending.whatsapp_number = v || undefined)}
					/>
				</div>
				<span class="mt-1 block text-xs text-gray-500">
					Deixe vazio para não mostrar o botão.
				</span>
			</div>
			<label class="block text-sm text-gray-700">
				Mensagem inicial
				<textarea
					bind:value={ending.whatsapp_message}
					maxlength="1000"
					rows="2"
					placeholder="Olá! Acabei de responder o formulário."
					class="mt-1 {inputClass}"></textarea>
			</label>
			<VariablesHint {fields} oninsert={(v: string) => insertText('whatsapp_message', v)} />
			<label class="block text-sm text-gray-700">
				Texto do botão
				<input
					type="text"
					bind:value={ending.whatsapp_label}
					maxlength="60"
					placeholder="Falar no WhatsApp"
					class="mt-1 {inputClass}"
				/>
			</label>
		</fieldset>
		<EffectPicker
			label="Efeito quando a tela abrir"
			bind:effect={
				() => ending.effect ?? (ending.confetti ? { kind: 'confetti' } : undefined),
				(e) => {
					ending.effect = e;
					ending.confetti = undefined;
				}
			}
		/>
		<fieldset class="space-y-3 rounded-lg border border-gray-200 p-3">
			<legend class="px-1 text-sm font-medium text-gray-700">Agenda</legend>
			<label class="flex items-center gap-2 text-sm text-gray-700">
				<input
					type="checkbox"
					checked={!!ending.booking}
					onchange={(e) => (ending.booking = e.currentTarget.checked ? {} : undefined)}
					class="rounded border-gray-300 text-brand-800"
				/>
				Mostrar agenda para marcar reunião
			</label>
			{#if ending.booking}
				<label class="block text-sm text-gray-700">
					Quem vê a agenda
					<select
						value={ending.booking.show ?? ''}
						onchange={(e) =>
							(ending.booking = {
								...ending.booking,
								show: (e.currentTarget.value as '' | 'warm' | 'hot') || undefined
							})}
						class="mt-1 {inputClass}"
					>
						<option value="">Todos</option>
						<option value="hot" disabled={!scoring}>Só leads quentes</option>
						<option value="warm" disabled={!scoring}>Leads quentes e mornos</option>
					</select>
					{#if !scoring}
						<span class="mt-1 block text-xs text-gray-500">
							Ligue a pontuação do lead em Aparência
						</span>
					{/if}
				</label>
				<label class="block text-sm text-gray-700">
					Título
					<input
						type="text"
						bind:value={ending.booking.title}
						maxlength="120"
						placeholder="Escolha o melhor horário"
						class="mt-1 {inputClass}"
					/>
				</label>
				<BookingEditor {formId} {fields} />
			{/if}
		</fieldset>
		<label class="flex items-center gap-2 text-sm text-gray-700">
			<input
				type="checkbox"
				checked={!ending.hide_submit_another}
				onchange={(e) => (ending.hide_submit_another = !e.currentTarget.checked)}
				class="rounded border-gray-300 text-brand-800"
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
