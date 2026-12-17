<script lang="ts">
	import { confirmDialog, copyText, toast } from '#lib/feedback.svelte.ts';
	import { api } from '#lib/api.ts';
	import type { Field } from '#lib/forms.ts';
	import {
		attemptsLabel,
		deliveryStatusLabel,
		friendlyError,
		cleanMappings,
		configMappings,
		isNotConnectedError,
		insertPlaceholder,
		mappingsValid,
		ownerFromConfig,
		ownerPayload,
		suggestMappings,
		validateOwner
	} from '#lib/integrations.ts';
	import type {
		Delivery,
		Integration,
		IntegrationKind,
		Mapping,
		OwnerConfig,
		PdFields,
		PdUser,
		PipedriveAccount
	} from '#lib/integrations.ts';
	import PipedriveMapping from './PipedriveMapping.svelte';
	import { inputHints } from '#lib/autofill.ts';
	import { META_EVENTS, validPixelId } from '#lib/integrations.ts';
	import { configText } from '#lib/integrations.ts';
	import { resolve } from '$app/paths';
	type Pipeline = { id: number; name: string; stages?: { id: number; name: string }[] };
	let { formId, fields }: { formId: string; fields: Field[] } = $props();
	let items = $state<Integration[]>([]);
	let logs = $state<Record<string, Delivery[]>>({});
	let busy = $state<Record<string, boolean>>({});
	let url = $state('');
	let notConnected = $state(false);
	let account = $state<PipedriveAccount | null>(null);
	let mappings = $state<Mapping[]>([]);
	let owner = $state<OwnerConfig>({ mode: 'none', user_ids: [] });
	let pdFields = $state<PdFields | null>(null);
	let pdUsers = $state<PdUser[]>([]);
	let fieldsError = $state('');
	let usersError = $state('');
	let dealTitle = $state('Novo formulário: {nome}');
	let pipelines = $state<Pipeline[]>([]);
	let pipelineId = $state('');
	let stageId = $state('');
	let showSecret = $state(false);
	let webhookEnabled = $state(true);
	let pipedriveEnabled = $state(true);
	let metaEnabled = $state(true);
	let metaPixel = $state('');
	// Write-only: blank keeps the stored token.
	let metaToken = $state('');
	let metaEvent = $state('Lead');
	let metaTestCode = $state('');
	let metaNameField = $state('');
	let hydrated = false;
	const base = $derived(`/forms/${formId}/integrations`);
	const webhook = $derived(items.find((x) => x.kind === 'webhook'));
	const pipedrive = $derived(items.find((x) => x.kind === 'pipedrive'));
	const meta = $derived(items.find((x) => x.kind === 'meta'));
	const nameChoices = $derived(fields.filter((f) => f.type === 'short_text'));
	const stages = $derived(pipelines.find((p) => String(p.id) === pipelineId)?.stages ?? []);
	const chips = $derived(fields.filter((f) => f.type !== 'page'));
	const dateTime = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });
	const timeOnly = new Intl.DateTimeFormat('pt-BR', { timeStyle: 'short' });

	const card = 'rounded-xl border border-gray-200 bg-white p-5';
	const input = 'mt-1 w-full rounded-lg border-gray-300 text-sm';
	const btnPrimary =
		'rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50';
	const btnSecondary =
		'rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50';
	const btnSmall =
		'rounded-md border border-gray-300 bg-white px-2 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50';
	const btnDanger =
		'ml-auto rounded-lg px-3 py-2 text-sm font-medium text-red-700 hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-50';

	async function run<T>(key: string, fn: () => Promise<T>): Promise<T | undefined> {
		busy[key] = true;
		try {
			return await fn();
		} finally {
			busy[key] = false;
		}
	}
	async function loadLogs() {
		for (const i of items) {
			const l = await api<{ data: Delivery[] }>(`${base}/${i.id}/deliveries`);
			logs[i.id] = l.data;
		}
	}
	async function loadPipedrive() {
		notConnected = false;
		const post = { method: 'POST' } as const;
		try {
			const x = await api<{ data: Pipeline[] }>(`${base}/pipedrive/pipelines`, post);
			pipelines = x.data;
		} catch (e) {
			if (isNotConnectedError(e)) {
				notConnected = true;
				return;
			}
		}
		if (!account)
			account = await api<PipedriveAccount>('/me/integrations/pipedrive').catch(() => null);
		fieldsError = '';
		usersError = '';
		const [pf, us] = await Promise.allSettled([
			api<PdFields>(`${base}/pipedrive/fields`, post),
			api<{ data: PdUser[] }>(`${base}/pipedrive/users`, post)
		]);
		if (pf.status === 'fulfilled') {
			pdFields = {
				person: pf.value.person ?? [],
				deal: pf.value.deal ?? [],
				organization: pf.value.organization ?? []
			};
		} else fieldsError = 'Não foi possível ler os campos do Pipedrive. Tente de novo mais tarde.';
		if (us.status === 'fulfilled') pdUsers = us.value.data ?? [];
		else usersError = 'Não foi possível ler os usuários do Pipedrive. Tente de novo mais tarde.';
	}
	async function load() {
		const r = await api<{ data: Integration[] }>(base);
		items = r.data;
		if (!hydrated) {
			hydrated = true;
			if (webhook) {
				url = configText(webhook.config.url);
				webhookEnabled = webhook.enabled;
			}
			if (meta) {
				metaPixel = configText(meta.config.pixel_id);
				metaEvent = configText(meta.config.event_name, 'Lead');
				metaTestCode = configText(meta.config.test_event_code);
				metaNameField = configText(meta.config.name_field);
				metaEnabled = meta.enabled;
			} else {
				// The question that asks the person's name, guessed from its label.
				metaNameField =
					fields.find((f) => f.type === 'short_text' && inputHints(f).autocomplete === 'name')
						?.id ?? '';
			}
			if (pipedrive) {
				mappings = configMappings(pipedrive.config);
				owner = ownerFromConfig(pipedrive.config);
				dealTitle = configText(pipedrive.config.deal_title, 'Novo formulário: {nome}');
				pipelineId = configText(pipedrive.config.pipeline_id);
				stageId = configText(pipedrive.config.stage_id);
				pipedriveEnabled = pipedrive.enabled;
				if (pipedrive.account_connected === false) notConnected = true;
				else void loadPipedrive();
			} else {
				mappings = suggestMappings(fields);
				void loadPipedrive();
			}
		}
		await loadLogs();
	}
	$effect(() => {
		void load().catch(() => toast.error('Não foi possível carregar as integrações.'));
	});
	async function save(kind: IntegrationKind, item?: Integration, enabled?: boolean) {
		if (kind === 'pipedrive') {
			if (!mappingsValid(mappings, pdFields)) {
				toast.error('Confira os campos do Pipedrive antes de salvar.');
				return;
			}
			const oe = validateOwner(owner);
			if (oe) {
				toast.error(oe);
				return;
			}
		}
		if (kind === 'meta') {
			if (!validPixelId(metaPixel)) {
				toast.error('Informe o ID do Pixel (somente números).');
				return;
			}
			if (!item && !metaToken.trim()) {
				toast.error('Informe o token de acesso da API de Conversões.');
				return;
			}
		}
		await run(`save-${kind}`, async () => {
			try {
				const config =
					kind === 'webhook'
						? { url, secret: item?.config.secret }
						: kind === 'meta'
							? {
									pixel_id: metaPixel.trim(),
									access_token: metaToken.trim(),
									event_name: metaEvent,
									test_event_code: metaTestCode.trim(),
									name_field: metaNameField
								}
							: {
									mappings: cleanMappings(mappings),
									owner: ownerPayload(owner),
									deal_title: dealTitle,
									pipeline_id: pipelineId,
									stage_id: stageId
								};
				const on =
					enabled ??
					(kind === 'webhook' ? webhookEnabled : kind === 'meta' ? metaEnabled : pipedriveEnabled);
				const saved = await api<Integration>(item ? `${base}/${item.id}` : base, {
					method: item ? 'PUT' : 'POST',
					body: JSON.stringify({ kind, enabled: on, config })
				});
				if (kind === 'webhook' && !item && saved.config.secret)
					await copyText(configText(saved.config.secret), 'Segredo copiado.');
				if (kind === 'meta') metaToken = '';
				toast.success('Integração salva.');
				await load();
			} catch {
				toast.error('Não foi possível salvar a integração.');
			}
		});
	}
	async function toggle(kind: IntegrationKind, item?: Integration) {
		const next =
			kind === 'webhook' ? !webhookEnabled : kind === 'meta' ? !metaEnabled : !pipedriveEnabled;
		if (kind === 'webhook') webhookEnabled = next;
		else if (kind === 'meta') metaEnabled = next;
		else pipedriveEnabled = next;
		if (item) await save(kind, item, next);
	}
	async function test(i: Integration) {
		if (
			i.kind === 'pipedrive' &&
			!(await confirmDialog({
				title: 'Enviar teste ao Pipedrive?',
				message: 'Isso cria um contato e um negócio de teste no Pipedrive.',
				confirmLabel: 'Enviar teste'
			}))
		)
			return;
		await run(`test-${i.kind}`, async () => {
			try {
				const r = await api<{ success: boolean; error?: string }>(`${base}/${i.id}/test`, {
					method: 'POST'
				});
				toast[r.success ? 'success' : 'error'](
					r.success
						? i.kind === 'meta'
							? 'Teste enviado. Confira em Eventos de teste no Gerenciador de Eventos.'
							: 'Teste enviado.'
						: friendlyError(r.error) || 'Falha no teste.'
				);
			} catch {
				toast.error('Falha no teste.');
			}
		});
	}
	async function remove(i: Integration) {
		if (
			!(await confirmDialog({
				title: 'Excluir integração?',
				confirmLabel: 'Excluir',
				danger: true
			}))
		)
			return;
		await run(`remove-${i.kind}`, async () => {
			try {
				await api(`${base}/${i.id}`, { method: 'DELETE' });
				if (i.kind === 'webhook') url = '';
				await load();
			} catch {
				toast.error('Não foi possível excluir a integração.');
			}
		});
	}
	async function retry(i: Integration, d: Delivery) {
		await run(`retry-${d.id}`, async () => {
			try {
				await api(`${base}/${i.id}/deliveries/${d.id}/retry`, { method: 'POST' });
				toast.success('Entrega agendada novamente.');
				await load();
			} catch {
				toast.error('Não foi possível repetir a entrega.');
			}
		});
	}
	async function refreshLogs(i: Integration) {
		await run(`log-${i.id}`, async () => {
			try {
				const l = await api<{ data: Delivery[] }>(`${base}/${i.id}/deliveries`);
				logs[i.id] = l.data;
			} catch {
				toast.error('Não foi possível atualizar os envios.');
			}
		});
	}
	async function regenerateSecret(i: Integration) {
		if (
			!(await confirmDialog({
				title: 'Gerar outro segredo?',
				message: 'Integrações que usam o segredo atual deixam de validar a assinatura.',
				confirmLabel: 'Gerar outro'
			}))
		)
			return;
		await run('secret', async () => {
			try {
				const result = await api<Integration>(`${base}/${i.id}`, {
					method: 'PUT',
					body: JSON.stringify({
						kind: 'webhook',
						enabled: i.enabled,
						config: { ...i.config, secret: '' }
					})
				});
				await copyText(String(result.config.secret), 'Novo segredo copiado.');
				toast.success('Novo segredo gerado.');
				await load();
			} catch {
				toast.error('Não foi possível gerar outro segredo.');
			}
		});
	}
	function onPipeline() {
		if (!stages.some((s) => String(s.id) === stageId)) stageId = '';
	}
	const badge: Record<Delivery['status'], string> = {
		success: 'bg-green-100 text-green-800',
		pending: 'bg-amber-100 text-amber-800',
		failed: 'bg-red-100 text-red-800'
	};
	const when = (iso?: string | null) => {
		const d = iso ? new Date(iso) : null;
		return d && !Number.isNaN(d.getTime()) ? d : null;
	};
