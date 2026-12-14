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
/**
 * Formats an ISO timestamp as a human-readable elapsed time.
 *
 * @param {string} iso - The ISO timestamp to format.
 * @param {number} [nowMs=Date.now()] - The reference time in milliseconds.
 * @returns {string} The formatted relative time.
 */
export function formatRelative(iso, nowMs = Date.now()) {
    const date = new Date(iso);
    const seconds = Math.floor((nowMs - date.getTime()) / 1000);

    if (seconds < 60) {
        return 'just now';
    }

    const units = [
        ['year', 31536000],
        ['month', 2592000],
        ['day', 86400],
        ['hour', 3600],
        ['minute', 60]
    ];

    for (const [name, secondsInUnit] of units) {
        const count = Math.floor(seconds / secondsInUnit);

        if (count >= 1) {
            return count + ' ' + name + (count > 1 ? 's' : '') + ' ago';
        }
    }

    return 'just now';
}
