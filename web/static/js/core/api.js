/**
 * @file Provides the HTTP API client and API error type.
 * @module core/api
 */

/**
 * Represents an unsuccessful HTTP API response.
 */
export class ApiError extends Error {
  /** @type {number} */
  status;

  /** @type {import('./types.js').ErrorCode} */
  code;

  /** @type {Object.<string, string>|undefined} */
  fields;

  /**
   * Creates an API request error.
   *
   * @param {number} status - The HTTP response status.
   * @param {import('./types.js').ErrorCode} code - The API error code.
   * @param {string} message - The error message.
   * @param {Object.<string, string>} [fields] - Field-specific validation errors.
   */
  constructor(status, code, message, fields) {
    super(message);

    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

/**
 * Creates an API client with injectable dependencies.
 *
 * @param {Object} options - The client dependencies.
 * @param {Function} options.fetchImpl - The fetch implementation.
 * @param {Function} [options.onUnauthorized] - Called for 401 responses with
 *   the unauthorized error code, before the request Promise rejects with ApiError.
 * @returns {{get: Function, post: Function}} The API client.
 */
export function createApi({ fetchImpl, onUnauthorized }) {
  async function parseResponse(response) {
    const data = await response.json();

    if (!response.ok) {
      if (response.status === 401 && data.error.code === 'unauthorized') {
        onUnauthorized?.();
      }

      throw new ApiError(response.status, data.error.code, data.error.message, data.error.fields);
    }

    return data;
  }
  return {
    /**
     * Sends a GET request and returns the parsed JSON response.
     *
     * @param {string} path - The request path.
     * @returns {Promise<*>} The response data.
     * @throws {ApiError} If the HTTP response is unsuccessful with a valid error envelope.
     * @throws {Error} Network and response parsing errors are propagated without wrapping.
     */
    async get(path) {
      const response = await fetchImpl(path, {
        method: 'GET',
      });

      return parseResponse(response);
    },

    /**
     * Sends a POST request with an optional JSON body.
     *
     * @param {string} path - The request path.
     * @param {*} [body] - The request body.
     * @returns {Promise<*>} The response data, or undefined for a 204 response.
     * @throws {ApiError} If the HTTP response is unsuccessful with a valid error envelope.
     * @throws {Error} Network and response parsing errors are propagated without wrapping.
     */
    async post(path, body) {
      const options = {
        method: 'POST',
      };

      if (body !== undefined) {
        options.headers = {
          'Content-Type': 'application/json',
        };

        options.body = JSON.stringify(body);
      }

      const response = await fetchImpl(path, options);

      if (response.status === 204) {
        return undefined;
      }

      return parseResponse(response);
    },
  };
}

/**
 * The shared API client using the global fetch implementation.
 */
export const api = createApi({
  fetchImpl: (...args) => globalThis.fetch(...args),
});
