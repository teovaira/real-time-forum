/**
 * @file Tests application constants, API path construction, and input validation.
 * @module core/constants.test
 */
import { test, expect } from 'vitest';
import { ROUTES, API, WS_EVENTS, LIMITS } from './constants.js';

test('contains the expected application routes', () => {
  expect(ROUTES).toEqual({
    LOGIN: '#/login',
    REGISTER: '#/register',
    FEED: '#/',
    POST: '#/post/:id',
    NEW_POST: '#/post/new',
  });
});

test('returns the register api path', () => {
  expect(API.register()).toBe('/api/register');
});

test('returns the logout api path', () => {
  expect(API.logout()).toBe('/api/logout');
});

test('returns the login api path', () => {
  expect(API.login()).toBe('/api/login');
});

test('returns the user api path', () => {
  expect(API.me()).toBe('/api/me');
});

test('return the users api path', () => {
  expect(API.users()).toBe('/api/users');
});

test('returns the categories api path', () => {
  expect(API.categories()).toBe('/api/categories');
});

test('returns the posts api path without query parameters', () => {
  expect(API.posts()).toBe('/api/posts');
});

test('returns the posts api path with a category parameter', () => {
  expect(API.posts({ category: 5 })).toBe('/api/posts?category=5');
});

test('omits null and undefined posts query parameters', () => {
  expect(
    API.posts({
      category: null,
      filter: undefined,
      limit: 20,
      offset: null,
    }),
  ).toBe('/api/posts?limit=20');

  expect(
    API.posts({
      category: null,
      filter: undefined,
    }),
  ).toBe('/api/posts');
});

test('returns the posts api path with query parameters in fixed order', () => {
  expect(
    API.posts({
      offset: 10,
      limit: 20,
      filter: 'mine',
      category: 5,
    }),
  ).toBe('/api/posts?category=5&filter=mine&limit=20&offset=10');
});

test('preserves zero and empty string posts query parameters', () => {
  expect(API.posts({ offset: 0 })).toBe('/api/posts?offset=0');
  expect(API.posts({ category: '' })).toBe('/api/posts?category=');
});

test('ignores unknown posts query parameters', () => {
  expect(API.posts({ category: 5, unknown: 'value' })).toBe('/api/posts?category=5');

  expect(API.posts({ unknown: 'value' })).toBe('/api/posts');
});

test('returns the post api path', () => {
  expect(API.post(15)).toBe('/api/posts/15');
  expect(API.post(32)).toBe('/api/posts/32');
});

test('rejects invalid comment post ids', () => {
  const invalidIds = [0, -1, 1.5, '15', null, undefined];

  for (const id of invalidIds) {
    expect(() => API.comments(id)).toThrow();
  }
});

test('rejects invalid post ids', () => {
  const invalidIds = [0, -1, 1.5, '15', null, undefined];

  for (const id of invalidIds) {
    expect(() => API.post(id)).toThrow();
  }
});

test('return the comments api path', () => {
  expect(API.comments(15)).toBe('/api/posts/15/comments');
  expect(API.comments(32)).toBe('/api/posts/32/comments');
});

test('return the markread api path', () => {
  expect(API.markRead(15)).toBe('/api/messages/15/read');
  expect(API.markRead(32)).toBe('/api/messages/32/read');
});

test('rejects invalid markRead user ids', () => {
  const invalidIds = [0, -1, 1.5, '15', null, undefined];

  for (const id of invalidIds) {
    expect(() => API.markRead(id)).toThrow();
  }
});
test('returns the messages api path without a before parameter', () => {
  expect(API.messages(15)).toBe('/api/messages/15');
  expect(API.messages(15, undefined)).toBe('/api/messages/15');
  expect(API.messages(15, null)).toBe('/api/messages/15');
});

test('returns the messages api path with a before parameter', () => {
  expect(API.messages(15, 80)).toBe('/api/messages/15?before=80');
  expect(API.messages(15, 0)).toBe('/api/messages/15?before=0');
});

test('rejects invalid messages user ids', () => {
  const invalidIds = [0, -1, 1.5, '15', null, undefined];

  for (const id of invalidIds) {
    expect(() => API.messages(id)).toThrow();
  }
});

test('returns the expected reaction api paths', () => {
  expect(API.react('post', 15, 1)).toBe('/api/posts/15/like');
  expect(API.react('post', 15, -1)).toBe('/api/posts/15/dislike');
  expect(API.react('comment', 15, 1)).toBe('/api/comments/15/like');
  expect(API.react('comment', 15, -1)).toBe('/api/comments/15/dislike');
});

test('rejects invalid reaction targets', () => {
  const invalidTargets = ['user', 'posts', '', null, undefined];

  for (const target of invalidTargets) {
    expect(() => API.react(target, 15, 1)).toThrow();
  }
});

test('rejects invalid reaction ids', () => {
  const invalidIds = [0, -1, 1.5, '15', null, undefined];

  for (const id of invalidIds) {
    expect(() => API.react('post', id, 1)).toThrow();
    expect(() => API.react('comment', id, 1)).toThrow();
  }
});

test('rejects invalid reaction values', () => {
  const invalidValues = [0, 2, -2, 1.5, '1', '-1', null, undefined];

  for (const value of invalidValues) {
    expect(() => API.react('post', 15, value)).toThrow();
    expect(() => API.react('comment', 15, value)).toThrow();
  }
});

test('returns the websocket api path', () => {
  expect(API.ws()).toBe('/ws');
});

test('contains the expected ws events', () => {
  expect(WS_EVENTS).toEqual({
    MESSAGE_SEND: 'message.send',
    MESSAGE_NEW: 'message.new',
    PRESENCE_UPDATE: 'presence.update',
    ERROR: 'error',
  });
});

test('contains the expect page limits', () => {
  expect(LIMITS).toEqual({
    FEED_PAGE_SIZE: 20,
    MESSAGES_PAGE_SIZE: 10,
    SCROLL_THROTTLE_MS: 250,
    SCROLL_LOAD_THRESHOLD_PX: 80,
    RECONNECT_MIN_MS: 1000,
    RECONNECT_MAX_MS: 30000,
  });
});
