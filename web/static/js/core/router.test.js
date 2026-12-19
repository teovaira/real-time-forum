import { describe, it, expect, vi } from 'vitest';
import { navigate } from './router.js';
import { ROUTES } from './constants.js';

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
});