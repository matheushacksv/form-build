import { describe, expect, it } from 'vitest';
import {
	cleanEnding,
	cleanEndingVariants,
	pickEnding,
	splitEndingProblems,
	variantEndingErrors,
	videoEmbed,
	whatsappUrl,
	videoLink,
	type EndingVariant
} from './ending.ts';
import type { Field } from './forms.ts';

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

	it('embeds Panda Video, from the link or the pasted embed code', () => {
		const src = 'https://player-vz-1a2b-3c4.tv.pandavideo.com.br/embed/?v=0f1e-aa&color=fff';
		expect(videoEmbed(src)).toEqual({ kind: 'iframe', src });
		const code = `<iframe id="panda-0f1e" src="${src.replace('&', '&amp;')}" allowfullscreen></iframe>`;
		expect(videoLink(code)).toBe(src);
		expect(videoLink('https://youtu.be/abc')).toBe('https://youtu.be/abc');
		expect(videoEmbed('https://player-vz-1a2b.tv.pandavideo.com.br/embed/')).toBeNull();
		expect(
			videoEmbed('https://player-vz-1a2b.tv.pandavideo.com.br.evil.com/embed/?v=a')
		).toBeNull();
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

describe('conditional endings', () => {
	const fields: Field[] = [
		{ id: 'show', type: 'checkbox', label: 'Mostrar', required: false },
		{
			id: 'answer',
			type: 'single_choice',
			label: 'Resposta',
			required: false,
			options: [
				{ value: 'yes', label: 'Sim' },
				{ value: 'no', label: 'Não' }
			],
			condition: { logic: 'all', rules: [{ field: 'show', operator: 'equals', value: true }] }
		}
	];
	const yes: EndingVariant = {
		condition: { logic: 'all', rules: [{ field: 'answer', operator: 'equals', value: 'yes' }] },
		ending: { title: 'Que bom!' }
	};
	it('returns first matching variant', () =>
		expect(
			pickEnding({}, [yes, { ...yes, ending: { title: 'Second' } }], fields, {
				show: true,
				answer: 'yes'
			})
		).toEqual({
			title: 'Que bom!'
		}));
	it('returns default when no variant matches or variants are empty', () => {
		const fallback = { title: 'Default' };
		expect(pickEnding(fallback, [yes], fields, { show: true, answer: 'no' })).toBe(fallback);
		expect(pickEnding(fallback, [], fields, { show: true, answer: 'yes' })).toBe(fallback);
	});
	it('treats answers of hidden questions as empty', () =>
		expect(
			pickEnding(
				{},
				[
					{
						condition: { logic: 'all', rules: [{ field: 'answer', operator: 'is_empty' }] },
						ending: { title: 'Empty' }
					}
				],
				fields,
				{ show: false, answer: 'yes' }
			)
		).toEqual({ title: 'Empty' }));
	it('drops values for operators without values', () =>
		expect(
			cleanEndingVariants([
				{
					condition: {
						logic: 'all',
						rules: [{ field: 'answer', operator: 'is_empty', value: 'stale' }]
					},
					ending: {}
				}
			])[0].condition?.rules[0]
		).toEqual({ field: 'answer', operator: 'is_empty' }));
	it('drops condition rules without a field', () => {
		const cleaned = cleanEndingVariants([
			{
				condition: {
					logic: 'all',
					rules: [
						{ field: '', operator: 'equals', value: 'yes' },
						{ field: 'answer', operator: 'equals', value: 'yes' }
					]
				},
				ending: {}
			}
		]);
		expect(cleaned[0].condition?.rules).toEqual([
			{ field: 'answer', operator: 'equals', value: 'yes' }
		]);
	});
});

it('splits ending problems', () => {
	const r = splitEndingProblems(['ending.redirect_url: is required', 'title: is required']);
	expect(r.other).toEqual(['title: is required']);
	expect(r.ending[0]).toMatch(/redirecionamento/);
});

describe('whatsappUrl', () => {
	it('builds a wa.me link with digits only and an encoded message', () =>
		expect(
			whatsappUrl({ whatsapp_number: '+5511999998888', whatsapp_message: 'Oi, João & cia' })
		).toBe('https://wa.me/5511999998888?text=Oi%2C%20Jo%C3%A3o%20%26%20cia'));
	it('omits the text without a message', () =>
		expect(whatsappUrl({ whatsapp_number: '+5511999998888' })).toBe('https://wa.me/5511999998888'));
	it('keeps braces already filled in', () =>
		expect(whatsappUrl({ whatsapp_number: '+5511999998888', whatsapp_message: '{x}' })).toContain(
			'%7Bx%7D'
		));
	it('is undefined without a valid number', () => {
		expect(whatsappUrl({})).toBeUndefined();
		expect(whatsappUrl({ whatsapp_number: '+55' })).toBeUndefined();
		expect(whatsappUrl({ whatsapp_number: '1'.repeat(16) })).toBeUndefined();
	});
});

describe('cleanEnding whatsapp', () => {
	it('trims the WhatsApp texts and keeps confetti', () =>
		expect(
			cleanEnding({
				whatsapp_number: ' +5511999998888 ',
				whatsapp_message: ' Oi ',
				whatsapp_label: '  ',
				confetti: true
			})
		).toEqual({ whatsapp_number: '+5511999998888', whatsapp_message: 'Oi', confetti: true }));
	it('drops WhatsApp and confetti on redirect', () =>
		expect(
			cleanEnding({ type: 'redirect', whatsapp_number: '+5511999998888', confetti: true })
		).toEqual({ type: 'redirect' }));
	it('translates the WhatsApp problems', () =>
		expect(
			splitEndingProblems(['ending.whatsapp_number: must be a phone number with country code'])
				.ending[0]
		).toMatch(/telefone/));
	it('translates effect problems, with the dot in the path', () => {
		const r = splitEndingProblems([
			'ending.effect.kind: unknown effect',
			'ending.effect.emoji: is required'
		]);
		expect(r.other).toEqual([]);
		expect(r.ending[0]).toMatch(/não existe/);
		expect(r.ending[1]).toMatch(/emoji/);
	});
	it('translates effect problems of a variant ending', () =>
		expect(variantEndingErrors(['endings[0].ending.effect.kind: unknown effect'], 0)[0]).toMatch(
			/não existe/
		));
});
