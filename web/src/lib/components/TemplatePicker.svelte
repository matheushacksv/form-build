<script lang="ts">
	import {
		BLANK_TEMPLATE,
		TEMPLATES,
		templateOutline,
		templateTags,
		type FormTemplate
	} from '#lib/templates.ts';

	let {
		open,
		busyId,
		onpick,
		onclose
	}: {
		open: boolean;
		/** Id of the model being created (disables the cards). */
		busyId: string | null;
		onpick: (template: FormTemplate) => void;
		onclose: () => void;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	let expanded = $state<string | null>(null);

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) dialog.showModal();
		else if (!open && dialog.open) dialog.close();
	});

	const all = [BLANK_TEMPLATE, ...TEMPLATES];
</script>

<dialog
	bind:this={dialog}
	aria-labelledby="templates-title"
	oncancel={(e) => {
		e.preventDefault();
		if (!busyId) onclose();
	}}
	onclick={(e) => {
		if (e.target === dialog && !busyId) onclose();
	}}
	class="m-auto max-h-[90vh] w-[calc(100%-2rem)] max-w-3xl rounded-[14px] border border-gray-200 bg-white p-0 text-gray-900 shadow-[0_20px_48px_rgba(0,0,0,0.18)] backdrop:bg-black/50 backdrop:backdrop-blur-[2px]"
>
	{#if open}
		<div class="p-6">
			<div class="flex items-start justify-between gap-4">
				<div>
					<h2 id="templates-title" class="text-lg font-semibold tracking-tight">
						Como você quer começar?
					</h2>
					<p class="mt-1 text-sm text-gray-600">
						Escolha um modelo pronto, com as perguntas e os caminhos já montados. Depois é só
						ajustar.
					</p>
				</div>
				<button
					type="button"
					onclick={onclose}
					disabled={!!busyId}
					class="min-h-11 shrink-0 rounded-[10px] px-3 text-sm font-medium text-gray-600 hover:bg-gray-100 disabled:opacity-50"
				>
					Fechar
				</button>
			</div>

			<ul class="mt-5 grid gap-3 sm:grid-cols-2">
				{#each all as t (t.id)}
					{@const tags = t.id === 'blank' ? [] : templateTags(t.payload)}
					<li class="flex flex-col rounded-xl border border-gray-200 bg-white p-4">
						<button
							type="button"
							onclick={() => onpick(t)}
							disabled={!!busyId}
							class="flex-1 rounded-lg text-left focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand-600 disabled:opacity-60"
						>
							<span class="block font-semibold text-gray-900">
								{busyId === t.id ? 'Criando…' : t.name}
							</span>
							<span class="mt-1 block text-sm text-gray-600">{t.description}</span>
							{#if tags.length}
								<span class="mt-3 flex flex-wrap gap-1.5">
									{#each tags as tag (tag)}
										<span class="rounded-full bg-gray-100 px-2 py-0.5 text-xs text-gray-700">
											{tag}
										</span>
									{/each}
								</span>
							{/if}
						</button>

						{#if t.id !== 'blank'}
							{@const isOpen = expanded === t.id}
							<button
								type="button"
								aria-expanded={isOpen}
								onclick={() => (expanded = isOpen ? null : t.id)}
								class="mt-3 self-start text-sm font-medium text-brand-700 hover:underline"
							>
								{isOpen ? 'Esconder estrutura' : 'Ver estrutura'}
							</button>
							{#if isOpen}
								{@const outline = templateOutline(t.payload)}
								<div class="mt-2 space-y-2 border-t border-gray-100 pt-2 text-sm text-gray-700">
									<ol class="space-y-2">
										{#each outline.steps as step, i (i)}
											<li>
												<p class="font-medium text-gray-900">
													{i + 1}. {step.title}
												</p>
												{#if step.when}
													<p class="text-xs text-amber-700">Só se: {step.when}</p>
												{/if}
												<ul class="ml-4 list-disc text-gray-600">
													{#each step.questions as qn, j (j)}
														<li>
															{qn.label}
															{#if qn.when}
																<span class="text-xs text-amber-700"> (só se {qn.when})</span>
															{/if}
														</li>
													{/each}
												</ul>
											</li>
										{/each}
									</ol>
									<div>
										<p class="font-medium text-gray-900">Telas finais</p>
										<ul class="ml-4 list-disc text-gray-600">
											{#each outline.endings as e, i (i)}
												<li>
													{e.title}
													{#if e.when}<span class="text-xs text-amber-700"> ({e.when})</span>{/if}
												</li>
											{/each}
										</ul>
									</div>
								</div>
							{/if}
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	{/if}
</dialog>
