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
  const calls = [];

  async function fakeFetch(path, options = {}) {
    const method = options.method || 'GET';
    const body = options.body === undefined
      ? undefined
      : JSON.parse(options.body);

    calls.push({
      method,
      url: path,
      body,
    });

    const pathname = path.split('?')[0];
    const key = `${method} ${pathname}`;
    const route = routes[key];

    const result = typeof route === 'function'
      ? route()
      : route;

    if (
      result.status === 204 &&
      (result.body === undefined || result.body === null)
    ) {
      return new Response(null, {
        status: 204,
      });
    }

    return new Response(JSON.stringify(result.body), {
      status: result.status,
      headers: {
        'Content-Type': 'application/json',
      },
    });
  }

  fakeFetch.calls = calls;

  return fakeFetch;
}

/**
 * Creates a fake WebSocket for testing.
 */
export function createFakeSocket() {
  throw new Error('not implemented');
}
