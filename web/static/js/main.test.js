/**
 * @file Tests route registration and public access configuration.
 * @module main.test
 */
import { describe, it, expect, vi } from 'vitest';
import { ROUTES } from './core/constants.js';
import { registerRoute } from './core/router.js';
import { render as renderLogin } from './views/loginView.js';
import './main.js';
import { render as renderRegister } from './views/registerView.js';
import { render as renderFeed } from './views/feedView.js';
import { render as renderNewPost } from './views/newPostView.js';
import { render as renderPostDetail } from './views/postDetailView.js';

vi.mock('./core/router.js', () => ({
  registerRoute: vi.fn(),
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

describe('Route registration', () => {
  it('registers the login route as public', () => {
    expect(registerRoute).toHaveBeenCalledWith(
      ROUTES.LOGIN,
      renderLogin,
      { public: true }
    );
  });

  it('registers the registration route as public', () => {
  expect(registerRoute).toHaveBeenCalledWith(
    ROUTES.REGISTER,
    renderRegister,
    { public: true }
    );
 });

 it('registers the feed route as protected', () => {
  expect(registerRoute).toHaveBeenCalledWith(
    ROUTES.FEED,
    renderFeed,
    { public: false }
     );
  });

    it('registers the new post route as protected', () => {
     expect(registerRoute).toHaveBeenCalledWith(
     ROUTES.NEW_POST,
     renderNewPost,
        { public: false }
     );
  });

  it('registers the post detail route as protected', () => {
  expect(registerRoute).toHaveBeenCalledWith(
    ROUTES.POST,
    renderPostDetail,
    { public: false }
  );
 });
});