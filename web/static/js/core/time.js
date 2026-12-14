/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides date and time formatting helpers.
 * @module core/time
 */

/**
 * Formats an ISO timestamp as a readable date and time.
 * @param {string} iso - The ISO timestamp.
 * @returns {string} The formatted date and time.
 */
/**
 * Formats an ISO timestamp into a readable local date and time.
 *
 * @param {string} iso - The ISO timestamp to format.
 * @returns {string} The formatted date and time.
 */
export function formatDateTime(iso) {
    const date = new Date(iso);

    return date.toLocaleString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
    });
}

/**
 * Formats an ISO timestamp as a relative time.
 * @param {string} iso - The ISO timestamp.
 * @param {number} [nowMs] - The reference time in milliseconds.
 * @returns {string} The formatted relative time.
 */
export function formatRelative(iso, nowMs) {
  throw new Error('not implemented');
}
