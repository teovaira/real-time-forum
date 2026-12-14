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
    return function (...args) {
        return fn.apply(this, args);
    };
}
