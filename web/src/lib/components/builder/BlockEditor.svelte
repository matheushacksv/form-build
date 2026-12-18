<script lang="ts">
	import {
		BLOCK_PROPS,
		LOADING_SECONDS,
		MAX_BLOCK_ITEMS,
		type Block,
		type BlockItem,
		type BlockKind
	} from '#lib/blocks.ts';
	import { videoEmbed, videoLink } from '#lib/ending.ts';
	import type { Field } from '#lib/forms.ts';
	import CalcEditor from './CalcEditor.svelte';
	import ImageInput from './ImageInput.svelte';
	import VariablesHint from './VariablesHint.svelte';

	// Content of one block: only the inputs its kind uses (BLOCK_PROPS).
	let { block = $bindable(), candidates }: { block: Block; candidates: Field[] } = $props();

	const inputClass =
		'w-full rounded-lg border-gray-300 text-sm focus:border-brand-500 focus:ring-brand-500';
	const smallButton =
		'rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 disabled:opacity-30 disabled:hover:bg-transparent';

	const uses = (p: (typeof BLOCK_PROPS)[BlockKind][number]) => BLOCK_PROPS[block.kind]?.includes(p);

	// What each kind calls its items: [title, text or null when there is no text].
	const ITEM_LABELS: Partial<Record<BlockKind, [string, string | null]>> = {
		stats: ['Número', 'Legenda'],
		benefits: ['Benefício', null],
		faq: ['Pergunta', 'Resposta'],
		loading: ['Frase', null]
	};
	const NOTES: Partial<Record<BlockKind, string>> = {
		loading:
			'Fica sozinha na tela e segue sem toque. No fim do formulário, aparece depois do envio. Use frases verdadeiras.',
		testimonial: 'Use depoimentos reais.',
		stats: 'Use números reais.',
		gift: 'Todos ganham o mesmo brinde. Prometa só o que você vai entregar. Sorteio precisa de autorização.'
	};

	let labels = $derived(ITEM_LABELS[block.kind] ?? ['Item', null]);
	let items = $derived(block.items ?? []);
	let videoHint = $derived(
		block.video_url && !videoEmbed(block.video_url.trim())
			? 'Use um link do YouTube, Vimeo, Panda Video ou de um arquivo .mp4/.webm.'
			: ''
	);

	function insert(key: 'title' | 'text', value: string) {
		block[key] = `${block[key] ?? ''}${value}`;
	}
	function addItem() {
		const item: BlockItem = labels[1] ? { title: '', text: '' } : { title: '' };
		block.items = [...(block.items ?? []), item];
	}
	function moveItem(i: number, delta: -1 | 1) {
		const list = [...(block.items ?? [])];
		[list[i], list[i + delta]] = [list[i + delta], list[i]];
		block.items = list;
	}
	function removeItem(i: number) {
		block.items = (block.items ?? []).filter((_, j) => j !== i);
	}
</script>

