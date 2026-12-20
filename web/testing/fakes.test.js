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

  it('matches routes without considering the query string', async () => {
  const page = {
    posts: [],
    hasMore: false,
  };

  const fakeFetch = createFakeFetch({
    [`GET ${API.posts()}`]: {
      status: 200,
      body: page,
    },
  });

  const response = await fakeFetch(
    API.posts({ category: 3, offset: 20 }),
    {
      method: 'GET',
    },
  );

  expect(response.status).toBe(200);
  expect(await response.json()).toEqual(page);
});
});