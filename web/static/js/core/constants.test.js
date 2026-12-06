import {test, expect} from 'vitest';
import {ROUTES, API, WS_EVENTS} from './constants.js';

test('contains the expected application routes', () => {

    expect(ROUTES).toEqual({
        LOGIN: '#/login',
        REGISTER: '#/register',
        FEED: '#/',
        POST: '#/post/:id',
        NEW_POST: '#/post/new',
    });
});

 test('returns the user api path', () => {
        expect(API.me()).toBe('/api/me')
    });

 test ('return the users api path', () => {
        expect(API.users()).toBe('/api/users')
    });

 test ('returns the post api path', () => {
        expect(API.post(15)).toBe('/api/posts/15');
        expect(API.post(32)).toBe('/api/posts/32');
    }); 

 test ('return the comments api path', () => {
        expect(API.comments(15)).toBe('/api/posts/15/comments');
        expect(API.comments(32)).toBe('/api/posts/32/comments');
    });

test ('return the markread api path', () => {
        expect(API.markRead(15)).toBe('/api/messages/15/read');
        expect(API.markRead(32)).toBe('/api/messages/32/read');
    });

test ('return the messages api path without a before', () => {
        expect(API.messages(15)).toBe('/api/messages/15');
});

test ('return the messages api path with a before', () => {
        expect(API.messages(15, 80)).toBe('/api/messages/15?before=80');
});

test ('contains the expected ws events', () => {
        expect(WS_EVENTS).toEqual({
            MESSAGE_SEND: 'message.send',
            MESSAGE_NEW: 'message.new',
            PRESENCE_UPDATE: 'presence.update',
            ERROR: 'error',
        });
});

