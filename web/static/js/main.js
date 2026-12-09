/**
 * @file Registers application routes and starts the router.
 * @module main
 */

import { ROUTES } from './core/constants.js';
import { registerRoute, startRouter } from './core/router.js';
import { store } from './core/store.js';
import { render as renderLogin } from './views/loginView.js';
import { render as renderRegister } from './views/registerView.js';
import { render as renderFeed } from './views/feedView.js';
import { render as renderNewPost } from './views/newPostView.js';
import { render as renderPostDetail } from './views/postDetailView.js';

registerRoute(ROUTES.LOGIN, renderLogin, { public: true });
registerRoute(ROUTES.REGISTER, renderRegister, { public: true });
registerRoute(ROUTES.FEED, renderFeed, { public: false });

// Register the static route before the parameterized post detail route.
registerRoute(ROUTES.NEW_POST, renderNewPost, { public: false });
registerRoute(ROUTES.POST, renderPostDetail, { public: false });

startRouter({
  container: document.getElementById('app'),
  store,
});
