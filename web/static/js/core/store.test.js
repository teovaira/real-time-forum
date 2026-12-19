import { describe, it, expect, vi } from 'vitest';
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

it('preserves other state values during a partial update', () => {
  const user = makeSelfUser();

  const store = createStore({
    currentUser: user,
    chatUsers: [],
    activeChatUserId: null,
    conversations: {},
    wsStatus: 'connecting',
  });

  store.set({
    wsStatus: 'open',
  });

  expect(store.get('wsStatus')).toBe('open');
  expect(store.get('currentUser')).toEqual(user);
  expect(store.get('chatUsers')).toEqual([]);
  expect(store.get('activeChatUserId')).toBeNull();
  expect(store.get('conversations')).toEqual({});
});

it('notifies a subscriber when the subscribed state key changes', () => {
  const store = createStore({
    currentUser: null,
    chatUsers: [],
    activeChatUserId: null,
    conversations: {},
    wsStatus: 'connecting',
  });

  const subscriber = vi.fn();

  store.subscribe('wsStatus', subscriber);

  subscriber.mockClear();

  store.set({
    wsStatus: 'open',
  });

  expect(subscriber).toHaveBeenCalledTimes(1);
});

it('stops notifying a subscriber after it unsubscribes', () => {
  const store = createStore({
    currentUser: null,
    chatUsers: [],
    activeChatUserId: null,
    conversations: {},
    wsStatus: 'connecting',
  });

  const subscriber = vi.fn();

  const unsubscribe = store.subscribe('wsStatus', subscriber);

  subscriber.mockClear();

  store.set({
    wsStatus: 'open',
  });

  expect(subscriber).toHaveBeenCalledTimes(1);

  unsubscribe();

  store.set({
    wsStatus: 'ended',
  });

  expect(subscriber).toHaveBeenCalledTimes(1);
});

it('notifies only subscribers of the updated state key', () => {
  const store = createStore({
    currentUser: null,
    chatUsers: [],
    activeChatUserId: null,
    conversations: {},
    wsStatus: 'connecting',
  });

  const userSubscriber = vi.fn();
  const statusSubscriber = vi.fn();

  store.subscribe('currentUser', userSubscriber);
  store.subscribe('wsStatus', statusSubscriber);

  userSubscriber.mockClear();
  statusSubscriber.mockClear();

  store.set({
    wsStatus: 'open',
  });

  expect(statusSubscriber).toHaveBeenCalledTimes(1);
  expect(userSubscriber).not.toHaveBeenCalled();
});
});