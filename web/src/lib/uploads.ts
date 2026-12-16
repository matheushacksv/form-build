import { ApiError, api } from './api.ts';

// Same limits as app/internal/handlers/upload.go; checked here for instant feedback.
export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;
export const IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'];

export interface Upload {
	id: string;
	content_type: string;
	size: number;
	created_at: string;
	/** API path, e.g. "/files/<id>"; render it with assetUrl(). */
	url: string;
}

/** Uploads an image and returns it; throws an Error with a user-facing message. */
export async function uploadImage(file: File): Promise<Upload> {
	if (!IMAGE_TYPES.includes(file.type)) throw new Error('Use uma imagem PNG, JPEG, GIF ou WebP.');
	if (file.size > MAX_UPLOAD_BYTES) throw new Error('A imagem passa de 5 MB.');
	const body = new FormData();
	body.append('file', file);
	try {
		return await api<Upload>('/uploads', { method: 'POST', body });
	} catch (err) {
		if (err instanceof ApiError && err.status === 413)
			throw new Error('A imagem passa de 5 MB.', { cause: err });
		if (err instanceof ApiError && err.status === 415)
			throw new Error('Use uma imagem PNG, JPEG, GIF ou WebP.', { cause: err });
		throw new Error('Não foi possível enviar a imagem. Tente novamente.', { cause: err });
	}
}
