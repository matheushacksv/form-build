import { describe, expect, it } from 'vitest';
import {
	bookingAllowed,
	copyHoursToWeekdays,
	defaultBookingConfig,
	defaultHours,
	formatMeeting,
	formatSlotDay,
	formatSlotTime,
	groupSlots,
	hoursError,
	hoursSummary,
	sampleSlots
} from './booking.ts';

describe('groupSlots', () => {
	it('groups by São Paulo day, not UTC day', () => {
		// 23:30 in São Paulo is already the next day in UTC.
		const days = groupSlots([
			'2026-12-21T09:00:00-03:00',
			'2026-12-21T23:30:00-03:00',
			'2026-12-22T09:00:00-03:00'
		]);
		expect(days.map((d) => d.key)).toEqual(['2026-12-21', '2026-12-22']);
		expect(days[0].times).toHaveLength(2);
	});
	it('ignores invalid dates', () => {
		expect(groupSlots(['nope'])).toEqual([]);
	});
});

describe('formatting', () => {
	it('uses Brasília time whatever the device zone', () => {
		expect(formatSlotTime('2026-12-21T12:00:00Z')).toBe('09:00');
		expect(formatMeeting('2026-12-21T12:30:00Z')).toBe('21/12 às 09:30');
		expect(formatSlotDay('2026-12-21T12:00:00Z')).toMatch(/21\/12/);
	});
});

describe('sampleSlots', () => {
	it('gives 3 business days of times', () => {
		const days = groupSlots(sampleSlots(new Date('2026-12-18T15:00:00Z')));
		expect(days).toHaveLength(3);
		expect(days[0].key).toBe('2026-12-21'); // Friday 18 -> Monday 21
	});
});

describe('hours', () => {
	it('default is Mon-Fri two ranges', () => {
		expect(hoursError(defaultHours())).toBe('');
		expect(hoursSummary(defaultHours())).toBe('Seg a Sex 09:00-12:00, 13:00-18:00');
	});
	it('rejects empty, inverted and overlapping ranges', () => {
		expect(hoursError({})).toMatch(/pelo menos um dia/);
		expect(hoursError({ '1': [['10:00', '09:00']] })).toMatch(/Segunda/);
		expect(
			hoursError({
				'2': [
					['09:00', '12:00'],
					['11:00', '13:00']
				]
			})
		).toMatch(/sobrepor/);
		expect(hoursError({ '1': [['', '09:00']] })).toMatch(/preencha/);
	});
	it('copies one day to the other business days', () => {
		const next = copyHoursToWeekdays({ '1': [['08:00', '12:00']] }, '1');
		expect(next['5']).toEqual([['08:00', '12:00']]);
		expect(next['6']).toBeUndefined();
	});
});

it('default config uses first short_text', () => {
	expect(
		defaultBookingConfig([
			{ id: 'a', type: 'email' },
			{ id: 'nome', type: 'short_text' }
		]).subject
	).toBe('Reunião: {nome}');
});

it('bookingAllowed', () => {
	expect(bookingAllowed({}, undefined)).toBe(true);
	expect(bookingAllowed({ show: 'hot' }, { points: 1, level: 'warm' })).toBe(false);
	expect(bookingAllowed({ show: 'warm' }, { points: 1, level: 'warm' })).toBe(true);
	expect(bookingAllowed(undefined, undefined)).toBe(false);
});
