import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { navigate } from './router.js';
import { ROUTES } from './constants.js';
import { makeSelfUser } from '../../../testing/fixtures.js';

let addEventListenerSpy;

beforeEach(() => {
  addEventListenerSpy = vi.spyOn(window, 'addEventListener');
});

afterEach(async () => {
  for (const [type, listener] of addEventListenerSpy.mock.calls) {
    if (type === 'hashchange') {
      window.removeEventListener(type, listener);
    }
  }

  addEventListenerSpy.mockRestore();

  await new Promise((resolve) => setTimeout(resolve, 0));
});

describe('navigate', () => {
  it('updates the location hash to the requested route', () => {
    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.FEED);

      navigate(ROUTES.LOGIN);

      expect(window.location.hash).toBe(ROUTES.LOGIN);
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });
});

describe('startRouter', () => {
  it('renders the registered view for the current hash', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.LOGIN);

      const container = document.createElement('div');
      const view = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.LOGIN, view, { public: true });

      startRouter({ container, store });

      expect(view).toHaveBeenCalledTimes(1);
      expect(view).toHaveBeenCalledWith(container, {});
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('extracts parameters from a dynamic route', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', '#/post/42');

      const container = document.createElement('div');
      const view = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.POST, view, { public: true });

      startRouter({ container, store });

      expect(view).toHaveBeenCalledTimes(1);

      const [root, params] = view.mock.calls[0];

      expect(root).toBe(container);
      expect(params.id).toBe('42');
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it.each(['#/post/', '#/post/42/extra', '#/post'])(
    'does not match malformed post route %s',
    async (hash) => {
      vi.resetModules();

      const { registerRoute, startRouter } = await import('./router.js');

      const previousUrl = window.location.href;

      try {
        window.history.replaceState(null, '', hash);

        const container = document.createElement('div');

        const postView = vi.fn(() => () => {});
        const feedView = vi.fn(() => () => {});

        const store = {
          get: vi.fn().mockReturnValue(makeSelfUser()),
        };

        registerRoute(ROUTES.POST, postView);
        registerRoute(ROUTES.FEED, feedView);

        startRouter({ container, store });

        await vi.waitFor(() => {
          expect(feedView).toHaveBeenCalledTimes(1);
        });

        expect(postView).not.toHaveBeenCalled();
        expect(window.location.hash).toBe(ROUTES.FEED);
        expect(feedView).toHaveBeenCalledWith(container, {});
      } finally {
        window.history.replaceState(null, '', previousUrl);
      }
    },
  );

  it('matches the new post route before the dynamic post route', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.NEW_POST);

      const container = document.createElement('div');

      const newPostView = vi.fn(() => () => {});
      const postView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.NEW_POST, newPostView, { public: true });
      registerRoute(ROUTES.POST, postView, { public: true });

      startRouter({ container, store });

      expect(newPostView).toHaveBeenCalledTimes(1);
      expect(newPostView).toHaveBeenCalledWith(container, {});
      expect(postView).not.toHaveBeenCalled();
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('redirects guests to login instead of rendering a protected route', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.FEED);

      const previousHistoryLength = window.history.length;

      const container = document.createElement('div');

      const feedView = vi.fn(() => () => {});
      const loginView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.LOGIN, loginView, { public: true });
      registerRoute(ROUTES.FEED, feedView);

      startRouter({ container, store });

      expect(window.location.hash).toBe(ROUTES.LOGIN);
      expect(feedView).not.toHaveBeenCalled();

      await vi.waitFor(() => {
        expect(loginView).toHaveBeenCalledTimes(1);
      });

      expect(window.history.length).toBe(previousHistoryLength);
    } finally {
      window.history.replaceState(null, '', previousUrl);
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

  it('redirects guests to the login view when navigating to a protected route', async () => {
    vi.resetModules();

    const { registerRoute, startRouter, navigate } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', ROUTES.REGISTER);

      const container = document.createElement('div');
      const registerCleanup = vi.fn();

      const registerView = vi.fn(() => registerCleanup);
      const loginView = vi.fn(() => () => {});
      const feedView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.REGISTER, registerView, { public: true });
      registerRoute(ROUTES.LOGIN, loginView, { public: true });
      registerRoute(ROUTES.FEED, feedView);

      startRouter({ container, store });

      expect(registerView).toHaveBeenCalledTimes(1);
      expect(registerCleanup).not.toHaveBeenCalled();

      navigate(ROUTES.FEED);

      await vi.waitFor(() => {
        expect(loginView).toHaveBeenCalledTimes(1);
      });

      expect(window.location.hash).toBe(ROUTES.LOGIN);
      expect(feedView).not.toHaveBeenCalled();
      expect(loginView).toHaveBeenCalledWith(container, {});
      expect(registerCleanup).toHaveBeenCalledTimes(1);
      expect(registerCleanup).toHaveBeenCalledBefore(loginView);
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('redirects guests to login when the initial hash is empty', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', window.location.pathname);

      const container = document.createElement('div');

      const loginView = vi.fn(() => () => {});
      const feedView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.LOGIN, loginView, { public: true });
      registerRoute(ROUTES.FEED, feedView);

      expect(window.location.hash).toBe('');

      startRouter({ container, store });

      expect(window.location.hash).toBe(ROUTES.LOGIN);
      expect(feedView).not.toHaveBeenCalled();
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('redirects guests from an unknown route to login', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', '#/unknown');

      const previousHistoryLength = window.history.length;

      const container = document.createElement('div');
      const loginView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(null),
      };

      registerRoute(ROUTES.LOGIN, loginView, { public: true });

      startRouter({ container, store });

      expect(window.location.hash).toBe(ROUTES.LOGIN);

      await vi.waitFor(() => {
        expect(loginView).toHaveBeenCalledTimes(1);
      });

      expect(loginView).toHaveBeenCalledWith(container, {});
      expect(window.history.length).toBe(previousHistoryLength);
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('redirects authenticated users from unknown routes to feed with cleanup', async () => {
    vi.resetModules();

    const { registerRoute, startRouter, navigate } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', '#/post/42');

      const container = document.createElement('div');

      const postCleanup = vi.fn();
      const postView = vi.fn(() => postCleanup);
      const feedView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(makeSelfUser()),
      };

      registerRoute(ROUTES.POST, postView);
      registerRoute(ROUTES.FEED, feedView);

      startRouter({ container, store });

      expect(postView).toHaveBeenCalledTimes(1);
      expect(postCleanup).not.toHaveBeenCalled();

      const previousHistoryLength = window.history.length;

      navigate('#/unknown');

      await vi.waitFor(() => {
        expect(feedView).toHaveBeenCalledTimes(1);
      });

      expect(window.location.hash).toBe(ROUTES.FEED);
      expect(feedView).toHaveBeenCalledWith(container, {});
      expect(postCleanup).toHaveBeenCalledTimes(1);
      expect(postCleanup).toHaveBeenCalledBefore(feedView);
      expect(window.history.length).toBe(previousHistoryLength + 1);
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });

  it('renders the feed for authenticated users when the initial hash is empty', async () => {
    vi.resetModules();

    const { registerRoute, startRouter } = await import('./router.js');

    const previousUrl = window.location.href;

    try {
      window.history.replaceState(null, '', window.location.pathname);

      const container = document.createElement('div');
      const feedView = vi.fn(() => () => {});
      const loginView = vi.fn(() => () => {});

      const store = {
        get: vi.fn().mockReturnValue(makeSelfUser()),
      };

      registerRoute(ROUTES.LOGIN, loginView, { public: true });
      registerRoute(ROUTES.FEED, feedView);

      expect(window.location.hash).toBe('');

      startRouter({ container, store });

      expect(feedView).toHaveBeenCalledTimes(1);
      expect(feedView).toHaveBeenCalledWith(container, {});
      expect(loginView).not.toHaveBeenCalled();
    } finally {
      window.history.replaceState(null, '', previousUrl);
    }
  });
});
