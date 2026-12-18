<script lang="ts">
	import { videoEmbed } from '#lib/ending.ts';

	// YouTube/Vimeo/Panda Video player or a video file, 16:9 like the ending screen.
	let { url }: { url?: string } = $props();
	let video = $derived(videoEmbed(url));
</script>

{#if video?.kind === 'iframe'}
	<div
		class="aspect-video w-full overflow-hidden rounded-(--fb-radius) border border-(--fb-card-line) bg-black"
	>
		<iframe
			src={video.src}
			title="Vídeo"
			loading="lazy"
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
		preload="metadata"
		class="aspect-video w-full rounded-(--fb-radius) border border-(--fb-card-line) bg-black"
	></video>
{/if}
