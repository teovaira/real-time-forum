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

describe('throttle edge cases', () => {
  it('allows an immediate call after cancellation', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled('first');

      vi.advanceTimersByTime(200);
      throttled('second');

      throttled.cancel();
      throttled('third');

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn).toHaveBeenLastCalledWith('third');

      vi.advanceTimersByTime(1000);

      expect(fn).toHaveBeenCalledTimes(2);
    } finally {
      vi.useRealTimers();
    }
  });

  it('preserves the latest context for the trailing call', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      const first = { name: 'first' };
      const second = { name: 'second' };
      const third = { name: 'third' };

      throttled.call(first);

      vi.advanceTimersByTime(200);
      throttled.call(second);

      vi.advanceTimersByTime(200);
      throttled.call(third);

      vi.advanceTimersByTime(600);

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn.mock.contexts[0]).toBe(first);
      expect(fn.mock.contexts[1]).toBe(third);
    } finally {
      vi.useRealTimers();
    }
  });

  it('does not execute a trailing call without pending calls', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled();

      vi.advanceTimersByTime(2000);

      expect(fn).toHaveBeenCalledTimes(1);
    } finally {
      vi.useRealTimers();
    }
  });

  it('executes immediately after the wait interval has elapsed', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled('first');

      vi.advanceTimersByTime(1000);
      throttled('second');

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn).toHaveBeenLastCalledWith('second');
    } finally {
      vi.useRealTimers();
    }
  });
});

describe('throttle pending timer', () => {
  it('clears an outdated timer and supports subsequent trailing calls', () => {
    vi.useFakeTimers();

    try {
      vi.setSystemTime(0);

      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled('first');

      vi.advanceTimersByTime(200);
      throttled('second');

      vi.setSystemTime(1000);
      throttled('third');

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn).toHaveBeenLastCalledWith('third');

      vi.advanceTimersByTime(200);
      throttled('fourth');

      vi.advanceTimersByTime(799);

      expect(fn).toHaveBeenCalledTimes(2);

      vi.advanceTimersByTime(1);

      expect(fn).toHaveBeenCalledTimes(3);
      expect(fn).toHaveBeenLastCalledWith('fourth');

      vi.advanceTimersByTime(1000);

      expect(fn).toHaveBeenCalledTimes(3);
    } finally {
      vi.useRealTimers();
    }
  });
});

describe('throttle lifecycle', () => {
  it('handles cancellation without a pending timer', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled('first');
      throttled.cancel();
      throttled.cancel();

      throttled('second');

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn).toHaveBeenLastCalledWith('second');

      vi.advanceTimersByTime(1000);

      expect(fn).toHaveBeenCalledTimes(2);
    } finally {
      vi.useRealTimers();
    }
  });

  it('supports consecutive trailing execution cycles', () => {
    vi.useFakeTimers();

    try {
      const fn = vi.fn();
      const throttled = throttle(fn, 1000);

      throttled('first');

      vi.advanceTimersByTime(200);
      throttled('second');

      vi.advanceTimersByTime(800);

      expect(fn).toHaveBeenCalledTimes(2);
      expect(fn).toHaveBeenLastCalledWith('second');

      vi.advanceTimersByTime(200);
      throttled('third');

      vi.advanceTimersByTime(799);

      expect(fn).toHaveBeenCalledTimes(2);

      vi.advanceTimersByTime(1);

      expect(fn).toHaveBeenCalledTimes(3);
      expect(fn).toHaveBeenLastCalledWith('third');

      vi.advanceTimersByTime(1000);

      expect(fn).toHaveBeenCalledTimes(3);
    } finally {
      vi.useRealTimers();
    }
  });
});
