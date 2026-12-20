import { describe, it, expect } from 'vitest';
import { createFakeFetch } from './fakes.js';
import { makeSelfUser } from './fixtures.js';
import { API } from '../static/js/core/constants.js';

describe('createFakeFetch', () => {
  it('returns a configured JSON response for a matching route', async () => {
    const user = makeSelfUser();

    const fakeFetch = createFakeFetch({
      [`GET ${API.me()}`]: {
        status: 200,
        body: user,
      },
    });

    const response = await fakeFetch(API.me(), {
      method: 'GET',
    });

    expect(response).toBeInstanceOf(Response);
    expect(response.status).toBe(200);
    expect(response.ok).toBe(true);
    expect(await response.json()).toEqual(user);
  });
});