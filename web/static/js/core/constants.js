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
    messages: (userId, before) => ''
};
