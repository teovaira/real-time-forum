import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { throttle } from './throttle.js';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('throttle', () => {
  it('executes the first call immediately', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled();

    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('limits execution within the wait interval', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled();

    vi.advanceTimersByTime(200);
    throttled();

    vi.advanceTimersByTime(200);
    throttled();

    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('executes a trailing call after the wait interval', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled();

    vi.advanceTimersByTime(200);
    throttled();

    vi.advanceTimersByTime(799);
    expect(fn).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(1);
    expect(fn).toHaveBeenCalledTimes(2);
  });

  it('uses the latest arguments for the trailing call', () => {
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
  });

  it('cancels a pending trailing call', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled();

    vi.advanceTimersByTime(200);
    throttled();

    throttled.cancel();

    vi.advanceTimersByTime(1000);

    expect(fn).toHaveBeenCalledTimes(1);
  });
});

describe('throttle edge cases', () => {
  it('allows an immediate call after cancellation', () => {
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
  });

  it('preserves the latest context for the trailing call', () => {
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
  });

  it('does not execute a trailing call without pending calls', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled();

    vi.advanceTimersByTime(2000);

    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('executes immediately after the wait interval has elapsed', () => {
    const fn = vi.fn();
    const throttled = throttle(fn, 1000);

    throttled('first');

    vi.advanceTimersByTime(1000);
    throttled('second');

    expect(fn).toHaveBeenCalledTimes(2);
    expect(fn).toHaveBeenLastCalledWith('second');
  });
});

describe('throttle pending timer', () => {
  it('clears an outdated timer and supports subsequent trailing calls', () => {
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
  });
});

describe('throttle lifecycle', () => {
  it('handles cancellation without a pending timer', () => {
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
  });

  it('supports consecutive trailing execution cycles', () => {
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
  });
});
