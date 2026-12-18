<script lang="ts">
	import { copyText } from '#lib/feedback.svelte.ts';
	import {
		FIELD_TYPES,
		typeLabel,
		isChoice,
		isText,
		newOption,
		type EditorField,
		type Field,
		type FieldType
	} from '#lib/forms.ts';
	import { COUNTRIES, DEFAULT_COUNTRY, flag } from '#lib/phone.ts';
	import { page } from '$app/state';
	import { canCreatePaths, pathOptions } from '#lib/flow-edit.ts';
	import ConditionEditor from './ConditionEditor.svelte';
	import PathsDialog from './PathsDialog.svelte';
	import VariablesHint from './VariablesHint.svelte';
	import { assetUrl } from '#lib/ending.ts';
	import EffectPicker from './EffectPicker.svelte';
	import ImageInput from './ImageInput.svelte';
	import ScaleSettings from './ScaleSettings.svelte';

	let {
		field = $bindable(),
		index,
		number = index + 1,
		total,
		candidates,
		errors = [],
		expanded,
		conditionText = '',
		scoring = false,
		pathsDone = [],
		oncreatepaths,
		ontoggle,
		onlabelinput,
		onidchange,
		onmove,
		onduplicate,
		onremove
	}: {
		field: EditorField;
		index: number;
		/** Question number shown to the user (page markers are not counted). */
		number?: number;
		total: number;
		candidates: Field[];
		errors?: string[];
		/** Only one card is open at a time; collapsed cards show a summary. */
		expanded: boolean;
		/** Human summary of the condition, shown on the collapsed card. */
		conditionText?: string;
		/** Lead scoring is on: each option shows its points. */
		scoring?: boolean;
		/** Option values that already have a path after this question's etapa. */
		pathsDone?: string[];
		oncreatepaths?: (values: string[], withEndings: boolean) => void;
		ontoggle: () => void;
		onlabelinput: () => void;
		onidchange: (id: string) => void;
		onmove: (delta: -1 | 1) => void;
		onduplicate: () => void;
		onremove: () => void;
	} = $props();

	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
	const smallButton =
		'rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-30 disabled:hover:bg-transparent';

	let hiddenLink = $derived(
		`${page.url.origin}/f/${page.params.id ?? '<id-do-formulário>'}?${field.id}=valor`
	);

	let pathsOpen = $state(false);
	// Options whose emoji/image controls are open, by option value.
	let extrasOpen = $state<Record<string, boolean>>({});
	const pathCount = $derived(pathOptions(field).length);

	function changeType(type: FieldType) {
		const hadDisplay = !!field.display;
		field.type = type;
		field.display = undefined;
		field.step = undefined;
		field.prefix = undefined;
		field.suffix = undefined;
		if (hadDisplay) {
			field.min = undefined;
			field.max = undefined;
		}
		if (type === 'hidden') {
			field.required = false;
			field.condition = undefined;
		}
		if (isChoice(type) && !field.options?.length) field.options = [newOption(1), newOption(2)];
	}
</script>

<article
	id="field-{field._key}"
	class="scroll-mt-24 rounded-xl border bg-white shadow-sm {errors.length
		? 'border-red-300'
		: expanded
			? 'border-brand-300 ring-1 ring-brand-200'
			: 'border-gray-200'}"
