/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides the WebSocket client for chat communication.
 * @module chat/socket
 */

/**
 * Creates a chat socket with injectable dependencies.
 * Reconnects with backoff except after a session-ending close code of 1008.
 * Allows connect() to be called again after the ended status.
 * @param {Object} options - The socket dependencies.
 * @param {string} options.url - The WebSocket URL.
 * @param {Function} options.WebSocketImpl - The WebSocket implementation.
 * @param {Function} options.onEvent - The incoming event handler.
 * @param {Function} options.onStatus - The connection status handler.
 * @param {Function} options.setTimeoutImpl - The timer implementation.
 * @returns {{connect: Function, sendMessage: Function, close: Function}}
 * The chat socket methods.
 */
export function createChatSocket({ url, WebSocketImpl, onEvent, onStatus, setTimeoutImpl }) {
  throw new Error('not implemented');
}
