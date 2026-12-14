import { describe, it, expect, vi } from 'vitest';
import { formatDateTime, formatRelative } from './time.js';

describe('formatDateTime', () => {
    it('formats an ISO timestamp into a readable date and time', () => {
        const date = new Date(2026, 10, 19, 18, 55);
        const iso = date.toISOString();

        expect(formatDateTime(iso)).toBe('19 Nov 2026, 18:55');
    });
});

describe('formatRelative', () => {
    const nowMs = Date.parse('2026-11-19T18:55:00Z');

    it.each([
        [0, 'just now'],
        [59, 'just now'],
        [60, '1 minute ago'],
        [120, '2 minutes ago'],
        [3600, '1 hour ago'],
        [7200, '2 hours ago'],
        [86400, '1 day ago'],
        [172800, '2 days ago'],
        [2592000, '1 month ago'],
        [5184000, '2 months ago'],
        [31536000, '1 year ago'],
        [63072000, '2 years ago']
    ])('formats %i elapsed seconds as %s', (seconds, expected) => {
        const iso = new Date(nowMs - seconds * 1000).toISOString();

        expect(formatRelative(iso, nowMs)).toBe(expected);
    });
});

describe('formatRelative edge cases', () => {
    it('uses the current time when nowMs is omitted', () => {
        vi.useFakeTimers();

        try {
            vi.setSystemTime(new Date('2026-11-19T18:55:00Z'));

            expect(formatRelative('2026-11-19T18:50:00Z'))
                .toBe('5 minutes ago');
        } finally {
            vi.useRealTimers();
        }
    });

    it('returns just now for future timestamps', () => {
        const nowMs = Date.parse('2026-11-19T18:55:00Z');

        expect(formatRelative('2026-11-19T19:00:00Z', nowMs))
            .toBe('just now');
    });

    it('preserves the fallback for invalid timestamps', () => {
        const nowMs = Date.parse('2026-11-19T18:55:00Z');

        expect(formatRelative('invalid-date', nowMs))
            .toBe('just now');
    });
});