// "Exportar CSV" of the responses tab. Made for Excel in Portuguese: ";" separator,
// UTF-8 with BOM (accents open right) and CRLF lines. Google Sheets reads it too.
import { formatMeeting } from './booking.ts';
import { friendlyError, deliveryStatusLabel } from './integrations.ts';
import type { Field } from './forms.ts';
import { levelInfo } from './score.ts';
import {
	formatAnswer,
	INTEGRATION_LABELS,
	META_LABELS,
	type FormResponse,
	type ResponseDelivery
} from './responses.ts';
import type { META_KEYS } from './tracking.ts';

/** One cell: quoted when needed; formula-looking text is defused for spreadsheets. */
export function csvCell(value: string): string {
	// A cell starting with = + - @ runs as a formula in Excel (CSV injection).
	// A plain negative number is harmless.
	let v = /^[=+\-@\t\r]/.test(value) && !/^-\d+$/.test(value) ? `'${value}` : value;
	if (/[";\r\n]/.test(v)) v = `"${v.replaceAll('"', '""')}"`;
	return v;
}

export function toCsv(rows: string[][]): string {
	return '\uFEFF' + rows.map((r) => r.map(csvCell).join(';')).join('\r\n') + '\r\n';
}

const pad = (n: number) => String(n).padStart(2, '0');
/** dd/mm/aaaa hh:mm in local time. */
export function csvDate(iso: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return iso;
	return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** "Enviado", "Pendente" or "Falhou: <motivo>". */
export function deliveryText(d: ResponseDelivery): string {
	const label = deliveryStatusLabel(d.status);
	const why = d.status === 'failed' ? friendlyError(d.last_error) : '';
	return why ? `${label}: ${why}` : label;
}

/** Same columns as the table: date, questions, lead source, then one per integration. */
export function responsesCsv(
	questions: Field[],
	responses: FormResponse[],
	metaCols: (typeof META_KEYS)[number][]
): string {
	const kinds = (Object.keys(INTEGRATION_LABELS) as ResponseDelivery['kind'][]).filter((k) =>
		responses.some((r) => r.deliveries?.some((d) => d.kind === k))
	);
	const withBooking = responses.some((r) => r.booking);
	const scored = responses.some((r) => r.score);
	const header = [
		'Enviada em',
		...(scored ? ['Pontuação', 'Temperatura'] : []),
		...questions.map((q) => q.label || 'Sem título'),
		...metaCols.map((k) => META_LABELS[k]),
		...kinds.map((k) => INTEGRATION_LABELS[k]),
		...(withBooking ? ['Reunião', 'Atendente'] : [])
	];
	const rows = responses.map((r) => [
		csvDate(r.submitted_at),
		...(scored
			? [r.score ? String(r.score.points) : '', r.score ? levelInfo(r.score.level).label : '']
			: []),
		...questions.map((q) => {
			const text = formatAnswer(q, r.answers[q.id]);
			// "+55 (11) 99999-8888" would be a formula in Excel: keep the country code, drop "+".
			return q.type === 'phone' ? text.replace(/^\+/, '') : text;
		}),
		...metaCols.map((k) => r.meta?.[k] ?? ''),
		...kinds.map((k) => {
			const d = r.deliveries?.find((x) => x.kind === k);
			return d ? deliveryText(d) : '';
		}),
		...(withBooking
			? [
					r.booking
						? formatMeeting(r.booking.start_at) +
							(r.booking.status === 'failed' ? ' (falhou no Pipedrive)' : '')
						: '',
					r.booking?.seller ?? ''
				]
			: [])
	]);
	return toCsv([header, ...rows]);
}

/** File name like "aplicacao-mentoria-v3-respostas.csv". */
export function csvFileName(title: string, version: number): string {
	const slug = title
		.normalize('NFD')
		.replace(/[\u0300-\u036f]/g, '')
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '')
		.slice(0, 60);
	return `${slug || 'formulario'}-v${version}-respostas.csv`;
}
