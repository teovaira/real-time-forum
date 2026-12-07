function validateId(id) {
    if (!Number.isInteger(id) || id <= 0) {
        throw new Error('ID must be a positive integer');
    }
}

export const ROUTES = {
        LOGIN: '#/login',
        REGISTER: '#/register',
        FEED: '#/',
        POST: '#/post/:id',
        NEW_POST: '#/post/new',
};      

export const API = {
    me: () => '/api/me',
    users: () => '/api/users',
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
    post: (id) => {
    validateId(id);
    return `/api/posts/${id}`;
    },
    comments: (postId) => {
    validateId(postId);
    return `/api/posts/${postId}/comments`;
    },
    markRead: (userId) => {
    validateId(userId);
    return `/api/messages/${userId}/read`;
    },
    messages: (userId, before) => {
    validateId(userId);

    const path = `/api/messages/${userId}`;

    if (before === undefined || before === null) {
        return path;
    }

    return `${path}?before=${before}`;
    },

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
};

export const WS_EVENTS = {
    MESSAGE_SEND: 'message.send',
    MESSAGE_NEW: 'message.new',
    PRESENCE_UPDATE: 'presence.update',
    ERROR: 'error',
};

export const LIMITS ={
    FEED_PAGE_SIZE: 20,
    MESSAGES_PAGE_SIZE: 10,
    SCROLL_THROTTLE_MS: 250,
    SCROLL_LOAD_THRESHOLD_PX: 80,
    RECONNECT_MIN_MS: 1000,
    RECONNECT_MAX_MS: 30000,
};