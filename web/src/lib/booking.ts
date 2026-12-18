// Meetings booked on the ending screen (models in app/internal/models/booking.go).

import type { Score } from './score.ts';

export interface EndingBooking {
	/** Missing or '': always; 'warm': warm and hot leads; 'hot': hot leads only. */
	show?: '' | 'warm' | 'hot';
	/** Missing means "Escolha o melhor horário". */
	title?: string;
}

export const bookingAllowed = (b: EndingBooking | undefined, score: Score | undefined): boolean =>
	!!b && (!b.show || score?.level === 'hot' || (b.show === 'warm' && score?.level === 'warm'));

/** GET/PUT /forms/:id/booking (admins). */
export interface BookingConfig {
	seller_ids: string[];
	minutes: number;
	/** Business days offered, counting today. */
	days: number;
	notice_hours: number;
	/** Title of the Pipedrive activity; accepts {field_id}. */
	subject: string;
	stage_id?: number;
	label_ids?: number[];
}

/** /booking/sellers (admins). */
export interface BookingSeller {
	id: string;
	name: string;
	/** Google Workspace account. */
	email: string;
	pipedrive_user_id: number;
	/** Weekday ("0" = Sunday) to [start, end] pairs "HH:MM", São Paulo time. */
	hours: Record<string, [string, string][]>;
	active: boolean;
}

/** POST /public/bookings/slots {token}. */
export interface BookingSlots {
	minutes: number;
	/** ISO start times, ascending. */
	slots: string[];
}

/** POST /public/bookings {token, start}. */
export interface BookingConfirmation {
	start_at: string;
	end_at: string;
	seller: string;
	meet_url?: string;
}

/** The meeting of a response in the dashboard. */
export interface ResponseBooking extends BookingConfirmation {
	status: 'pending' | 'success' | 'failed';
	last_error?: string;
}

// ---- Helpers (public picker, editors, dashboard) ----

/** The agenda is always shown in Brasília time, whatever the device says. */
export const BOOKING_TZ = 'America/Sao_Paulo';

const dayFmt = new Intl.DateTimeFormat('pt-BR', {
	timeZone: BOOKING_TZ,
	weekday: 'short',
	day: '2-digit',
	month: '2-digit'
});
const dayKeyFmt = new Intl.DateTimeFormat('en-CA', { timeZone: BOOKING_TZ }); // yyyy-mm-dd
const timeFmt = new Intl.DateTimeFormat('pt-BR', {
	timeZone: BOOKING_TZ,
	hour: '2-digit',
	minute: '2-digit'
});
const longDayFmt = new Intl.DateTimeFormat('pt-BR', {
	timeZone: BOOKING_TZ,
	weekday: 'long',
	day: 'numeric',
	month: 'long'
});

export const formatSlotDay = (iso: string): string => dayFmt.format(new Date(iso));
export const formatSlotTime = (iso: string): string => timeFmt.format(new Date(iso));
/** "sexta-feira, 9 de outubro". */
export const formatLongDay = (iso: string): string => longDayFmt.format(new Date(iso));
/** "09/10 às 14:30" for tables. */
export function formatMeeting(iso: string): string {
	const [d, m] = dayKeyFmt.format(new Date(iso)).split('-').reverse();
	return `${d}/${m} às ${formatSlotTime(iso)}`;
}

export interface SlotDay {
	/** yyyy-mm-dd in São Paulo. */
	key: string;
	label: string;
	times: string[];
}

/** Groups ISO start times by São Paulo day, keeping the order received. */
export function groupSlots(slots: string[]): SlotDay[] {
	const days = new Map<string, SlotDay>();
	for (const iso of slots) {
		if (Number.isNaN(new Date(iso).getTime())) continue;
		const key = dayKeyFmt.format(new Date(iso));
		const day = days.get(key) ?? { key, label: formatSlotDay(iso), times: [] };
		day.times.push(iso);
		days.set(key, day);
	}
	return [...days.values()];
}

/** Times for the builder preview: the next 3 business days, 5 times each. */
export function sampleSlots(now = new Date()): string[] {
	const out: string[] = [];
	const day = new Date(now);
	while (out.length < 15) {
		day.setUTCDate(day.getUTCDate() + 1);
		const dow = new Date(`${dayKeyFmt.format(day)}T12:00:00-03:00`).getUTCDay();
		if (dow === 0 || dow === 6) continue;
		for (const h of ['09:00', '10:00', '11:00', '14:00', '15:00'])
			out.push(`${dayKeyFmt.format(day)}T${h}:00-03:00`);
	}
	return out;
}

export const BOOKING_MINUTES = [15, 30, 45, 60, 90, 120];

export const WEEKDAYS: { key: string; label: string }[] = [
	{ key: '1', label: 'Segunda' },
	{ key: '2', label: 'Terça' },
	{ key: '3', label: 'Quarta' },
	{ key: '4', label: 'Quinta' },
	{ key: '5', label: 'Sexta' },
	{ key: '6', label: 'Sábado' },
	{ key: '0', label: 'Domingo' }
];

/** Monday to Friday, 09:00-12:00 and 13:00-18:00. */
export function defaultHours(): BookingSeller['hours'] {
	const hours: BookingSeller['hours'] = {};
	for (const d of ['1', '2', '3', '4', '5'])
		hours[d] = [
			['09:00', '12:00'],
			['13:00', '18:00']
		];
	return hours;
}

