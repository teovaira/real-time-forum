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
});