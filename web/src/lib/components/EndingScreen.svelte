<script lang="ts">
	import { untrack } from 'svelte';
	/* eslint-disable svelte/no-navigation-without-resolve -- every link here is an external http(s) URL set by the form author (checked by isHttpUrl) */
	import { playEffect, type Effect } from '#lib/effects.ts';
	import { assetUrl, isHttpUrl, videoEmbed, whatsappUrl, type Ending } from '#lib/ending.ts';
	import BookingPicker from './BookingPicker.svelte';
	import FbIcon from './FbIcon.svelte';

	// Confirmation screen after submitting. In preview mode a redirect is described
	// instead of followed.
	let {
		ending,
		formTitle,
		preview = false,
		bookingToken,
		bookingPreview = false,
		hasEmail = false,
		onanother
	}: {
		ending: Ending;
		formTitle: string;
		preview?: boolean;
		/** Given by the server only to leads that may book; without it the calendar stays hidden. */
		bookingToken?: string;
		/** Builder preview: show the calendar with sample times (the author's rules allow it). */
		bookingPreview?: boolean;
		/** The form has an email answer, so the calendar invite reaches the lead. */
		hasEmail?: boolean;
		/** Restarts the form; the link is hidden when missing or disabled by the author. */
		onanother?: () => void;
	} = $props();

	let isRedirect = $derived(ending.type === 'redirect');
	let redirectUrl = $derived(isHttpUrl(ending.redirect_url) ? ending.redirect_url : undefined);
	let video = $derived(videoEmbed(ending.video_url));
	let imageUrl = $derived(assetUrl(ending.image_url));
	let buttonUrl = $derived(isHttpUrl(ending.button_url) ? ending.button_url : undefined);
	let waUrl = $derived(whatsappUrl(ending));
	let imageBroken = $state(false);

	$effect(() => {
		if (!preview && isRedirect && redirectUrl) window.location.assign(redirectUrl);
	});

	// Once, when the screen shows; a redirect leaves the page, so it plays nothing.
	let rootEl: HTMLElement | undefined = $state();
	$effect(() => {
		if (!rootEl || isRedirect) return;
		untrack(() => {
			const effect: Effect | undefined =
				ending.effect ?? (ending.confetti ? { kind: 'confetti' } : undefined);
			playEffect(effect, rootEl);
		});
	});

	// Reset the broken-image flag when the author edits the link.
	$effect(() => {
		void imageUrl;
		imageBroken = false;
	});
</script>

{#snippet doneIcon()}
	<div
		class="grid size-14 place-items-center rounded-full bg-(--fb-primary-soft) text-(--fb-primary)"
	>
		<FbIcon name="check" class="size-7" />
	</div>
{/snippet}

<div bind:this={rootEl} class="flex flex-col items-center gap-5 text-center">
	{#if isRedirect}
		{#if preview}
			<p class="text-sm font-semibold text-(--fb-text)">Redirecionamento</p>
			<p class="text-sm break-all text-(--fb-muted)">
				{#if redirectUrl}
					Depois de enviar, quem responde vai para
					<a
						href={redirectUrl}
						target="_blank"
						rel="noopener noreferrer"
						class="text-(--fb-primary) underline"
					>
						{redirectUrl}
					</a>
				{:else}
					Informe o endereço para onde levar quem responde.
				{/if}
			</p>
		{:else}
			{@render doneIcon()}
			<h1 class="text-2xl font-extrabold tracking-tight text-(--fb-text)">Resposta enviada</h1>
			<p class="text-(--fb-muted)">
				Redirecionando…
				{#if redirectUrl}
					<a href={redirectUrl} rel="noopener noreferrer" class="text-(--fb-primary) underline">
						Continuar
					</a>
				{/if}
			</p>
		{/if}
	{:else}
		{#if imageUrl && !imageBroken}
			<img
				src={imageUrl}
				alt=""
				onerror={() => (imageBroken = true)}
				class="max-h-72 rounded-(--fb-radius) object-contain"
			/>
		{:else}
			{@render doneIcon()}
		{/if}

		<h1
			class="text-2xl leading-tight font-extrabold tracking-tight text-balance text-(--fb-text) sm:text-3xl"
		>
			{ending.title || 'Resposta enviada'}
		</h1>
		<p class="leading-relaxed text-balance whitespace-pre-line text-(--fb-muted)">
			{ending.message || `Obrigado por responder “${formTitle}”.`}
		</p>

		{#if ending.booking && (bookingToken || (preview && bookingPreview))}
			<BookingPicker token={bookingToken} title={ending.booking.title} {hasEmail} />
		{/if}

		{#if video?.kind === 'iframe'}
			<div
				class="aspect-video w-full overflow-hidden rounded-(--fb-radius) border border-(--fb-card-line) bg-black"
			>
				<iframe
					src={video.src}
					title="Vídeo"
					class="h-full w-full"
					allow="autoplay; encrypted-media; picture-in-picture; fullscreen"
					allowfullscreen
					referrerpolicy="strict-origin-when-cross-origin"
				></iframe>
			</div>
		{:else if video?.kind === 'file'}
			<!-- svelte-ignore a11y_media_has_caption -->
			<video
				src={video.src}
				controls
				class="w-full rounded-(--fb-radius) border border-(--fb-card-line) bg-black"
			></video>
		{/if}

		{#if ending.button_label && buttonUrl}
			<a
				href={buttonUrl}
				target="_blank"
				rel="noopener noreferrer"
				class="fb-cta flex min-h-13 w-full items-center justify-between gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) transition hover:bg-(--fb-primary-hover)"
			>
				{ending.button_label}
				<FbIcon name="arrow-right" />
			</a>
		{/if}

		{#if waUrl}
			<a
				href={waUrl}
				target="_blank"
				rel="noopener noreferrer"
				class="fb-cta flex min-h-13 w-full items-center justify-between gap-3 rounded-(--fb-radius) bg-(--fb-primary) px-5 text-base font-semibold text-(--fb-on-primary) transition hover:bg-(--fb-primary-hover)"
			>
				<span class="flex items-center gap-2">
					<FbIcon name="whatsapp" />
					{ending.whatsapp_label || 'Falar no WhatsApp'}
				</span>
				<FbIcon name="arrow-right" />
			</a>
		{/if}

		{#if onanother && !ending.hide_submit_another}
			<button
				type="button"
				onclick={onanother}
				class="text-sm font-medium text-(--fb-subtle) transition-colors hover:text-(--fb-text)"
			>
				Enviar outra resposta
			</button>
		{/if}
	{/if}
</div>