/** Copies the ranges of one day to the other business days (Mon-Fri). */
export function copyHoursToWeekdays(
	hours: BookingSeller['hours'],
	from: string
): BookingSeller['hours'] {
	const next = { ...hours };
	for (const d of ['1', '2', '3', '4', '5'])
		if (d !== from) next[d] = (hours[from] ?? []).map(([s, e]) => [s, e]);
	return next;
}

const HHMM = /^([01]\d|2[0-3]):[0-5]\d$/;

/** Friendly problem of the working hours, or '' when fine. */
export function hoursError(hours: BookingSeller['hours']): string {
	let any = false;
	for (const { key, label } of WEEKDAYS) {
		const ranges = hours[key] ?? [];
		for (const [s, e] of ranges) {
			if (!HHMM.test(s) || !HHMM.test(e)) return `${label}: preencha o início e o fim.`;
			if (s >= e) return `${label}: o fim precisa ser depois do início.`;
		}
		const sorted = [...ranges].sort((a, b) => a[0].localeCompare(b[0]));
		for (let i = 1; i < sorted.length; i++)
			if (sorted[i][0] < sorted[i - 1][1]) return `${label}: os horários não podem se sobrepor.`;
		if (ranges.length) any = true;
	}
	return any ? '' : 'Marque pelo menos um dia de atendimento.';
}

/** Hours without empty days, ranges sorted, as the API expects. */
export function cleanHours(hours: BookingSeller['hours']): BookingSeller['hours'] {
	const out: BookingSeller['hours'] = {};
	for (const [d, ranges] of Object.entries(hours))
		if (ranges.length) out[d] = [...ranges].sort((a, b) => a[0].localeCompare(b[0]));
	return out;
}

/** One-line summary: "Seg a Sex 09:00-12:00, 13:00-18:00". */
export function hoursSummary(hours: BookingSeller['hours']): string {
	const short: Record<string, string> = {
		'0': 'Dom',
		'1': 'Seg',
		'2': 'Ter',
		'3': 'Qua',
		'4': 'Qui',
		'5': 'Sex',
		'6': 'Sáb'
	};
	const groups: { days: string[]; text: string }[] = [];
	for (const { key } of WEEKDAYS) {
		const r = hours[key] ?? [];
		if (!r.length) continue;
		const text = r.map(([s, e]) => `${s}-${e}`).join(', ');
		const last = groups.at(-1);
		if (last?.text === text) last.days.push(short[key]);
		else groups.push({ days: [short[key]], text });
	}
	return groups
		.map((g) => `${g.days.length > 1 ? `${g.days[0]} a ${g.days.at(-1)}` : g.days[0]} ${g.text}`)
		.join(' · ');
}

/** Code answered by GET/PUT /forms/:id/booking. */
export type BookingProblem =
	'no_pipedrive_connection' | 'no_pipedrive_integration' | 'no_active_seller' | 'google_off';

export const BOOKING_PROBLEMS: Record<BookingProblem, { text: string; link?: string }> = {
	no_pipedrive_connection: { text: 'Conecte o Pipedrive em Configurações.', link: 'settings' },
	no_pipedrive_integration: { text: 'Ligue a integração com o Pipedrive deste formulário.' },
	no_active_seller: {
		text: 'Cadastre ao menos um atendente ativo em Configurações.',
		link: 'settings'
	},
	google_off: {
		text: 'Sem o Google conectado, a reunião sai sem link do Meet e a agenda considera só o Pipedrive.'
	}
};

/** Default meeting title: "Reunião: {first short text field id}". */
export function defaultSubject(fields: { id: string; type: string }[]): string {
	const f = fields.find((x) => x.type === 'short_text');
	return f ? `Reunião: {${f.id}}` : 'Reunião';
}

export function defaultBookingConfig(fields: { id: string; type: string }[]): BookingConfig {
	return { seller_ids: [], minutes: 30, days: 5, notice_hours: 2, subject: defaultSubject(fields) };
}

const BOOKING_FIELD_ERRORS: Record<string, string> = {
	seller_ids: 'Escolha ao menos uma pessoa para atender.',
	minutes: 'A duração precisa ficar entre 10 minutos e 4 horas.',
	days: 'Ofereça entre 1 e 30 dias úteis.',
	notice_hours: 'O aviso mínimo vai de 0 a 168 horas.',
	subject: 'Escreva o título da reunião (no máximo 200 caracteres).',
	stage_id: 'Escolha a etapa de novo.',
	label_ids: 'Escolha no máximo 20 etiquetas.',
	name: 'Informe o nome.',
	email: 'Informe um e-mail válido.',
	pipedrive_user_id: 'Escolha o usuário do Pipedrive.',
	hours: 'Confira os horários de atendimento.'
};

/** Friendly texts for the "booking.<field>: …" and "seller.<field>: …" details of the API. */
export function bookingDetails(details: string[]): string[] {
	const texts = details.map((d) => {
		const field = /^(?:booking|seller)\.([a-z_]+)/.exec(d)?.[1] ?? '';
		return BOOKING_FIELD_ERRORS[field] ?? 'Revise os dados da agenda.';
	});
	return [...new Set(texts)];
}