</script>

{#snippet header(title: string, desc: string, on: boolean, onclick: () => void, disabled: boolean)}
	<div class="flex items-start justify-between gap-4">
		<div>
			<h3 class="font-semibold">{title}</h3>
			<p class="mt-0.5 text-sm text-gray-500">{desc}</p>
		</div>
		<button
			type="button"
			role="switch"
			aria-checked={on}
			aria-label="Ativo"
			{disabled}
			{onclick}
			class="flex shrink-0 items-center gap-2 text-sm text-gray-700 disabled:opacity-50"
		>
			Ativo
			<span
				class="relative h-5 w-9 rounded-full transition-colors {on
					? 'bg-brand-600'
					: 'bg-gray-300'}"
			>
				<span
					class="absolute top-0.5 left-0.5 size-4 rounded-full bg-white shadow transition-transform {on
						? 'translate-x-4'
						: ''}"
				></span>
			</span>
		</button>
	</div>
{/snippet}

{#snippet deliveries(i: Integration)}
	<div class="mt-5 border-t border-gray-100 pt-4">
		<div class="flex items-center justify-between">
			<h4 class="text-sm font-medium">Últimos envios</h4>
			<button
				type="button"
				class={btnSmall}
				disabled={busy[`log-${i.id}`]}
				onclick={() => refreshLogs(i)}
			>
				{busy[`log-${i.id}`] ? 'Atualizando…' : 'Atualizar'}
			</button>
		</div>
		{#if !(logs[i.id] ?? []).length}
			<p class="mt-2 text-sm text-gray-500">Nenhum envio ainda.</p>
		{:else}
			<ul class="mt-2 divide-y divide-gray-100 text-sm">
				{#each logs[i.id] as d (d.id)}
					{@const created = when(d.created_at)}
					{@const next = when(d.next_attempt_at)}
					<li class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2">
						<span class="w-32 text-gray-600">{created ? dateTime.format(created) : '—'}</span>
						<span class="rounded-full px-2 py-0.5 text-xs font-medium {badge[d.status]}">
							{deliveryStatusLabel(d.status)}
						</span>
						<span class="text-gray-500">{attemptsLabel(d.attempts)}</span>
						{#if d.status === 'pending' && next}
							<span class="text-gray-500">próxima tentativa às {timeOnly.format(next)}</span>
						{/if}
						{#if d.last_error}
							<span class="min-w-0 flex-1 text-red-700">{friendlyError(d.last_error)}</span>
						{/if}
						{#if d.status === 'failed'}
							<button
								type="button"
								class="{btnSmall} ml-auto"
								disabled={busy[`retry-${d.id}`]}
								onclick={() => retry(i, d)}
							>
								Tentar novamente
							</button>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</div>
{/snippet}

<section class="space-y-5">
	<h2 class="text-xl font-semibold">Integrações</h2>

	<div class={card}>
		{@render header(
			'Webhook',
			'Envia cada nova resposta para o endereço informado.',
			webhookEnabled,
			() => void toggle('webhook', webhook),
			!!busy['save-webhook']
		)}
		<label class="mt-4 block text-sm font-medium">
			URL
			<input class={input} type="url" bind:value={url} placeholder="https://exemplo.com/webhook" />
		</label>
		{#if webhook}
			<div class="mt-4">
				<span class="block text-sm font-medium">Segredo</span>
				<div class="mt-1 flex flex-wrap items-center gap-2">
					<input
						class="min-w-0 flex-1 rounded-lg border-gray-300 font-mono text-sm"
						type={showSecret ? 'text' : 'password'}
						readonly
						aria-label="Segredo"
						value={configText(webhook.config.secret)}
					/>
					<button type="button" class={btnSecondary} onclick={() => (showSecret = !showSecret)}>
						{showSecret ? 'Ocultar' : 'Mostrar'}
					</button>
					<button
						type="button"
						class={btnSecondary}
						onclick={() => copyText(configText(webhook.config.secret), 'Segredo copiado.')}
					>
						Copiar
					</button>
					<button
						type="button"
						class={btnSecondary}
						disabled={busy['secret']}
						onclick={() => regenerateSecret(webhook)}
					>
						Gerar outro
					</button>
				</div>
				<p class="mt-1 text-xs text-gray-500">
					Cada envio inclui o cabeçalho <code>X-Form-Signature: sha256=&lt;HMAC&gt;</code>, o
					HMAC-SHA256 do corpo usando este segredo.
				</p>
			</div>
		{/if}
		<div class="mt-5 flex flex-wrap items-center gap-2">
			<button
				type="button"
				class={btnPrimary}
				disabled={busy['save-webhook']}
				onclick={() => save('webhook', webhook)}
			>
				{busy['save-webhook'] ? 'Salvando…' : 'Salvar'}
			</button>
			{#if webhook}
				<button
					type="button"
					class={btnSecondary}
					disabled={busy['test-webhook']}
					onclick={() => test(webhook)}
				>
					{busy['test-webhook'] ? 'Enviando…' : 'Enviar teste'}
				</button>
				<button
					type="button"
					class={btnDanger}
					disabled={busy['remove-webhook']}
					onclick={() => remove(webhook)}
				>
					Excluir
				</button>
			{/if}
		</div>
		{#if webhook}{@render deliveries(webhook)}{/if}
	</div>

	<div class={card}>
		{@render header(
			'Pipedrive',
			'Cria uma pessoa e um negócio no Pipedrive a cada resposta.',
			pipedriveEnabled,
			() => void toggle('pipedrive', pipedrive),
			!!busy['save-pipedrive']
		)}
		{#if notConnected}
			<div class="mt-4 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
				<p class="font-medium">Conecte o Pipedrive uma vez em Configurações</p>
				<p class="mt-1">Depois disso, todos os seus formulários podem usar a mesma conta.</p>
				<a href={resolve('/(app)/settings')} class="{btnPrimary} mt-3 inline-block">
					Ir para Configurações
				</a>
			</div>
		{:else if account?.connected}
			<p class="mt-4 text-sm text-gray-600">
				Usando a conta Pipedrive de <strong>{account.company_name ?? 'sua empresa'}</strong>
			</p>
		{/if}
		{#if pipelines.length}
			<div class="mt-4 grid gap-4 sm:grid-cols-2">
				<label class="block text-sm font-medium">
					Funil
					<select class={input} bind:value={pipelineId} onchange={onPipeline}>
						<option value="">Selecionar funil</option>
						{#each pipelines as p (p.id)}<option value={String(p.id)}>{p.name}</option>{/each}
					</select>
				</label>
				<label class="block text-sm font-medium">
					Etapa
					<select class={input} bind:value={stageId} disabled={!pipelineId}>
						<option value="">Selecionar etapa</option>
						{#each stages as stage (stage.id)}
							<option value={String(stage.id)}>{stage.name}</option>
						{/each}
					</select>
				</label>
			</div>
		{/if}
		<PipedriveMapping
			{fields}
			bind:mappings
			bind:owner
			{pdFields}
			users={pdUsers}
			{fieldsError}
			{usersError}
		/>
		<label class="mt-6 block text-sm font-medium">
			Título do negócio
			<input class={input} bind:value={dealTitle} />
			<span class="mt-1 block text-xs font-normal text-gray-500">
				Use {'{id_do_campo}'} para inserir respostas
			</span>
		</label>
		{#if chips.length}
			<div class="mt-2 flex flex-wrap gap-1.5">
				{#each chips as f (f.id)}
					<button
						type="button"
						title={f.label}
						class="rounded-full border border-gray-300 bg-gray-50 px-2 py-0.5 font-mono text-xs text-gray-700 hover:bg-gray-100"
						onclick={() => (dealTitle = insertPlaceholder(dealTitle, f.id))}
					>
						{f.id}
					</button>
				{/each}
			</div>
		{/if}
		<div class="mt-5 flex flex-wrap items-center gap-2">
			<button
				type="button"
				class={btnPrimary}
				disabled={busy['save-pipedrive'] ||
					(owner.mode === 'round_robin' && !!owner.weights && !!validateOwner(owner))}
				onclick={() => save('pipedrive', pipedrive)}
			>
				{busy['save-pipedrive'] ? 'Salvando…' : 'Salvar'}
			</button>
			{#if pipedrive}
				<button
					type="button"
					class={btnSecondary}
					disabled={busy['test-pipedrive']}
					onclick={() => test(pipedrive)}
				>
					{busy['test-pipedrive'] ? 'Enviando…' : 'Enviar teste'}
				</button>
				<button
					type="button"
					class={btnDanger}
					disabled={busy['remove-pipedrive']}
					onclick={() => remove(pipedrive)}
				>
					Excluir
				</button>
			{/if}
		</div>
		{#if pipedrive}{@render deliveries(pipedrive)}{/if}
	</div>
	<div class={card}>
		{@render header(
			'Meta Ads (Pixel + API de Conversões)',
			'Avisa a Meta a cada resposta, pelo navegador e pelo servidor, para as campanhas otimizarem por leads reais.',
			metaEnabled,
			() => void toggle('meta', meta),
			!!busy['save-meta']
		)}
		<div class="mt-4 grid gap-4 sm:grid-cols-2">
			<label class="block text-sm font-medium">
				ID do Pixel
				<input
					class={input}
					inputmode="numeric"
					bind:value={metaPixel}
					placeholder="Ex.: 123456789012345"
				/>
			</label>
			<label class="block text-sm font-medium">
				Token de acesso (API de Conversões)
				<input
					class="{input} font-mono"
					type="password"
					autocomplete="off"
					bind:value={metaToken}
					placeholder={meta?.config.has_token ? 'Salvo. Deixe em branco para manter' : 'EAAB…'}
				/>
			</label>
			<label class="block text-sm font-medium">
				Evento enviado
				<select class={input} bind:value={metaEvent}>
					{#each META_EVENTS as e (e.value)}
						<option value={e.value}>{e.label}</option>
					{/each}
				</select>
			</label>
			<label class="block text-sm font-medium">
				Pergunta do nome
				<select class={input} bind:value={metaNameField}>
					<option value="">Não enviar nome</option>
					{#each nameChoices as f (f.id)}
						<option value={f.id}>{f.label || 'Sem título'}</option>
					{/each}
				</select>
			</label>
		</div>
		<p class="mt-3 text-xs text-gray-500">
			E-mail e telefone são enviados automaticamente, criptografados (SHA-256) como a Meta exige.
			Pixel e servidor usam o mesmo ID de evento, então a Meta conta cada lead uma vez só. O token
			fica em Gerenciador de Eventos → seu Pixel → Configurações → API de Conversões → Gerar token
			de acesso.
		</p>
		<details class="mt-3 text-sm">
			<summary class="cursor-pointer text-gray-600">Testar no Gerenciador de Eventos</summary>
			<label class="mt-2 block text-sm font-medium">
				Código de teste
				<input class={input} bind:value={metaTestCode} placeholder="Ex.: TEST12345" />
			</label>
			<p class="mt-1 text-xs text-gray-500">
				Copie o código da aba "Eventos de teste", salve e clique em "Enviar teste". O teste aparece
				só lá e não conta como conversão. Respostas reais nunca usam este código.
			</p>
		</details>
		<div class="mt-5 flex flex-wrap items-center gap-2">
			<button
				type="button"
				class={btnPrimary}
				disabled={busy['save-meta']}
				onclick={() => save('meta', meta)}
			>
				{busy['save-meta'] ? 'Salvando…' : 'Salvar'}
			</button>
			{#if meta}
				<button
					type="button"
					class={btnSecondary}
					disabled={busy['test-meta'] || !metaTestCode.trim()}
					title={metaTestCode.trim() ? '' : 'Preencha e salve o código de teste'}
					onclick={() => test(meta)}
				>
					{busy['test-meta'] ? 'Enviando…' : 'Enviar teste'}
				</button>
				<button
					type="button"
					class={btnDanger}
					disabled={busy['remove-meta']}
					onclick={() => remove(meta)}
				>
					Excluir
				</button>
			{/if}
		</div>
		{#if meta}{@render deliveries(meta)}{/if}
	</div>
</section>
