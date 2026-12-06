import {test, expect} from 'vitest';
import {ROUTES} from './constants.js';

test('contains the expected application routes', () => {

    expect(ROUTES).toEqual({
        LOGIN: '#/login',
        REGISTER: '#/register',
        FEED: '#/',
        POST: '#/post/:id',
        NEW_POST: '#/post/new',
    });
});