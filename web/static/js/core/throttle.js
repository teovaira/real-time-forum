/**
 * @file Provides function throttling utilities.
 * @module core/throttle
 */

/**
 * Limits how frequently a function can execute, with leading and trailing calls.
 * Trailing calls preserve the latest arguments and context.
 * Cancellation discards pending calls and allows immediate execution again.
 *
 * @param {Function} fn - The function to throttle.
 * @param {number} waitMs - The minimum interval in milliseconds.
 * @returns {Function & {cancel: Function}} The throttled function with a cancellation method.
 */
export function throttle(fn, waitMs) {
    let lastCall = -Infinity;
    let timerId = null;
    let lastArgs;
    let lastThis;

    function invoke() {
        const args = lastArgs;
        const context = lastThis;

        lastArgs = undefined;
        lastThis = undefined;
        lastCall = Date.now();

        return fn.apply(context, args);
    }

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

            return invoke();
        }

        if (timerId === null) {
            timerId = setTimeout(() => {
                timerId = null;
                invoke();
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