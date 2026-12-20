/**
 * @file Provides the application state store.
 * @module core/store
 */

/**
 * Creates an application state store.
 *
 * State changes are detected using Object.is().
 * Arrays and objects must be replaced rather than mutated in place.
 *
 * @param {import('./types.js').StoreState} initial - The initial application state.
 * @returns {{get: Function, set: Function, subscribe: Function}} The state store.
 */
export function createStore(initial) {
  const state = { ...initial };
  const subscribers = new Map();

  return {
    /**
     * Returns the value of a state key.
     *
     * @param {string} key - The state key.
     * @returns {*} The stored value.
     */
    get(key) {
      return state[key];
    },

    /**
     * Updates part of the application state.
     *
     * All state keys are updated before subscribers are notified.
     * Only subscribers of changed keys are notified.
     *
     * @param {Partial<import('./types.js').StoreState>} partial - The state updates.
     * @returns {void}
     */
    set(partial) {
      const changedKeys = Object.keys(partial).filter(
        (key) => !Object.is(state[key], partial[key]),
      );

      Object.assign(state, partial);

      for (const key of changedKeys) {
        const listeners = subscribers.get(key);

        if (listeners) {
          for (const listener of [...listeners]) {
            listener(state[key]);
          }
        }
      }
    },

    /**
     * Subscribes to changes of a state key.
     *
     * The callback is invoked synchronously with the new value when the
     * subscribed key changes. It is not invoked on subscription.
     * A snapshot of the key's subscribers is used during notification.
     *
     * @param {string} key - The state key.
     * @param {Function} fn - The subscriber callback.
     * @returns {Function} The unsubscribe function.
     */
    subscribe(key, fn) {
      if (!subscribers.has(key)) {
        subscribers.set(key, new Set());
      }

      const listeners = subscribers.get(key);
      listeners.add(fn);

      return () => {
        listeners.delete(fn);
      };
    },
  };
}

/**
 * The shared application state store.
 */
export const store = createStore({
  currentUser: null,
  chatUsers: [],
  activeChatUserId: null,
  conversations: {},
  wsStatus: 'connecting',
});
