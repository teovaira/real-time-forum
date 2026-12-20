/**
 * @file Provides shared test doubles for HTTP and WebSocket communication.
 * @module testing/fakes
 */

/**
  * Creates a fake fetch implementation for HTTP API tests.
 * No real network requests are performed.
 *
 * Routes are keyed by "METHOD /path", excluding the query string.
 * Each route provides a response descriptor or a synchronous function
 * returning one.
 *
  * Records requests in the calls array, including the HTTP method,
 * full request URL and parsed JSON body.
 * Requests without a body are recorded with body: undefined.
 *
 * Returns bodyless responses for 204 status with null or undefined body.
 * Returns 400 for configured POST requests with a body and invalid
 * JSON content type.
 * Rejects requests to unconfigured routes.
 *
 * @param {Object.<string, Object|Function>} routes - The mocked routes.
 * @returns {Function} The fake fetch implementation with a calls array.
 *
 * @example
 * const fetchImpl = createFakeFetch({
 *   'GET /api/me': { status: 200, body: user },
 * });
 *
 * @example
 * const fetchImpl = createFakeFetch({
 *   'POST /api/logout': { status: 204 },
 * });
 */
export function createFakeFetch(routes) {
  const calls = [];

  async function fakeFetch(path, options = {}) {
    const method = options.method || 'GET';
    const headers = new Headers(options.headers);
    const hasBody = options.body !== undefined;

    const pathname = path.split('?')[0];
    const key = `${method} ${pathname}`;
    const hasRoute = Object.hasOwn(routes, key);

    const contentType = headers
      .get('Content-Type')
      ?.split(';')[0]
      .trim()
      .toLowerCase();

    const invalidContentType =
      method === 'POST' &&
      hasBody &&
      contentType !== 'application/json';

    let body;

    try {
      if (hasBody && !invalidContentType) {
        body = JSON.parse(options.body);
      }
    } catch (error) {
      if (hasRoute) {
        throw error;
      }
    }

    calls.push({
      method,
      url: path,
      body,
    });

    if (!hasRoute) {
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

    const result = typeof route === 'function' ? route() : route;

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
