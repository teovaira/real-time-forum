import { describe, it, expect, vi } from 'vitest';
import { createStore, store } from './store.js';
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

  it('notifies a subscriber with the new state value', () => {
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
    expect(subscriber).toHaveBeenCalledWith('open');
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

  it('keeps other subscribers active when one unsubscribes', () => {
    const store = createStore({
      currentUser: null,
      chatUsers: [],
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'connecting',
    });

    const firstSubscriber = vi.fn();
    const secondSubscriber = vi.fn();

    const unsubscribe = store.subscribe('wsStatus', firstSubscriber);
    store.subscribe('wsStatus', secondSubscriber);

    firstSubscriber.mockClear();
    secondSubscriber.mockClear();

    store.set({
      wsStatus: 'open',
    });

    expect(firstSubscriber).toHaveBeenCalledTimes(1);
    expect(secondSubscriber).toHaveBeenCalledTimes(1);

    unsubscribe();

    store.set({
      wsStatus: 'ended',
    });

    expect(firstSubscriber).toHaveBeenCalledTimes(1);
    expect(secondSubscriber).toHaveBeenCalledTimes(2);
  });

  it('does not notify subscribers when the state value is unchanged', () => {
    const store = createStore({
      currentUser: null,
      chatUsers: [],
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'connecting',
    });

    const subscriber = vi.fn();

    store.subscribe('wsStatus', subscriber);

    store.set({
      wsStatus: 'connecting',
    });

    expect(subscriber).not.toHaveBeenCalled();
  });

  it('updates all state keys before notifying subscribers', () => {
    const user = makeSelfUser();

    const store = createStore({
      currentUser: null,
      chatUsers: [],
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'connecting',
    });

    const userSubscriber = vi.fn(() => {
      expect(store.get('wsStatus')).toBe('open');
    });

    const statusSubscriber = vi.fn(() => {
      expect(store.get('currentUser')).toBe(user);
    });

    store.subscribe('currentUser', userSubscriber);
    store.subscribe('wsStatus', statusSubscriber);

    store.set({
      currentUser: user,
      wsStatus: 'open',
    });

    expect(userSubscriber).toHaveBeenCalledTimes(1);
    expect(statusSubscriber).toHaveBeenCalledTimes(1);
  });

  it('does not skip subscribers when another callback unsubscribes them', () => {
    const store = createStore({
      currentUser: null,
      chatUsers: [],
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'connecting',
    });

    const secondSubscriber = vi.fn();

    const firstSubscriber = vi.fn(() => {
      unsubscribeSecond();
    });

    store.subscribe('wsStatus', firstSubscriber);

    const unsubscribeSecond = store.subscribe('wsStatus', secondSubscriber);

    store.set({
      wsStatus: 'open',
    });

    expect(firstSubscriber).toHaveBeenCalledTimes(1);
    expect(secondSubscriber).toHaveBeenCalledTimes(1);

    store.set({
      wsStatus: 'ended',
    });

    expect(firstSubscriber).toHaveBeenCalledTimes(2);
    expect(secondSubscriber).toHaveBeenCalledTimes(1);
  });

  it('notifies subscribers only when an array reference changes', () => {
    const chatUsers = [];

    const store = createStore({
      currentUser: null,
      chatUsers,
      activeChatUserId: null,
      conversations: {},
      wsStatus: 'connecting',
    });

    const subscriber = vi.fn();

    store.subscribe('chatUsers', subscriber);

    expect(subscriber).not.toHaveBeenCalled();

    store.set({ chatUsers });

    expect(subscriber).not.toHaveBeenCalled();

    const newChatUsers = [];

    store.set({
      chatUsers: newChatUsers,
    });

    expect(subscriber).toHaveBeenCalledTimes(1);
    expect(subscriber).toHaveBeenCalledWith(newChatUsers);
    expect(store.get('chatUsers')).toBe(newChatUsers);
  });
});

describe('store', () => {
  it('initializes the shared store with the agreed default state', () => {
    expect(store.get('currentUser')).toBeNull();
    expect(store.get('chatUsers')).toEqual([]);
    expect(store.get('activeChatUserId')).toBeNull();
    expect(store.get('conversations')).toEqual({});
    expect(store.get('wsStatus')).toBe('connecting');
  });
});
