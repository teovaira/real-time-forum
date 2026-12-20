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
    const headers = new Headers(options.headers);
    const hasBody = options.body !== undefined;

    const contentType = headers
      .get('Content-Type')
      ?.split(';')[0]
      .trim()
      .toLowerCase();

    const invalidContentType =
      method === 'POST' &&
      hasBody &&
      contentType !== 'application/json';

    const body = !hasBody || invalidContentType
      ? undefined
      : JSON.parse(options.body);

    calls.push({
      method,
      url: path,
      body,
    });

    const pathname = path.split('?')[0];
    const key = `${method} ${pathname}`;

    if (!Object.hasOwn(routes, key)) {
      throw new Error(`No fake route configured for ${key}`);
    }

    if (invalidContentType) {
      return new Response(
        JSON.stringify({
          error: {
            code: 'bad_request',
            message: 'Content-Type must be application/json',
          },
        }),
        {
          status: 400,
          headers: {
            'Content-Type': 'application/json',
          },
        },
      );
    }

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