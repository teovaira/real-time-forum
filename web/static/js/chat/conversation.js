/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides the chat conversation view and scroll helpers.
 * @module chat/conversation
 */

/**
 * Mounts the chat conversation view.
 * @param {HTMLElement} container - The conversation container.
 * @param {Object} controller - The chat controller.
 * @returns {Function} The unmount function.
 */
export function mountConversation(container, controller) {
  throw new Error('not implemented');
}

/**
 * Determines whether older messages should be loaded.
 * @param {Object} options - The scroll and loading state.
 * @param {number} options.scrollTop - The current scroll position.
 * @param {number} options.thresholdPx - The scroll threshold in pixels.
 * @param {boolean} options.loading - Whether messages are loading.
 * @param {boolean} options.hasMore - Whether older messages are available.
 * @returns {boolean} Whether older messages should be loaded.
 */
export function shouldLoadOlder({ scrollTop, thresholdPx, loading, hasMore }) {
  throw new Error('not implemented');
}

/**
 * Calculates the scroll position after older messages are prepended.
 * @param {number} prevHeight - The previous scroll height.
 * @param {number} newHeight - The updated scroll height.
 * @param {number} prevTop - The previous scroll position.
 * @returns {number} The adjusted scroll position.
 */
export function keepScrollOffset(prevHeight, newHeight, prevTop) {
  throw new Error('not implemented');
}
