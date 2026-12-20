/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides shared test doubles for HTTP and WebSocket communication.
 * @module testing/fakes
 */

/**
 * Creates a fake fetch implementation.
 * @param {Object} routes - The mocked routes.
 */
export function createFakeFetch(routes) {
  return async function fakeFetch(path, options = {}) {
    const method = options.method || 'GET';
    const pathname = path.split('?')[0];
    const key = `${method} ${pathname}`;
    const route = routes[key];

    return new Response(JSON.stringify(route.body), {
      status: route.status,
      headers: {
        'Content-Type': 'application/json',
      },
    });
  };
}

/**
 * Creates a fake WebSocket for testing.
 */
export function createFakeSocket() {
  throw new Error('not implemented');
}
