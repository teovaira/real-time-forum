import {test, expect} from 'vitest';
import {ROUTES, API} from './constants.js';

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

 test ('return the users api path', () =>{
    expect(API.users()).toBe('/api/users')
    });