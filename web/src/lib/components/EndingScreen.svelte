<script lang="ts">
	/* eslint-disable svelte/no-navigation-without-resolve -- every link here is an external http(s) URL set by the form author (checked by isHttpUrl) */
	import { assetUrl, isHttpUrl, videoEmbed, type Ending } from '#lib/ending.ts';

	// Confirmation screen after submitting. In preview mode a redirect is described
	// instead of followed.
	let {
		ending,
		formTitle,
		preview = false,
		onanother
	}: {
		ending: Ending;
		formTitle: string;
		preview?: boolean;
		/** Restarts the form; the link is hidden when missing or disabled by the author. */
		onanother?: () => void;
	} = $props();

	let isRedirect = $derived(ending.type === 'redirect');
	let redirectUrl = $derived(isHttpUrl(ending.redirect_url) ? ending.redirect_url : undefined);
	let video = $derived(videoEmbed(ending.video_url));
	let imageUrl = $derived(assetUrl(ending.image_url));
	let buttonUrl = $derived(isHttpUrl(ending.button_url) ? ending.button_url : undefined);
	let imageBroken = $state(false);

	$effect(() => {
		if (!preview && isRedirect && redirectUrl) window.location.assign(redirectUrl);
	});

	// Reset the broken-image flag when the author edits the link.
	$effect(() => {
		void imageUrl;
		imageBroken = false;
	});
</script>

<div class="text-center">
	{#if isRedirect}
		{#if preview}
			<p class="text-sm font-medium text-gray-900">Redirecionamento</p>
			<p class="mt-2 text-sm break-all text-gray-600">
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
			<h1 class="text-xl font-semibold text-gray-900">Resposta enviada</h1>
			<p class="mt-2 text-gray-600">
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
				class="mx-auto mb-6 max-h-72 rounded-lg object-contain"
			/>
		{/if}

		<h1 class="text-xl font-semibold text-gray-900">{ending.title || 'Resposta enviada'}</h1>
		<p class="mt-2 whitespace-pre-line text-gray-600">
			{ending.message || `Obrigado por responder “${formTitle}”.`}
		</p>

		{#if video?.kind === 'iframe'}
			<div class="mt-6 aspect-video w-full overflow-hidden rounded-lg bg-black">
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
			<video src={video.src} controls class="mt-6 w-full rounded-lg bg-black"></video>
		{/if}

		{#if ending.button_label && buttonUrl}
			<a
				href={buttonUrl}
				target="_blank"
				rel="noopener noreferrer"
				class="mt-6 inline-block rounded-(--fb-radius) bg-(--fb-primary) px-4 py-2 text-sm font-semibold text-(--fb-on-primary) hover:bg-(--fb-primary-hover)"
			>
				{ending.button_label}
			</a>
		{/if}

		{#if onanother && !ending.hide_submit_another}
			<div>
				<button
					type="button"
					onclick={onanother}
					class="mt-6 text-sm font-medium text-(--fb-primary) hover:text-(--fb-primary-hover)"
				>
					Enviar outra resposta
				</button>
			</div>
		{/if}
	{/if}
</div>
