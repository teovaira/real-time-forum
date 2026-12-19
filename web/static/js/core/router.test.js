import { describe, it, expect } from 'vitest';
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