<div class="space-y-3">
	{#if NOTES[block.kind]}
		<p class="rounded-lg bg-gray-50 px-3 py-2 text-xs text-gray-600">{NOTES[block.kind]}</p>
	{/if}

	{#if uses('title')}
		<div>
			<label class="block text-sm text-gray-700">
				Título
				<input type="text" bind:value={block.title} maxlength="200" class="mt-1 {inputClass}" />
			</label>
			<VariablesHint fields={candidates} oninsert={(v: string) => insert('title', v)} />
		</div>
	{/if}

	{#if uses('text')}
		<div>
			<label class="block text-sm text-gray-700">
				{block.kind === 'testimonial'
					? 'O que a pessoa disse'
					: block.kind === 'gift'
						? 'Qual é o brinde?'
						: 'Texto'}
				<textarea bind:value={block.text} maxlength="5000" rows="3" class="mt-1 {inputClass}"
				></textarea>
			</label>
			<VariablesHint fields={candidates} oninsert={(v: string) => insert('text', v)} />
		</div>
	{/if}

	{#if block.kind === 'calculator'}
		<CalcEditor bind:block {candidates} {inputClass} />
	{/if}

	{#if uses('play')}
		<label class="block text-sm text-gray-700">
			Como revelar
			<select bind:value={block.play} class="mt-1 block w-full max-w-xs {inputClass}">
				<option value="scratch">Raspadinha</option>
				<option value="wheel">Roleta</option>
			</select>
		</label>
	{/if}

	{#if uses('highlight')}
		<label class="flex items-center gap-2 text-sm text-gray-700">
			<input
				type="checkbox"
				bind:checked={block.highlight}
				class="rounded border-gray-300 text-brand-800"
			/>
			Destacar em um cartão colorido
		</label>
	{/if}

	{#if uses('author')}
		<div class="grid gap-3 sm:grid-cols-2">
			<label class="block text-sm text-gray-700">
				Nome de quem falou
				<input type="text" bind:value={block.author} maxlength="120" class="mt-1 {inputClass}" />
			</label>
			<label class="block text-sm text-gray-700">
				Cargo ou cidade
				<input
					type="text"
					bind:value={block.author_role}
					maxlength="120"
					class="mt-1 {inputClass}"
				/>
			</label>
		</div>
	{/if}

	{#if uses('stars')}
		<label class="block text-sm text-gray-700">
			Estrelas
			<select
				value={block.stars ?? 0}
				onchange={(e) => (block.stars = Number(e.currentTarget.value) || undefined)}
				class="mt-1 block w-full max-w-xs {inputClass}"
			>
				<option value={0}>Sem estrelas</option>
				{#each [1, 2, 3, 4, 5] as n (n)}
					<option value={n}>{n} {n === 1 ? 'estrela' : 'estrelas'}</option>
				{/each}
			</select>
		</label>
	{/if}

	{#if uses('image_url')}
		<ImageInput
			bind:value={block.image_url}
			label={block.kind === 'testimonial' ? 'Foto da pessoa' : 'Imagem'}
		/>
	{/if}

	{#if uses('video_url')}
		<label class="block text-sm text-gray-700">
			Vídeo (YouTube, Vimeo, Panda Video ou arquivo)
			<input
				type="url"
				bind:value={() => block.video_url, (v) => (block.video_url = v && videoLink(v))}
				placeholder="Cole o link ou o código de incorporação"
				class="mt-1 {inputClass}"
			/>
			{#if videoHint}<span class="mt-1 block text-xs text-amber-700">{videoHint}</span>{/if}
		</label>
	{/if}

	{#if uses('items')}
		<fieldset class="space-y-2">
			<legend class="mb-1 text-sm font-medium text-gray-700">
				{block.kind === 'stats'
					? 'Números'
					: block.kind === 'benefits'
						? 'Benefícios'
						: block.kind === 'faq'
							? 'Dúvidas'
							: 'Frases'}
			</legend>
			{#each items as item, i (i)}
				<div class="rounded-lg border border-gray-200 p-2">
					<div class="flex items-start gap-2">
						<div class="min-w-0 flex-1 space-y-2">
							<input
								type="text"
								bind:value={item.title}
								maxlength="200"
								placeholder={labels[0]}
								aria-label="{labels[0]} {i + 1}"
								class={inputClass}
							/>
							{#if labels[1]}
								<textarea
									bind:value={item.text}
									maxlength="2000"
									rows={block.kind === 'faq' ? 2 : 1}
									placeholder={labels[1]}
									aria-label="{labels[1]} {i + 1}"
									class={inputClass}></textarea>
							{/if}
						</div>
						<div class="flex shrink-0 items-center">
							<button
								type="button"
								class={smallButton}
								disabled={i === 0}
								onclick={() => moveItem(i, -1)}
								aria-label="Mover {labels[0]} {i + 1} para cima"
							>
								↑
							</button>
							<button
								type="button"
								class={smallButton}
								disabled={i === items.length - 1}
								onclick={() => moveItem(i, 1)}
								aria-label="Mover {labels[0]} {i + 1} para baixo"
							>
								↓
							</button>
							<button
								type="button"
								class="{smallButton} text-red-600 hover:bg-red-50"
								onclick={() => removeItem(i)}
								aria-label="Remover {labels[0]} {i + 1}"
							>
								✕
							</button>
						</div>
					</div>
				</div>
			{/each}
			{#if items.length < MAX_BLOCK_ITEMS}
				<button
					type="button"
					class="text-sm font-medium text-brand-800 hover:text-brand-900"
					onclick={addItem}
				>
					+ Adicionar
				</button>
			{:else}
				<p class="text-xs text-gray-500">Máximo de {MAX_BLOCK_ITEMS} itens.</p>
			{/if}
		</fieldset>
	{/if}

	{#if uses('seconds')}
		<label class="block text-sm text-gray-700">
			Tempo na tela
			<select
				value={block.seconds ?? LOADING_SECONDS}
				onchange={(e) => (block.seconds = Number(e.currentTarget.value))}
				class="mt-1 block w-full max-w-xs {inputClass}"
			>
				{#each [2, 3, 4, 5, 6, 7, 8, 9, 10] as n (n)}
					<option value={n}>{n} segundos</option>
				{/each}
			</select>
		</label>
	{/if}
</div>
