/**
 * @file Provides helpers for formatting absolute and relative timestamps.
 * @module core/time
 */

const MS_PER_SECOND = 1000;
const SECONDS_PER_MINUTE = 60;
const SECONDS_PER_HOUR = 60 * SECONDS_PER_MINUTE;
const SECONDS_PER_DAY = 24 * SECONDS_PER_HOUR;
const SECONDS_PER_MONTH = 30 * SECONDS_PER_DAY;
const SECONDS_PER_YEAR = 365 * SECONDS_PER_DAY;

const TIME_UNITS = [
  ['year', SECONDS_PER_YEAR],
  ['month', SECONDS_PER_MONTH],
  ['day', SECONDS_PER_DAY],
  ['hour', SECONDS_PER_HOUR],
  ['minute', SECONDS_PER_MINUTE],
];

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
    hour12: false,
  });
}

/**
 * Formats an ISO timestamp as a human-readable elapsed time.
 * Months and years use fixed durations of 30 and 365 days.
 * Future and invalid timestamps fall back to 'just now'.
 *
 * @param {string} iso - The ISO timestamp to format.
 * @param {number} [nowMs=Date.now()] - The reference time in milliseconds.
 * @returns {string} The formatted relative time.
 */
export function formatRelative(iso, nowMs = Date.now()) {
  const date = new Date(iso);
  const seconds = Math.floor((nowMs - date.getTime()) / MS_PER_SECOND);

  if (seconds < SECONDS_PER_MINUTE) {
    return 'just now';
  }

  for (const [name, secondsInUnit] of TIME_UNITS) {
    const count = Math.floor(seconds / secondsInUnit);

    if (count >= 1) {
      return count + ' ' + name + (count > 1 ? 's' : '') + ' ago';
    }
  }

  return 'just now';
}
