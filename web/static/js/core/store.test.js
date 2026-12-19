import { describe, it, expect } from 'vitest';
import { createStore } from './store.js';
import { makeSelfUser } from '../../../testing/fixtures.js';

describe('createStore', () => {
  it('returns a value from the initial state', () => {
    const user = makeSelfUser();

    const initial = {
      currentUser: user,
      chatUsers: [],
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'ended',
    };

    const store = createStore(initial);

    expect(store.get('currentUser')).toEqual(user);
  });

  it('updates a state value using set', () => {
  const user = makeSelfUser();

  const store = createStore({
    currentUser: null,
    chatUsers: [],
    activeChatUserId: null,
    conversations: {},
    wsStatus: 'ended',
  });

  store.set({
    currentUser: user,
  });

  expect(store.get('currentUser')).toEqual(user);
});
});