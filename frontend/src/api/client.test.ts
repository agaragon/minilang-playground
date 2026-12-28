import { describe, expect, it, vi } from 'vitest';
import { completed, jsonResponse } from '../test-fixtures';
import { ApiError, execute, isHealthy } from './client';

const stubFetch = (implementation: () => Promise<Response>) => {
  const fetch = vi.fn(implementation);
  vi.stubGlobal('fetch', fetch);
  return fetch;
};
const signal = new AbortController().signal;

describe('execute', () => {
  it('sends the source and asks for every phase', async () => {
    const fetch = stubFetch(async () => jsonResponse(completed));

    await expect(execute('print 1;', signal)).resolves.toEqual(completed);

    const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(path).toBe('/api/v1/executions');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body as string)).toEqual({ source: 'print 1;', include: ['tokens', 'ast', 'bytecode'] });
  });

  it('reports the message of an API error', async () => {
    stubFetch(async () => jsonResponse({ error: { code: 'source_too_large', message: 'too big' } }, 413));
    await expect(execute('', signal)).rejects.toThrow(new ApiError('too big'));
  });

  it('falls back to the status when the error is not JSON', async () => {
    stubFetch(async () => new Response('<html>', { status: 502 }));
    await expect(execute('', signal)).rejects.toThrow(new ApiError('The server answered with status 502.'));
  });

  it('explains a network failure', async () => {
    stubFetch(async () => Promise.reject(new TypeError('Failed to fetch')));
    await expect(execute('', signal)).rejects.toThrow('Could not reach the server');
  });
});

describe('isHealthy', () => {
  it('is true when the health check answers', async () => {
    stubFetch(async () => jsonResponse({ status: 'ok' }));
    await expect(isHealthy()).resolves.toBe(true);
  });

  it('is false when it does not', async () => {
    stubFetch(async () => new Response(null, { status: 500 }));
    await expect(isHealthy()).resolves.toBe(false);
  });
});
