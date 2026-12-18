import { describe, it, expect, vi } from 'vitest';
import { createApi } from './api.js';
import { API } from './constants.js';
import { makeSelfUser } from '../../../testing/fixtures.js';

describe('createApi', () => {
  it('returns JSON data from a successful GET request', async () => {
    const user = makeSelfUser();

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(user), {
        status: 200,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    const result = await client.get(API.me());

    expect(result).toEqual(user);
  });

  it('sends a GET request to the requested path', async () => {
  const fetchImpl = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(makeSelfUser()), {
      status: 200,
    }),
  );

  const client = createApi({
    fetchImpl,
    onUnauthorized: vi.fn(),
  });

  await client.get(API.me());

  expect(fetchImpl).toHaveBeenCalledTimes(1);

  expect(fetchImpl).toHaveBeenCalledWith(
    API.me(),
    expect.objectContaining({
      method: 'GET',
    }),
  );
});

it('returns JSON data from a successful POST request', async () => {
  const user = makeSelfUser();

  const body = {
    identifier: user.nickname,
    password: 'password123',
  };

  const fetchImpl = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(user), {
      status: 200,
      headers: {
        'Content-Type': 'application/json',
      },
    }),
  );

  const client = createApi({
    fetchImpl,
    onUnauthorized: vi.fn(),
  });

  const result = await client.post(API.login(), body);

  expect(result).toEqual(user);
});

it('sends a POST request with a JSON body and content type', async () => {
  const user = makeSelfUser();

  const body = {
    identifier: user.nickname,
    password: 'password123',
  };

  const fetchImpl = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(user), {
      status: 200,
    }),
  );

  const client = createApi({
    fetchImpl,
    onUnauthorized: vi.fn(),
  });

  await client.post(API.login(), body);

  expect(fetchImpl).toHaveBeenCalledTimes(1);

  expect(fetchImpl).toHaveBeenCalledWith(
    API.login(),
    expect.objectContaining({
      method: 'POST',
      headers: expect.objectContaining({
        'Content-Type': 'application/json',
      }),
      body: JSON.stringify(body),
    }),
  );
});

it('handles a 204 response without parsing JSON', async () => {
  const response = new Response(null, {
    status: 204,
  });

  const jsonSpy = vi.spyOn(response, 'json');

  const fetchImpl = vi.fn().mockResolvedValue(response);

  const client = createApi({
    fetchImpl,
    onUnauthorized: vi.fn(),
  });

  const result = await client.post(API.logout());

  expect(result).toBeUndefined();
  expect(jsonSpy).not.toHaveBeenCalled();
});

it('sends a POST request without a body when no body is provided', async () => {
  const fetchImpl = vi.fn().mockResolvedValue(
    new Response(null, {
      status: 204,
    }),
  );

  const client = createApi({
    fetchImpl,
    onUnauthorized: vi.fn(),
  });

  await client.post(API.logout());

  expect(fetchImpl).toHaveBeenCalledTimes(1);

  const [path, options] = fetchImpl.mock.calls[0];

  expect(path).toBe(API.logout());
  expect(options.method).toBe('POST');
  expect(options).not.toHaveProperty('body');
  expect(new Headers(options.headers).has('Content-Type')).toBe(false);
});
});