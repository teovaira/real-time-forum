import { describe, it, expect, vi } from 'vitest';
import { createApi, ApiError, api } from './api.js';
import { API } from './constants.js';
import { makeSelfUser, loadContract } from '../../../testing/fixtures.js';
import { createFakeFetch } from '../../../testing/fakes.js';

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

  it('rejects with an ApiError for an unsuccessful GET request', async () => {
    const errorBody = {
      error: {
        code: 'not_found',
        message: 'Post not found',
      },
    };

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(errorBody), {
        status: 404,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    const request = client.get(API.post(42));

    await expect(request).rejects.toBeInstanceOf(ApiError);

    await expect(request).rejects.toMatchObject({
      status: 404,
      code: 'not_found',
      message: 'Post not found',
    });
  });

  it('rejects with an ApiError for an unsuccessful POST request', async () => {
    const errorBody = {
      error: {
        code: 'conflict',
        message: 'Nickname already exists',
      },
    };

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(errorBody), {
        status: 409,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    const request = client.post(API.register(), {
      nickname: 'eleana',
      age: 25,
      gender: 'female',
      firstName: 'Eleana',
      lastName: 'Test',
      email: 'eleana@example.com',
      password: 'password123',
    });

    await expect(request).rejects.toBeInstanceOf(ApiError);

    await expect(request).rejects.toMatchObject({
      status: 409,
      code: 'conflict',
      message: 'Nickname already exists',
    });
  });

  it('preserves validation fields in a 422 ApiError', async () => {
    const errorBody = loadContract('error-validation');

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(errorBody), {
        status: 422,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    const request = client.post(API.register(), {});

    await expect(request).rejects.toBeInstanceOf(ApiError);

    await expect(request).rejects.toMatchObject({
      status: 422,
      code: 'validation_failed',
      message: errorBody.error.message,
      fields: errorBody.error.fields,
    });
  });

  it('propagates network errors from fetch', async () => {
    const networkError = new TypeError('Failed to fetch');

    const fetchImpl = vi.fn().mockRejectedValue(networkError);

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    await expect(client.get(API.me())).rejects.toBe(networkError);
  });

  it('rejects when a successful response contains invalid JSON', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(
      new Response('This is not valid JSON', {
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

    await expect(client.get(API.me())).rejects.toBeInstanceOf(SyntaxError);
  });

  it('returns JSON data from a successful 201 response', async () => {
    const user = makeSelfUser();

    const body = {
      nickname: user.nickname,
      age: user.age,
      gender: user.gender,
      firstName: user.firstName,
      lastName: user.lastName,
      email: user.email,
      password: 'password123',
    };

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(user), {
        status: 201,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const client = createApi({
      fetchImpl,
      onUnauthorized: vi.fn(),
    });

    const result = await client.post(API.register(), body);

    expect(result).toEqual(user);
  });

  it('rejects invalid login credentials with a 401 ApiError', async () => {
    const errorBody = {
      error: {
        code: 'invalid_credentials',
        message: 'Invalid credentials',
      },
    };

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(errorBody), {
        status: 401,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const onUnauthorized = vi.fn();

    const client = createApi({
      fetchImpl,
      onUnauthorized,
    });

    const request = client.post(API.login(), {
      identifier: 'eleana',
      password: 'wrong-password',
    });

    await expect(request).rejects.toBeInstanceOf(ApiError);

    await expect(request).rejects.toMatchObject({
      status: 401,
      code: 'invalid_credentials',
      message: 'Invalid credentials',
      fields: undefined,
    });

    expect(onUnauthorized).not.toHaveBeenCalled();
  });

  it('calls onUnauthorized for a 401 unauthorized response', async () => {
    const errorBody = {
      error: {
        code: 'unauthorized',
        message: 'Authentication required',
      },
    };

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(errorBody), {
        status: 401,
        headers: {
          'Content-Type': 'application/json',
        },
      }),
    );

    const onUnauthorized = vi.fn();

    const client = createApi({
      fetchImpl,
      onUnauthorized,
    });

    await expect(client.get(API.me())).rejects.toMatchObject({
      status: 401,
      code: 'unauthorized',
      message: 'Authentication required',
    });

    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  it('rejects with ApiError for unauthorized responses without a callback', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          error: {
            code: 'unauthorized',
            message: 'Unauthorized',
          },
        }),
        {
          status: 401,
          headers: {
            'Content-Type': 'application/json',
          },
        },
      ),
    );

    const client = createApi({ fetchImpl });

    const request = client.get(API.me());

    await expect(request).rejects.toBeInstanceOf(ApiError);

    await expect(request).rejects.toMatchObject({
      status: 401,
      code: 'unauthorized',
      message: 'Unauthorized',
    });
  });
});

describe('api', () => {
  it('uses the global fetch implementation for GET requests', async () => {
    const user = makeSelfUser();

    const fetchImpl = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(user), {
        status: 200,
      }),
    );

    vi.stubGlobal('fetch', fetchImpl);

    try {
      const result = await api.get(API.me());

      expect(result).toEqual(user);

      expect(fetchImpl).toHaveBeenCalledTimes(1);

      expect(fetchImpl).toHaveBeenCalledWith(
        API.me(),
        expect.objectContaining({
          method: 'GET',
        }),
      );
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('uses the global fetch implementation for POST requests', async () => {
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

    vi.stubGlobal('fetch', fetchImpl);

    try {
      const result = await api.post(API.login(), body);

      expect(result).toEqual(user);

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
    } finally {
      vi.unstubAllGlobals();
    }
  });

  describe('API client integration', () => {
    it('sends and receives JSON through createFakeFetch', async () => {
      const user = makeSelfUser();

      const body = {
        identifier: user.nickname,
        password: 'password123',
      };

      const fetchImpl = createFakeFetch({
        [`POST ${API.login()}`]: {
          status: 200,
          body: user,
        },
      });

      const client = createApi({
        fetchImpl,
        onUnauthorized: vi.fn(),
      });

      const result = await client.post(API.login(), body);

      expect(result).toEqual(user);

      expect(fetchImpl.calls).toEqual([
        {
          method: 'POST',
          url: API.login(),
          body,
        },
      ]);
    });
  });
});
