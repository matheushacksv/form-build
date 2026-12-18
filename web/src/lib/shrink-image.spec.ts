import { describe, expect, it } from 'vitest';
import { fitSize, isAnimated, shrinkImage } from './shrink-image.ts';

const webp = (chunk: string, flags: number) =>
	new Blob(
		[
			new Uint8Array([
				...new TextEncoder().encode('RIFF....WEBP' + chunk),
				...[10, 0, 0, 0],
				flags,
				...[0, 0, 0]
			])
		],
		{ type: 'image/webp' }
	);

describe('shrink image', () => {
	it('fits the longest side and never enlarges', () => {
		expect(fitSize(4000, 3000)).toEqual({ width: 1600, height: 1200 });
		expect(fitSize(3000, 4000)).toEqual({ width: 1200, height: 1600 });
		expect(fitSize(800, 600)).toEqual({ width: 800, height: 600 });
		expect(fitSize(16000, 2)).toEqual({ width: 1600, height: 1 });
	});

	it('spots animations', async () => {
		expect(await isAnimated(new Blob([], { type: 'image/gif' }))).toBe(true);
		expect(await isAnimated(webp('VP8X', 0x02))).toBe(true);
		expect(await isAnimated(webp('VP8X', 0x10))).toBe(false);
		expect(await isAnimated(webp('VP8 ', 0x02))).toBe(false);
		expect(await isAnimated(new Blob([], { type: 'image/png' }))).toBe(false);
	});

	it('gives the original back when the browser cannot read it', async () => {
		const file = new File(['not a picture'], 'x.jpg', { type: 'image/jpeg' });
		expect(await shrinkImage(file)).toBe(file);
	});
});
