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
    post: (id) => '',
    comments: (postid) => '',
    markRead: (userid) => '',
};
