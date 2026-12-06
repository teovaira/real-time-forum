import { ROUTES } from './core/constants.js';
import { registerRoute } from './core/router.js';
import { render as renderLogin } from './views/loginView.js';
import { render as renderRegister } from './views/registerView.js';
import { render as renderFeed } from './views/feedView.js';
import { render as renderPostDetail } from './views/postDetailView.js';
import { render as renderNewPost } from './views/newPostView.js';

registerRoute(ROUTES.LOGIN, renderLogin, { public: true });
registerRoute(ROUTES.REGISTER, renderRegister, { public: true });
registerRoute(ROUTES.FEED, renderFeed, { public: false });
registerRoute(ROUTES.NEW_POST, renderNewPost, { public: false });
registerRoute(ROUTES.POST, renderPostDetail, { public: false });