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

    const response = await fakeFetch(API.posts({ category: 3, offset: 20 }), {
      method: 'GET',
    });

    expect(response.status).toBe(200);
    expect(await response.json()).toEqual(page);
  });

  it('distinguishes HTTP methods for the same path', async () => {
    const path = API.posts();

    const fakeFetch = createFakeFetch({
      [`GET ${path}`]: {
        status: 200,
        body: { posts: [], hasMore: false },
      },
      [`POST ${path}`]: {
        status: 201,
        body: { id: 42 },
      },
    });

    const getResponse = await fakeFetch(path, {
      method: 'GET',
    });

    const postResponse = await fakeFetch(path, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        title: 'Test post',
        body: 'Test content',
        categoryIds: [1],
      }),
    });

    expect(getResponse.status).toBe(200);
    expect(await getResponse.json()).toEqual({
      posts: [],
      hasMore: false,
    });

    expect(postResponse.status).toBe(201);
    expect(await postResponse.json()).toEqual({ id: 42 });
  });

  it('records the HTTP method and full request URL', async () => {
    const fakeFetch = createFakeFetch({
      [`GET ${API.posts()}`]: {
        status: 200,
        body: { posts: [], hasMore: false },
      },
    });

    const url = API.posts({
      category: 3,
      offset: 20,
    });

    await fakeFetch(url, {
      method: 'GET',
    });

    expect(fakeFetch.calls).toHaveLength(1);

    expect(fakeFetch.calls[0]).toMatchObject({
      method: 'GET',
      url: '/api/posts?category=3&offset=20',
    });
  });

  it('records the parsed JSON request body', async () => {
    const user = makeSelfUser();

    const body = {
      identifier: user.nickname,
      password: 'password123',
    };

    const fakeFetch = createFakeFetch({
      [`POST ${API.login()}`]: {
        status: 200,
        body: user,
      },
    });

    await fakeFetch(API.login(), {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    });

    expect(fakeFetch.calls).toHaveLength(1);

    expect(fakeFetch.calls[0]).toMatchObject({
      method: 'POST',
      url: API.login(),
      body,
    });
  });

  it('supports function routes with different responses on successive calls', async () => {
    const firstUser = makeSelfUser();
    const secondUser = makeSelfUser({ nickname: 'bob' });

    let requestCount = 0;

    const fakeFetch = createFakeFetch({
      [`GET ${API.me()}`]: () => {
        requestCount++;

        return {
          status: 200,
          body: requestCount === 1 ? firstUser : secondUser,
        };
      },
    });

    const firstResponse = await fakeFetch(API.me(), {
      method: 'GET',
    });

    const secondResponse = await fakeFetch(API.me(), {
      method: 'GET',
    });

    expect(await firstResponse.json()).toEqual(firstUser);
    expect(await secondResponse.json()).toEqual(secondUser);
    expect(requestCount).toBe(2);

    expect(fakeFetch.calls).toHaveLength(2);
  });

  it.each([undefined, null])(
    'returns a 204 response without a body when configured with %s',
    async (body) => {
      const fakeFetch = createFakeFetch({
        [`POST ${API.logout()}`]: {
          status: 204,
          body,
        },
      });

      const response = await fakeFetch(API.logout(), {
        method: 'POST',
      });

      expect(response.status).toBe(204);
      expect(response.ok).toBe(true);
      expect(response.body).toBeNull();
      expect(await response.text()).toBe('');
    },
  );

  it.each([undefined, 'text/plain'])(
    'rejects POST requests with a body and invalid Content-Type: %s',
    async (contentType) => {
      const user = makeSelfUser();

      const fakeFetch = createFakeFetch({
        [`POST ${API.login()}`]: {
          status: 200,
          body: user,
        },
      });

      const response = await fakeFetch(API.login(), {
        method: 'POST',
        headers: contentType === undefined ? {} : { 'Content-Type': contentType },
        body: JSON.stringify({
          identifier: user.nickname,
          password: 'password123',
        }),
      });

      expect(response.status).toBe(400);
      expect(response.ok).toBe(false);

      expect(await response.json()).toMatchObject({
        error: {
          code: 'bad_request',
        },
      });
    },
  );

  it('rejects requests to unconfigured routes', async () => {
    const fakeFetch = createFakeFetch({});

    await expect(
      fakeFetch(API.me(), {
        method: 'GET',
      }),
    ).rejects.toThrow('No fake route configured for GET /api/me');
  });

  it('accepts JSON content type with a charset parameter', async () => {
    const user = makeSelfUser();

    const fakeFetch = createFakeFetch({
      [`POST ${API.login()}`]: {
        status: 200,
        body: user,
      },
    });

    const response = await fakeFetch(API.login(), {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json; charset=utf-8',
      },
      body: JSON.stringify({
        identifier: user.nickname,
        password: 'password123',
      }),
    });

    expect(response.status).toBe(200);
    expect(await response.json()).toEqual(user);
  });

  it('rejects unconfigured routes even with an invalid content type', async () => {
    const fakeFetch = createFakeFetch({});

    await expect(
      fakeFetch(API.login(), {
        method: 'POST',
        body: JSON.stringify({
          identifier: 'alice',
          password: 'password123',
        }),
      }),
    ).rejects.toThrow('No fake route configured for POST /api/login');
  });

  it('rejects unconfigured routes before reporting malformed JSON', async () => {
    const fakeFetch = createFakeFetch({});

    await expect(
      fakeFetch(API.login(), {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: '{invalid json',
      }),
    ).rejects.toThrow('No fake route configured for POST /api/login');
  });

  it('rejects malformed JSON bodies for configured routes', async () => {
    const fakeFetch = createFakeFetch({
      [`POST ${API.login()}`]: {
        status: 200,
        body: makeSelfUser(),
      },
    });

    await expect(
      fakeFetch(API.login(), {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: '{invalid json',
      }),
    ).rejects.toBeInstanceOf(SyntaxError);
  });
});
