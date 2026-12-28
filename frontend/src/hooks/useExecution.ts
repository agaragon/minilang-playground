import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError, execute } from '../api/client';
import type { Execution } from '../api/types';

export type ExecutionState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'done'; source: string; result: Execution }
  | { status: 'error'; message: string };

/** Runs programs on the server. A new run replaces one still in progress. */
export function useExecution() {
  const [state, setState] = useState<ExecutionState>({ status: 'idle' });
  const current = useRef<AbortController | null>(null);

  useEffect(() => () => current.current?.abort(), []);

  const run = useCallback(async (source: string) => {
    current.current?.abort();
    const controller = new AbortController();
    current.current = controller;
    setState({ status: 'loading' });

    let next: ExecutionState;
    try {
      next = { status: 'done', source, result: await execute(source, controller.signal) };
    } catch (error) {
      next = {
        status: 'error',
        message: error instanceof ApiError ? error.message : 'The server sent an unexpected answer.',
      };
    }
    if (!controller.signal.aborted) {
      setState(next);
    }
  }, []);

  const reset = useCallback(() => {
    current.current?.abort();
    setState({ status: 'idle' });
  }, []);

  return { state, run, reset };
}
