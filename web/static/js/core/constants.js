/**
 * @file Defines application routes, API path builders, WebSocket events, and application limits.
 * @module core/constants
 */
/**
 * Ensures that an identifier is a positive integer.
 * @param {number} id - The identifier to validate.
 * @throws {Error} If the identifier is not a positive integer.
 */
function validateId(id) {
  if (!Number.isInteger(id) || id <= 0) {
    throw new Error('ID must be a positive integer');
  }
}

/** Hash-based application route patterns. */
export const ROUTES = {
  LOGIN: '#/login',
  REGISTER: '#/register',
  FEED: '#/',
  POST: '#/post/:id',
  NEW_POST: '#/post/new',
};

/** API path builders for authentication, posts, comments, messages, and reactions. */
export const API = {
  /**
   * Builds the registration API path.
   * @returns {string} The API path.
   */
  register: () => '/api/register',
  /**
   * Builds the login API path.
   * @returns {string} The API path.
   */
  login: () => '/api/login',
  /**
   * Builds the logout API path.
   * @returns {string} The API path.
   */
  logout: () => '/api/logout',
  /**
   * Builds the current user API path.
   * @returns {string} The API path.
   */
  me: () => '/api/me',
  /**
   * Builds the users API path.
   * @returns {string} The API path.
   */
  users: () => '/api/users',
  /**
   * Builds the categories API path.
   * @returns {string} The API path.
   */
  categories: () => '/api/categories',
  /**
   * Builds the posts API path with optional query parameters.
   * Parameters follow a fixed order. Null and undefined values
   * and unknown keys are omitted; zero and empty strings are preserved.
   * @param {Object} [query={}] - Optional query parameters.
   * @param {number|string|null} [query.category] - Category identifier.
   * @param {string|null} [query.filter] - Post filter.
   * @param {number|null} [query.limit] - Maximum number of posts.
   * @param {number|null} [query.offset] - Number of posts to skip.
   * @returns {string} The API path with optional query parameters.
   */
  posts: (query = {}) => {
    const path = '/api/posts';
    const params = new URLSearchParams();
    const keys = ['category', 'filter', 'limit', 'offset'];

    for (const key of keys) {
      if (query[key] !== undefined && query[key] !== null) {
        params.append(key, query[key]);
      }
    }

    const queryString = params.toString();

    if (queryString === '') {
      return path;
    }

    return `${path}?${queryString}`;
  },
  /**
   * Builds the API path for a specific post.
   * @param {number} id - The post identifier.
   * @returns {string} The API path.
   * @throws {Error} If the identifier is not a positive integer.
   */
  post: (id) => {
    validateId(id);
    return `/api/posts/${id}`;
  },
  /**
   * Builds the comments API path for a specific post.
   * @param {number} postId - The post identifier.
   * @returns {string} The API path.
   * @throws {Error} If the identifier is not a positive integer.
   */
  comments: (postId) => {
    validateId(postId);
    return `/api/posts/${postId}/comments`;
  },
  /**
   * Builds the API path for marking a user's conversation as read.
   * @param {number} userId - The conversation user's identifier.
   * @returns {string} The API path.
   * @throws {Error} If the identifier is not a positive integer.
   */
  markRead: (userId) => {
    validateId(userId);
    return `/api/messages/${userId}/read`;
  },
  /**
   * Builds the messages API path for a specific user.
   * Null and undefined pagination parameters are omitted, while zero is preserved.
   * @param {number} userId - The conversation user's identifier.
   * @param {number|null} [before] - The message identifier used for pagination.
   * @returns {string} The API path with an optional pagination parameter.
   * @throws {Error} If the user identifier is not a positive integer.
   */
  messages: (userId, before) => {
    validateId(userId);

    const path = `/api/messages/${userId}`;

    if (before === undefined || before === null) {
      return path;
    }

    return `${path}?before=${before}`;
  },
  /**
   * Builds the API path for liking or disliking a post or comment.
   * @param {'post'|'comment'} target - The reaction target type.
   * @param {number} id - The target identifier.
   * @param {1|-1} value - The reaction value.
   * @returns {string} The reaction API path.
   * @throws {Error} If the target, identifier, or reaction value is invalid.
   */
  react: (target, id, value) => {
    if (target !== 'post' && target !== 'comment') {
      throw new Error('Invalid reaction target');
    }

    validateId(id);

    if (value !== 1 && value !== -1) {
      throw new Error('Invalid reaction value');
    }

    const resource = target === 'post' ? 'posts' : 'comments';
    const action = value === 1 ? 'like' : 'dislike';

    return `/api/${resource}/${id}/${action}`;
  },
  /**
   * Builds the WebSocket endpoint path.
   * @returns {string} The WebSocket path.
   */
  ws: () => '/ws',
};

/** WebSocket event names used by the application. */
export const WS_EVENTS = {
  MESSAGE_SEND: 'message.send',
  MESSAGE_NEW: 'message.new',
  PRESENCE_UPDATE: 'presence.update',
  ERROR: 'error',
};

/** Pagination, scroll handling, and WebSocket reconnection settings. */
export const LIMITS = {
  FEED_PAGE_SIZE: 20,
  MESSAGES_PAGE_SIZE: 10,
  SCROLL_THROTTLE_MS: 250,
  SCROLL_LOAD_THRESHOLD_PX: 80,
  RECONNECT_MIN_MS: 1000,
  RECONNECT_MAX_MS: 30000,
};
