import { describe, it, expect } from 'vitest';
import { formatDateTime } from './time.js';

describe('formatDateTime', () => {
    it('formats an ISO timestamp into a readable date and time', () => {
        const date = new Date(2026, 10, 19, 18, 55);
        const iso = date.toISOString();

        expect(formatDateTime(iso)).toBe('19 Nov 2026, 18:55');
    });
});