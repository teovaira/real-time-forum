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

    it('executes a trailing call after the wait interval', () => {
    vi.useFakeTimers();

    try {
        const fn = vi.fn();
        const throttled = throttle(fn, 1000);

        throttled();

        vi.advanceTimersByTime(200);
        throttled();

        vi.advanceTimersByTime(799);
        expect(fn).toHaveBeenCalledTimes(1);

        vi.advanceTimersByTime(1);
        expect(fn).toHaveBeenCalledTimes(2);
    } finally {
        vi.useRealTimers();
    }
});

it('uses the latest arguments for the trailing call', () => {
    vi.useFakeTimers();

    try {
        const fn = vi.fn();
        const throttled = throttle(fn, 1000);

        throttled('first');

        vi.advanceTimersByTime(200);
        throttled('second');

        vi.advanceTimersByTime(200);
        throttled('third');

        vi.advanceTimersByTime(600);

        expect(fn).toHaveBeenCalledTimes(2);
        expect(fn).toHaveBeenLastCalledWith('third');
    } finally {
        vi.useRealTimers();
    }
});

it('cancels a pending trailing call', () => {
    vi.useFakeTimers();

    try {
        const fn = vi.fn();
        const throttled = throttle(fn, 1000);

        throttled();

        vi.advanceTimersByTime(200);
        throttled();

        throttled.cancel();

        vi.advanceTimersByTime(1000);

        expect(fn).toHaveBeenCalledTimes(1);
    } finally {
        vi.useRealTimers();
    }
});
});