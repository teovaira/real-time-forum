import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { navigate } from './router.js';
import { ROUTES } from './constants.js';
import { makeSelfUser } from '../../../testing/fixtures.js';


let addEventListenerSpy;

beforeEach(() => {
  addEventListenerSpy = vi.spyOn(window, 'addEventListener');
});

afterEach(() => {
  for (const [type, listener] of addEventListenerSpy.mock.calls) {
    if (type === 'hashchange') {
      window.removeEventListener(type, listener);
    }
  }

  addEventListenerSpy.mockRestore();
});

describe('navigate', () => {
  it('updates the location hash to the requested route', () => {
    const originalUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.FEED);

      navigate(ROUTES.LOGIN);

      expect(window.location.hash).toBe(ROUTES.LOGIN);
    } finally {
      window.history.replaceState(null, '', originalUrl);
    }
  });
});

describe('startRouter', () => {
  it('renders the registered view for the current hash', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const originalUrl = window.location.href;
    const container = document.createElement('main');

    const store = {
      get: vi.fn().mockReturnValue(null),
    };

    const view = vi.fn((root) => {
      root.textContent = 'Login view';

      return () => {};
    });

    try {
      window.history.replaceState(null, '', ROUTES.LOGIN);

      registerRoute(ROUTES.LOGIN, view, {
        public: true,
      });

      startRouter({
        container,
        store,
      });

      expect(view).toHaveBeenCalledTimes(1);
      expect(container.textContent).toBe('Login view');
    } finally {
      window.history.replaceState(null, '', originalUrl);
    }
  });

  it('extracts parameters from a dynamic route', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const originalUrl = window.location.href;
  const container = document.createElement('main');

  const store = {
    get: vi.fn().mockReturnValue(null),
  };

  const view = vi.fn(() => () => {});

  try {
    window.history.replaceState(null, '', '#/post/42');

    registerRoute(ROUTES.POST, view, {
      public: true,
    });

    startRouter({
      container,
      store,
    });

    expect(view).toHaveBeenCalledTimes(1);

    const [root, params] = view.mock.calls[0];

    expect(root).toBe(container);
    expect(String(params.id)).toBe('42');
  } finally {
    window.history.replaceState(null, '', originalUrl);
  }
});

it('matches the new post route before the dynamic post route', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const originalUrl = window.location.href;
  const container = document.createElement('main');

  const store = {
    get: vi.fn().mockReturnValue(null),
  };

  const newPostView = vi.fn(() => () => {});
  const postDetailView = vi.fn(() => () => {});

  try {
    window.history.replaceState(null, '', ROUTES.NEW_POST);

    registerRoute(ROUTES.NEW_POST, newPostView, {
      public: true,
    });

    registerRoute(ROUTES.POST, postDetailView, {
      public: true,
    });

    startRouter({
      container,
      store,
    });

    expect(newPostView).toHaveBeenCalledWith(container, {});
    expect(postDetailView).not.toHaveBeenCalled();
  } finally {
    window.history.replaceState(null, '', originalUrl);
  }
});

it('redirects guests to login instead of rendering a protected route', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const originalUrl = window.location.href;
  const container = document.createElement('main');

  const store = {
    get: vi.fn().mockReturnValue(null),
  };

  const loginView = vi.fn(() => () => {});
  const feedView = vi.fn(() => () => {});

  try {
    window.history.replaceState(null, '', ROUTES.FEED);

    registerRoute(ROUTES.LOGIN, loginView, {
      public: true,
    });

    registerRoute(ROUTES.FEED, feedView);

    startRouter({
      container,
      store,
    });

    expect(window.location.hash).toBe(ROUTES.LOGIN);
    expect(feedView).not.toHaveBeenCalled();
  } finally {
    window.history.replaceState(null, '', originalUrl);
  }
});

it('allows authenticated users to access protected routes', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const previousUrl = window.location.href;

  try {
    window.history.replaceState(null, '', ROUTES.FEED);

    const container = document.createElement('div');
    const feedView = vi.fn(() => () => {});

    const store = {
      get: vi.fn().mockReturnValue(makeSelfUser()),
    };

    registerRoute(ROUTES.FEED, feedView);

    startRouter({ container, store });

    expect(feedView).toHaveBeenCalledTimes(1);
    expect(feedView).toHaveBeenCalledWith(container, {});
    expect(window.location.hash).toBe(ROUTES.FEED);
  } finally {
    window.history.replaceState(null, '', previousUrl);
  }
});

it('renders the new view when the hash changes', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const previousUrl = window.location.href;

  try {
    window.history.replaceState(null, '', ROUTES.LOGIN);

    const container = document.createElement('div');

    const loginView = vi.fn(() => () => {});
    const registerView = vi.fn(() => () => {});

    const store = {
      get: vi.fn().mockReturnValue(null),
    };

    registerRoute(ROUTES.LOGIN, loginView, { public: true });
    registerRoute(ROUTES.REGISTER, registerView, { public: true });

    startRouter({ container, store });

    expect(loginView).toHaveBeenCalledTimes(1);
    expect(registerView).not.toHaveBeenCalled();

    window.history.replaceState(null, '', ROUTES.REGISTER);
    window.dispatchEvent(new Event('hashchange'));

    expect(registerView).toHaveBeenCalledTimes(1);
    expect(registerView).toHaveBeenCalledWith(container, {});
    expect(loginView).toHaveBeenCalledTimes(1);
  } finally {
    window.history.replaceState(null, '', previousUrl);
  }
});

it('cleans up the previous view before rendering the next view', async () => {
  vi.resetModules();

  const { registerRoute, startRouter } = await import('./router.js');

  const previousUrl = window.location.href;

  try {
    window.history.replaceState(null, '', ROUTES.LOGIN);

    const container = document.createElement('div');

    const cleanup = vi.fn();
    const loginView = vi.fn(() => cleanup);
    const registerView = vi.fn(() => () => {});

    const store = {
      get: vi.fn().mockReturnValue(null),
    };

    registerRoute(ROUTES.LOGIN, loginView, { public: true });
    registerRoute(ROUTES.REGISTER, registerView, { public: true });

    startRouter({ container, store });

    expect(cleanup).not.toHaveBeenCalled();

    window.history.replaceState(null, '', ROUTES.REGISTER);
    window.dispatchEvent(new Event('hashchange'));

    expect(cleanup).toHaveBeenCalledTimes(1);
    expect(registerView).toHaveBeenCalledTimes(1);
    expect(cleanup).toHaveBeenCalledBefore(registerView);
  } finally {
    window.history.replaceState(null, '', previousUrl);
  }
});
});