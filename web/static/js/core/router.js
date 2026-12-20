/**
 * @file Provides application routing and authentication guards.
 * @module core/router
 */

import { ROUTES } from './constants.js';

const routes = [];

/**
 * Matches a route pattern against a location hash.
 *
 * @param {string} pattern - The registered route pattern.
 * @param {string} hash - The current location hash.
 * @returns {Object.<string, string>|null} The extracted string route parameters,
 *   or null if unmatched.
 */
function matchRoute(pattern, hash) {
  const patternParts = pattern.split('/');
  const hashParts = hash.split('/');

  if (patternParts.length !== hashParts.length) {
    return null;
  }

  const params = {};

  for (let i = 0; i < patternParts.length; i++) {
    const patternPart = patternParts[i];
    const hashPart = hashParts[i];

    if (patternPart.startsWith(':')) {
      if (hashPart === '') {
        return null;
      }

      params[patternPart.slice(1)] = hashPart;
    } else if (patternPart !== hashPart) {
      return null;
    }
  }

  return params;
}

/**
 * Registers a route and its associated view.
 * Routes are matched in registration order.
 * Route parameters are passed to views as strings.
 * Views are responsible for parameter validation.
 * @param {string} pattern - The route pattern.
 * @param {Function} view - The view rendering function returning a cleanup function.
 * @param {Object} [options] - The route options.
 * @param {boolean} [options.public=false] - Whether guests can access the route.
 * @returns {void}
 */
export function registerRoute(pattern, view, options = {}) {
  routes.push({
    pattern,
    view,
    options,
  });
}

/**
 * Navigates to the specified route.
 *
 * @param {string} hash - The destination route hash.
 * @returns {void}
 */
export function navigate(hash) {
  window.location.hash = hash;
}

/**
 * Starts the router, renders the initial route, and handles hash changes.
 * Empty hashes default to the feed route.
 * Guests attempting to access protected routes are redirected to login.
 * The previous view is cleaned up before the next view is rendered.
 * This function is called once during application startup.
 *
 * @param {Object} options - The router dependencies.
 * @param {HTMLElement} options.container - The view container.
 * @param {Object} options.store - The application state store.
 * @returns {void}
 */
export function startRouter({ container, store }) {
  let cleanup;

  function renderRoute() {
    const hash = window.location.hash || ROUTES.FEED;

    for (const route of routes) {
      const params = matchRoute(route.pattern, hash);

      if (params !== null) {
        if (!route.options.public && !store.get('currentUser')) {
          navigate(ROUTES.LOGIN);
          return;
        }

        if (typeof cleanup === 'function') {
          cleanup();
        }

        cleanup = route.view(container, params);
        return;
      }
    }

    window.location.replace(
  store.get('currentUser') ? ROUTES.FEED : ROUTES.LOGIN,
);
  }

  window.addEventListener('hashchange', renderRoute);

  renderRoute();
}