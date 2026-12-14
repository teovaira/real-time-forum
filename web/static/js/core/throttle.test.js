import { describe, it, expect, vi } from 'vitest';
import { throttle } from './throttle.js';

describe('throttle', () => {
    it('executes the first call immediately', () => {
        vi.useFakeTimers();

        try {
            const fn = vi.fn();
            const throttled = throttle(fn, 1000);

            throttled();

            expect(fn).toHaveBeenCalledTimes(1);
        } finally {
            vi.useRealTimers();
        }
    });

    it('limits execution within the wait interval', () => {
        vi.useFakeTimers();

        try {
            const fn = vi.fn();
            const throttled = throttle(fn, 1000);

            throttled();

            vi.advanceTimersByTime(200);
            throttled();

            vi.advanceTimersByTime(200);
            throttled();

            expect(fn).toHaveBeenCalledTimes(1);
        } finally {
            vi.useRealTimers();
        }
    });
});