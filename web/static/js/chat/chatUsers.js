/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides pure chat user ordering and state update functions.
 * @module chat/chatUsers
 */

/**
 * Compares two chat users for sorting.
 * @param {import('../core/types.js').ChatUser} a - The first user.
 * @param {import('../core/types.js').ChatUser} b - The second user.
 * @returns {number} The comparison result.
 */
export function compareChatUsers(a, b) {
  throw new Error('not implemented');
}

/**
 * Returns a new sorted array of chat users.
 * @param {import('../core/types.js').ChatUser[]} users - The chat users.
 * @returns {import('../core/types.js').ChatUser[]} The sorted users.
 */
export function sortChatUsers(users) {
  throw new Error('not implemented');
}

/**
 * Applies an incoming message to the chat user list.
 * @param {import('../core/types.js').ChatUser[]} users - The chat users.
 * @param {import('../core/types.js').Message} message - The incoming message.
 * @param {Object} options - The current conversation context.
 * @param {number} options.currentUserId - The authenticated user's ID.
 * @param {number|null} options.activeUserId - The active conversation user's ID.
 * @returns {import('../core/types.js').ChatUser[]} The updated users.
 */
export function applyIncomingMessage(users, message, { currentUserId, activeUserId }) {
  throw new Error('not implemented');
}

/**
 * Updates a chat user's online status.
 * @param {import('../core/types.js').ChatUser[]} users - The chat users.
 * @param {number} userId - The user ID.
 * @param {boolean} online - The user's online status.
 * @returns {import('../core/types.js').ChatUser[]} The updated users.
 */
export function applyPresence(users, userId, online) {
  throw new Error('not implemented');
}

/**
 * Marks a user's conversation as read.
 * @param {import('../core/types.js').ChatUser[]} users - The chat users.
 * @param {number} userId - The user ID.
 * @returns {import('../core/types.js').ChatUser[]} The updated users.
 */
export function markRead(users, userId) {
  throw new Error('not implemented');
}
