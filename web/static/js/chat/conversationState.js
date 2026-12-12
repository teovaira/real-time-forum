/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides pure conversation state update functions.
 * @module chat/conversationState
 */

/**
 * Creates an empty conversation state.
 * @returns {import('../core/types.js').ConversationState} The empty conversation.
 */
export function emptyConversation() {
  throw new Error('not implemented');
}

/**
 * Prepends older messages to a conversation.
 * @param {import('../core/types.js').ConversationState} conv - The conversation state.
 * @param {import('../core/types.js').Message[]} messages - The older messages.
 * @param {boolean} hasMore - Whether more messages are available.
 * @returns {import('../core/types.js').ConversationState} The updated conversation.
 */
export function prependOlder(conv, messages, hasMore) {
  throw new Error('not implemented');
}

/**
 * Appends a message without introducing duplicates.
 * @param {import('../core/types.js').ConversationState} conv - The conversation state.
 * @param {import('../core/types.js').Message} message - The message to append.
 * @returns {import('../core/types.js').ConversationState} The updated conversation.
 */
export function appendMessage(conv, message) {
  throw new Error('not implemented');
}

/**
 * Updates the conversation loading state.
 * @param {import('../core/types.js').ConversationState} conv - The conversation state.
 * @param {boolean} loading - Whether messages are loading.
 * @returns {import('../core/types.js').ConversationState} The updated conversation.
 */
export function setLoading(conv, loading) {
  throw new Error('not implemented');
}

/**
 * Merges the latest messages into a conversation.
 * @param {import('../core/types.js').ConversationState} conv - The conversation state.
 * @param {import('../core/types.js').Message[]} messages - The latest messages.
 * @param {boolean} hasMore - Whether more messages are available.
 * @returns {import('../core/types.js').ConversationState} The updated conversation.
 */
export function mergeLatest(conv, messages, hasMore) {
  throw new Error('not implemented');
}
