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
    post: (id) => `/api/posts/${id}`,
    comments: (postId) => `/api/posts/${postId}/comments`,
    markRead: (userId) => `/api/messages/${userId}/read`,
    messages: (userId, before) => {
        const path = `/api/messages/${userId}`;

        if (before === undefined) {
            return path;
        }

        return `${path}?before=${before}`;
    },
};

export const WS_EVENTS = {
    MESSAGE_SEND: 'message.send',
    MESSAGE_NEW: 'message.new',
    PRESENCE_UPDATE: 'presence.update',
    ERROR: 'error',
};

export const LIMITS ={

};