/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides the application state store.
 * @module core/store
 */

/**
 * Creates an application state store.
 * @param {import('./types.js').StoreState} initial - The initial application state.
 * @returns {{get: Function, set: Function, subscribe: Function}} The state store.
 */
export function createStore(initial) {
  const state = { ...initial };
  const subscribers = new Map();

  return {
    get(key) {
      return state[key];
    },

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
export const store = {
  /**
   * Returns the value of a state key.
   * @param {string} key - The state key.
   * @returns {*} The stored value.
   */
  get(key) {
    throw new Error('not implemented');
  },

  /**
   * Updates part of the application state.
   * @param {Partial<import('./types.js').StoreState>} partial - The state updates.
   * @returns {void}
   */
  set(partial) {
    throw new Error('not implemented');
  },

  /**
   * Subscribes to changes of a state key.
   * @param {string} key - The state key.
   * @param {Function} fn - The subscriber callback.
   * @returns {Function} The unsubscribe function.
   */
  subscribe(key, fn) {
    throw new Error('not implemented');
  },
};
