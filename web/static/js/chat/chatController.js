/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides the chat controller.
 * @module chat/chatController
 */

/**
 * Starts the chat controller and coordinates chat state and communication.
 * @param {Object} options - The chat controller dependencies.
 * @param {Object} options.socket - The WebSocket client.
 * @param {Object} options.api - The HTTP API client.
 * @param {Object} options.store - The application state store.
 * @param {{notifyNewMessage: Function}} options.notify - The notification handler.
 * @returns {{openConversation: Function, loadOlder: Function, send: Function, stop: Function}}
 * The chat controller methods.
 */
export function startChat({ socket, api, store, notify }) {
  throw new Error('not implemented');
}
