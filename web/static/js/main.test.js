/**
 * @file Tests route registration, public access configuration, and router startup.
 * @module main.test
 */

import { beforeAll, describe, it, expect, vi } from 'vitest';
import { ROUTES } from './core/constants.js';
import { registerRoute, startRouter } from './core/router.js';
import { store } from './core/store.js';
import { render as renderLogin } from './views/loginView.js';
import { render as renderRegister } from './views/registerView.js';
import { render as renderFeed } from './views/feedView.js';
import { render as renderNewPost } from './views/newPostView.js';
import { render as renderPostDetail } from './views/postDetailView.js';

vi.mock('./core/router.js', () => ({
  registerRoute: vi.fn(),
  startRouter: vi.fn(),
}));

vi.mock('./core/store.js', () => ({
  store: {},
}));

vi.mock('./views/loginView.js', () => ({
  render: vi.fn(),
}));

vi.mock('./views/registerView.js', () => ({
  render: vi.fn(),
}));

vi.mock('./views/feedView.js', () => ({
  render: vi.fn(),
}));

vi.mock('./views/postDetailView.js', () => ({
  render: vi.fn(),
}));

vi.mock('./views/newPostView.js', () => ({
  render: vi.fn(),
}));

let calls;
let startCalls;
let registerCallOrder;
let startCallOrder;
let container;

beforeAll(async () => {
  container = document.createElement('div');
  container.id = 'app';
  document.body.appendChild(container);

  await import('./main.js');

  calls = registerRoute.mock.calls.map(([path, render, options]) => ({
    path,
    render,
    options,
  }));

  startCalls = [...startRouter.mock.calls];
  registerCallOrder = [...registerRoute.mock.invocationCallOrder];
  startCallOrder = [...startRouter.mock.invocationCallOrder];
});

describe('Route registration', () => {
  it('registers the login route as public', () => {
    expect(calls).toContainEqual({
      path: ROUTES.LOGIN,
      render: renderLogin,
      options: { public: true },
    });
  });

  it('registers the registration route as public', () => {
    expect(calls).toContainEqual({
      path: ROUTES.REGISTER,
      render: renderRegister,
      options: { public: true },
    });
  });

  it('registers the feed route as protected', () => {
    expect(calls).toContainEqual({
      path: ROUTES.FEED,
      render: renderFeed,
      options: { public: false },
    });
  });

  it('registers the new post route as protected', () => {
    expect(calls).toContainEqual({
      path: ROUTES.NEW_POST,
      render: renderNewPost,
      options: { public: false },
    });
  });

  it('registers the post detail route as protected', () => {
    expect(calls).toContainEqual({
      path: ROUTES.POST,
      render: renderPostDetail,
      options: { public: false },
    });
  });

  it('registers the new post route before the post detail route', () => {
    const paths = calls.map((c) => c.path);
    expect(paths.indexOf(ROUTES.NEW_POST)).toBeLessThan(paths.indexOf(ROUTES.POST));
  });

  it('starts the router once with the application container and store', () => {
    expect(startCalls).toEqual([[{ container, store }]]);
  });

  it('starts the router after all routes have been registered', () => {
    expect(startCallOrder[0]).toBeGreaterThan(Math.max(...registerCallOrder));
  });
});
