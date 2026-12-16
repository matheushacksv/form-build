import { describe, expect, it } from 'vitest';
import { cleanEnding, splitEndingProblems, videoEmbed } from './ending.ts';

describe('videoEmbed', () => {
	it('embeds YouTube and Vimeo links', () => {
		const yt = 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ';
		expect(videoEmbed('https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10')).toEqual({
			kind: 'iframe',
			src: yt
		});
		expect(videoEmbed('https://youtu.be/dQw4w9WgXcQ')).toEqual({ kind: 'iframe', src: yt });
		expect(videoEmbed('https://youtube.com/shorts/dQw4w9WgXcQ')).toEqual({
			kind: 'iframe',
			src: yt
		});
		expect(videoEmbed('https://vimeo.com/76979871')).toEqual({
			kind: 'iframe',
			src: 'https://player.vimeo.com/video/76979871'
		});
	});

	it('accepts video files and rejects the rest', () => {
		expect(videoEmbed('https://cdn.x.com/a.mp4')).toEqual({
			kind: 'file',
			src: 'https://cdn.x.com/a.mp4'
		});
		expect(videoEmbed('https://x.com/page')).toBeNull();
		expect(videoEmbed('javascript:alert(1)')).toBeNull();
		expect(videoEmbed('https://www.youtube.com/watch')).toBeNull();
	});
});

describe('cleanEnding', () => {
	it('keeps only what the type uses', () => {
		expect(cleanEnding({ type: 'redirect', redirect_url: ' https://x.com ', title: 'x' })).toEqual({
			type: 'redirect',
			redirect_url: 'https://x.com'
		});
		expect(
			cleanEnding({
				title: ' Oi ',
				message: '',
				redirect_url: 'https://x.com',
				hide_submit_another: false
			})
		).toEqual({
			title: 'Oi'
		});
	});
});

it('splits ending problems', () => {
	const r = splitEndingProblems(['ending.redirect_url: is required', 'title: is required']);
	expect(r.other).toEqual(['title: is required']);
	expect(r.ending[0]).toMatch(/redirecionamento/);
});
