import type { Execution } from './types';

const TIMEOUT_MS = 10_000;

/** The request failed. Errors in the user's program are not ApiErrors. */
export class ApiError extends Error {
  override name = 'ApiError';
}

export async function execute(source: string, signal: AbortSignal): Promise<Execution> {
  const response = await request('/api/v1/executions', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ source, include: ['tokens', 'ast', 'bytecode'] }),
    signal: AbortSignal.any([signal, AbortSignal.timeout(TIMEOUT_MS)]),
  });
  return (await response.json()) as Execution;
}

export async function isHealthy(): Promise<boolean> {
  try {
    await request('/api/v1/health', { signal: AbortSignal.timeout(TIMEOUT_MS) });
    return true;
  } catch {
    return false;
  }
}

async function request(path: string, init: RequestInit): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch (cause) {
    throw new ApiError('Could not reach the server. Is the backend running?', { cause });
  }
  if (!response.ok) {
    throw new ApiError(await errorMessage(response));
  }
  return response;
}

async function errorMessage(response: Response): Promise<string> {
  const fallback = `The server answered with status ${response.status}.`;
  try {
    const body = (await response.json()) as { error?: { message?: string } };
    return body.error?.message ?? fallback;
  } catch {
    return fallback; // for example, a proxy error page
  }
}
