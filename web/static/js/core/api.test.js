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
});