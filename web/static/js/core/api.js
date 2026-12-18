/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides the HTTP API client and API error type.
 * @module core/api
 */

/**
 * Represents an API request error.
 */
export class ApiError extends Error {
  /** @type {number} */
  status;

  /** @type {import('./types.js').ErrorCode} */
  code;

  /** @type {Object.<string, string>|undefined} */
  fields;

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
 * @param {Object} options - The client dependencies.
 * @param {Function} options.fetchImpl - The fetch implementation.
 * @param {Function} options.onUnauthorized - The unauthorized response handler.
 * @returns {{get: Function, post: Function}} The API client.
 */
export function createApi({ fetchImpl, onUnauthorized }) {
  return {
    async get(path) {
      const response = await fetchImpl(path, {
        method: 'GET',
      });

      const data = await response.json();

      if (!response.ok) {
        throw new ApiError(
          response.status,
          data.error.code,
          data.error.message,
          data.error.fields,
        );
      }

      return data;
    },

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

      const data = await response.json();

      if (!response.ok) {
        throw new ApiError(
          response.status,
          data.error.code,
          data.error.message,
          data.error.fields,
        );
      }

      return data;
    },
  };
}
/**
 * The shared API client.
 */
export const api = {
  /**
   * Sends a GET request.
   * @param {string} path - The request path.
   * @returns {Promise<*>} The response data.
   */
  async get(path) {
    throw new Error('not implemented');
  },

  /**
   * Sends a POST request.
   * @param {string} path - The request path.
   * @param {*} body - The request body.
   * @returns {Promise<*>} The response data.
   */
  async post(path, body) {
    throw new Error('not implemented');
  },
};
