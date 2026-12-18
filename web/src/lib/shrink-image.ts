// Makes a picture light before uploading it: respondents on mobile data download it.

/** Longest side kept. The form card is 576 px wide, so this is sharp on any phone. */
export const MAX_SIDE = 1600;
/** Below this, a picture that already fits is left as it is (logos, icons). */
const SMALL_BYTES = 150 * 1024;
const QUALITY = 0.82;

/** Size that fits MAX_SIDE, keeping the proportions; never enlarges. */
export function fitSize(width: number, height: number, max = MAX_SIDE) {
	const scale = Math.min(1, max / Math.max(width, height));
	return {
		width: Math.max(1, Math.round(width * scale)),
		height: Math.max(1, Math.round(height * scale))
	};
}

/** GIFs and animated WebPs would lose the animation. */
export async function isAnimated(file: Blob): Promise<boolean> {
	if (file.type === 'image/gif') return true;
	if (file.type !== 'image/webp') return false;
	// RIFF header, then a VP8X chunk whose flags byte (offset 20) has the animation bit.
	const b = new Uint8Array(await file.slice(0, 21).arrayBuffer());
	return String.fromCharCode(...b.slice(12, 16)) === 'VP8X' && (b[20] & 0x02) !== 0;
}

/**
 * The picture resized and saved as WebP, or the original when there is nothing to gain
 * or the browser cannot do it. Never throws: a heavy picture is better than none.
 */
export async function shrinkImage(file: File): Promise<File> {
	try {
		if (await isAnimated(file)) return file;
		const bitmap = await createImageBitmap(file); // already turned as the camera recorded
		const { width, height } = fitSize(bitmap.width, bitmap.height);
		if (file.size <= SMALL_BYTES && width === bitmap.width) {
			bitmap.close();
			return file;
		}
		const canvas = document.createElement('canvas');
		canvas.width = width;
		canvas.height = height;
		const ctx = canvas.getContext('2d');
		if (!ctx) return file;
		ctx.imageSmoothingQuality = 'high';
		ctx.drawImage(bitmap, 0, 0, width, height);
		bitmap.close();
		const save = (type: string) =>
			new Promise<Blob | null>((done) => canvas.toBlob(done, type, QUALITY));
		let blob = await save('image/webp');
		// Safari cannot write WebP and answers with a PNG: photos are lighter as JPEG.
		if (blob?.type !== 'image/webp' && file.type === 'image/jpeg') blob = await save('image/jpeg');
		if (!blob || blob.size >= file.size) return file;
		const ext = blob.type.split('/')[1];
		return new File([blob], file.name.replace(/\.[^.]*$/, '') + `.${ext}`, { type: blob.type });
	} catch {
		return file;
	}
}
