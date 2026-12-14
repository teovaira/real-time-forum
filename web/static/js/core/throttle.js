/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides function throttling utilities.
 * @module core/throttle
 */

/**
 * Limits how frequently a function can execute, with leading and trailing calls.
 * @param {Function} fn - The function to throttle.
 * @param {number} waitMs - The minimum interval in milliseconds.
 * @returns {Function & {cancel: Function}} The throttled function with a cancellation method.
 */
export function throttle(fn, waitMs) {
    let lastCall = -Infinity;
    let timerId = null;
    let lastArgs;
    let lastThis;

    function throttled(...args) {
        const now = Date.now();
        const remaining = waitMs - (now - lastCall);

        lastArgs = args;
        lastThis = this;

        if (remaining <= 0) {
            if (timerId !== null) {
                clearTimeout(timerId);
                timerId = null;
            }

            lastCall = now;
            return fn.apply(lastThis, lastArgs);
        }

        if (timerId === null) {
            timerId = setTimeout(() => {
                timerId = null;
                lastCall = Date.now();

                fn.apply(lastThis, lastArgs);
            }, remaining);
        }
    }

    throttled.cancel = function () {
        if (timerId !== null) {
            clearTimeout(timerId);
            timerId = null;
        }

        lastCall = -Infinity;
        lastArgs = undefined;
        lastThis = undefined;
    };

    return throttled;
}