>
	<div class="flex items-start gap-2 p-3">
		<button
			type="button"
			onclick={ontoggle}
			aria-expanded={expanded}
			class="min-w-0 flex-1 rounded-lg px-1 text-left"
		>
			<p class="truncate font-medium text-gray-900">
				{#if field.type !== 'hidden'}<span class="text-gray-400">{number}.</span>{/if}
				{field.label || (field.type === 'hidden' ? 'Campo sem nome' : 'Pergunta sem texto')}
			</p>
			<div class="mt-1 flex flex-wrap gap-1.5 text-xs">
				<span class="rounded bg-gray-100 px-1.5 py-0.5 text-gray-600">{typeLabel(field.type)}</span>
				{#if field.required}
					<span class="rounded bg-gray-100 px-1.5 py-0.5 text-gray-600">Obrigatória</span>
				{/if}
				{#if conditionText}
					<span class="max-w-full truncate rounded bg-brand-50 px-1.5 py-0.5 text-brand-800">
						Aparece se {conditionText}
					</span>
				{/if}
				{#if errors.length}
					<span class="rounded bg-red-50 px-1.5 py-0.5 text-red-700">
						{errors.length}
						{errors.length === 1 ? 'problema' : 'problemas'}
					</span>
				{/if}
			</div>
		</button>
		<div class="flex shrink-0 items-center">
			<button
				type="button"
				class={smallButton}
				disabled={index === 0}
				onclick={() => onmove(-1)}
				aria-label="Mover para cima"
			>
				↑
			</button>
			<button
				type="button"
				class={smallButton}
				disabled={index === total - 1}
				onclick={() => onmove(1)}
				aria-label="Mover para baixo"
			>
				↓
			</button>
			<button
				type="button"
				class={smallButton}
				onclick={ontoggle}
				aria-label={expanded ? 'Recolher pergunta' : 'Editar pergunta'}
			>
				{expanded ? '▲' : '▼'}
			</button>
		</div>
	</div>

	{#if expanded}
		<div class="border-t border-gray-100 p-4">
			<div class="grid gap-3 sm:grid-cols-[1fr_12rem]">
				<input
					type="text"
					bind:value={field.label}
					oninput={onlabelinput}
					placeholder={field.type === 'hidden'
						? 'Nome do campo (coluna nas respostas)'
						: 'Escreva a pergunta'}
					class="{inputClass} font-medium"
					aria-label="Texto da pergunta {number}"
				/>
				<select
					value={field.type}
					onchange={(e) => changeType(e.currentTarget.value as FieldType)}
					class={inputClass}
					aria-label="Tipo da pergunta {number}"
				>
					{#each FIELD_TYPES as t (t.type)}
						<option value={t.type}>{t.label}</option>
					{/each}
				</select>
			</div>

			{#if field.type === 'hidden'}
				<p class="mt-1 text-xs text-gray-500">
					O nome identifica a coluna nas respostas. Não aparece para quem responde.
				</p>
			{:else}
				<VariablesHint
					fields={candidates}
					oninsert={(p) => {
						field.label = (field.label ?? '') + p;
						onlabelinput();
					}}
				/>
			{/if}

			{#if field.type === 'hidden'}
				<div class="mt-3 rounded-lg bg-gray-50 p-3 text-sm text-gray-700">
					<p>
						Este campo nunca é exibido. O valor vem do link público, usando o identificador como
						parâmetro:
					</p>
					<div class="mt-2 flex items-center gap-2">
						<code class="min-w-0 flex-1 truncate rounded bg-white px-2 py-1 text-xs">
							{hiddenLink}
						</code>
						<button
							type="button"
							class={smallButton}
							onclick={() => copyText(hiddenLink, 'Link copiado.')}
						>
							Copiar
						</button>
					</div>
					<p class="mt-2 text-xs text-gray-500">
						Identificador: <span class="font-mono">{field.id}</span> (altere em Mais opções).
					</p>
				</div>
			{/if}

			{#if isChoice(field.type)}
				<div class="mt-3 space-y-2">
					{#each field.options ?? [] as option, oi (option.value)}
						<div class="flex items-center gap-2">
							<span class="text-gray-400">{field.type === 'single_choice' ? '○' : '☐'}</span>
							<input
								type="text"
								bind:value={option.label}
								class="{inputClass} min-w-0"
								aria-label="Opção {oi + 1}"
							/>
							{#if scoring}
								<input
									type="number"
									step="1"
									min="-1000"
									max="1000"
									placeholder="0"
									aria-label="Pontos da opção {oi + 1}"
									title="Pontos que esta opção soma na nota do lead"
									value={option.points ?? ''}
									oninput={(e) => {
										const n = e.currentTarget.valueAsNumber;
										option.points = Number.isFinite(n) ? Math.trunc(n) : undefined;
									}}
									class="w-20 shrink-0 rounded-lg border-gray-300 px-2 text-sm focus:border-brand-500 focus:ring-brand-500"
								/>
								<span class="shrink-0 text-xs text-gray-500" aria-hidden="true">pontos</span>
							{/if}
							<button
								type="button"
								class="{smallButton} relative grid size-8 shrink-0 place-items-center overflow-hidden {extrasOpen[
									option.value
								]
									? 'bg-gray-100'
									: ''}"
								aria-expanded={!!extrasOpen[option.value]}
								aria-label="Imagem, emoji, efeito e mensagem da opção {oi + 1}"
								title={option.effect || option.reaction ? 'Tem efeito ou mensagem' : undefined}
								onclick={() => (extrasOpen[option.value] = !extrasOpen[option.value])}
							>
								{#if option.image_url && assetUrl(option.image_url)}<img
										src={assetUrl(option.image_url)}
										alt=""
										class="size-full object-cover"
									/>{:else if option.icon}{option.icon}{:else}🖼{/if}
								{#if option.effect || option.reaction}<span
										class="absolute top-0.5 right-0.5 size-2 rounded-full bg-brand-800"
										aria-hidden="true"
									></span>{/if}
							</button>
							<button
								type="button"
								class={smallButton}
								disabled={(field.options?.length ?? 0) <= 1}
								onclick={() => field.options?.splice(oi, 1)}
								aria-label="Remover opção {oi + 1}"
							>
								✕
							</button>
						</div>
						{#if extrasOpen[option.value]}
							<div class="ml-7 space-y-3 rounded-lg border border-gray-200 bg-gray-50/60 p-3">
								<div class="flex flex-wrap items-center gap-2">
									<label class="flex items-center gap-2 text-sm text-gray-700">
										Emoji
										<input
											maxlength="16"
											value={option.icon ?? ''}
											oninput={(e) => (option.icon = e.currentTarget.value || undefined)}
											class="w-24 rounded border-gray-300 text-sm"
										/>
									</label>
									<ImageInput bind:value={option.image_url} label="Imagem da opção" />
								</div>
								<EffectPicker bind:effect={option.effect} label="Efeito ao escolher" />
								{#if field.type === 'single_choice'}
									<label class="block text-sm font-medium text-gray-700">
										Mensagem ao escolher
										<input
											maxlength="80"
											value={option.reaction ?? ''}
											oninput={(e) => (option.reaction = e.currentTarget.value || undefined)}
											placeholder="Boa! Você está no caminho certo 🔥"
											class="{inputClass} mt-1 font-normal"
										/>
									</label>
								{/if}
							</div>
						{/if}
					{/each}
					<button
						type="button"
						class="text-sm font-medium text-brand-800 hover:text-brand-900"
						onclick={() => field.options?.push(newOption((field.options?.length ?? 0) + 1))}
					>
						+ Adicionar opção
					</button>
				</div>
			{/if}

			{#if field.type === 'number'}<ScaleSettings bind:field {inputClass} />{/if}

			{#if oncreatepaths && canCreatePaths(field)}
				<div class="mt-3 rounded-lg border border-brand-100 bg-brand-50/50 p-3">
					<button
						type="button"
						disabled={pathCount < 2}
						onclick={() => (pathsOpen = true)}
						class="rounded-lg border border-brand-300 bg-white px-3 py-1.5 text-sm font-medium text-brand-800 hover:bg-brand-50 disabled:opacity-50 disabled:hover:bg-white"
					>
						Criar um caminho para cada opção
					</button>
					<p class="mt-1 text-xs text-gray-600">
						{#if pathCount < 2}
							Escreva pelo menos 2 opções para poder criar caminhos.
						{:else}
							Cria uma etapa diferente para cada resposta, logo depois desta etapa.
						{/if}
					</p>
				</div>
				{#if pathsOpen}
					<PathsDialog
						{field}
						done={pathsDone}
						oncancel={() => (pathsOpen = false)}
						onconfirm={(values: string[], withEndings: boolean) => {
							pathsOpen = false;
							oncreatepaths(values, withEndings);
						}}
					/>
				{/if}
			{/if}

			{#if field.type === 'phone'}
				<label class="mt-3 block text-sm text-gray-700">
					País padrão
					<select
						value={field.default_country ?? DEFAULT_COUNTRY}
						onchange={(e) => (field.default_country = e.currentTarget.value)}
						class="mt-1 block w-full max-w-xs {inputClass}"
					>
						{#each COUNTRIES as c (c.iso)}
							<option value={c.iso}>{flag(c.iso)} {c.name} (+{c.dial})</option>
						{/each}
					</select>
					<span class="mt-1 block text-xs text-gray-500">
						Já vem selecionado para quem responde, que pode trocar.
					</span>
				</label>
			{/if}

			{#if field.type !== 'hidden'}
				<div class="mt-3 flex items-center gap-4">
					<label class="flex items-center gap-2 text-sm text-gray-700">
						<input
							type="checkbox"
							bind:checked={field.required}
							class="rounded border-gray-300 text-brand-800"
						/>
						Obrigatória
					</label>
				</div>

				<div class="mt-3 border-t border-gray-100 pt-3">
					<ConditionEditor bind:condition={field.condition} {candidates} />
				</div>
			{/if}

			<details class="mt-3 border-t border-gray-100 pt-3">
				<summary class="cursor-pointer text-sm text-gray-600">Mais opções</summary>
				<div class="mt-3 grid gap-3 sm:grid-cols-2">
					{#if field.type !== 'hidden'}
						<label class="text-sm text-gray-700 sm:col-span-2">
							Descrição
							<input type="text" bind:value={field.description} class="mt-1 {inputClass}" />
						</label>
					{/if}

					{#if isText(field.type) || (field.type === 'number' && !field.display)}
						<label class="text-sm text-gray-700 sm:col-span-2">
							Texto de exemplo (placeholder)
							<input type="text" bind:value={field.placeholder} class="mt-1 {inputClass}" />
						</label>
					{/if}

					{#if isText(field.type)}
						<label class="text-sm text-gray-700">
							Mínimo de caracteres
							<input
								type="number"
								min="0"
								bind:value={field.min_length}
								class="mt-1 {inputClass}"
							/>
						</label>
						<label class="text-sm text-gray-700">
							Máximo de caracteres
							<input
								type="number"
								min="1"
								bind:value={field.max_length}
								class="mt-1 {inputClass}"
							/>
						</label>
					{:else if field.type === 'number' && !field.display}
						<label class="text-sm text-gray-700">
							Valor mínimo
							<input type="number" step="any" bind:value={field.min} class="mt-1 {inputClass}" />
						</label>
						<label class="text-sm text-gray-700">
							Valor máximo
							<input type="number" step="any" bind:value={field.max} class="mt-1 {inputClass}" />
						</label>
					{/if}

					<label class="text-sm text-gray-700 sm:col-span-2">
						Identificador (chave usada nas respostas)
						<input
							type="text"
							value={field.id}
							onchange={(e) => onidchange(e.currentTarget.value)}
							class="mt-1 font-mono {inputClass}"
						/>
					</label>
				</div>
			</details>

			{#if errors.length}
				<ul role="alert" class="mt-3 space-y-1 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
					{#each errors as e, ei (ei)}<li>{e}</li>{/each}
				</ul>
			{/if}

			<div class="mt-4 flex justify-end gap-1 border-t border-gray-100 pt-3">
				<button type="button" class={smallButton} onclick={onduplicate}>Duplicar</button>
				<button type="button" class="{smallButton} text-red-600 hover:bg-red-50" onclick={onremove}>
					Excluir
				</button>
			</div>
		</div>
	{/if}
</article>
