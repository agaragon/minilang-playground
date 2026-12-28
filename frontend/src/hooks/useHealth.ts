import { useEffect, useState } from 'react';
import { isHealthy } from '../api/client';

const INTERVAL_MS = 30_000;

export type Health = 'checking' | 'connected' | 'offline';

/** Tracks whether the backend answers its health check. */
export function useHealth(): Health {
  const [health, setHealth] = useState<Health>('checking');

  useEffect(() => {
    let active = true;
    const check = async () => {
      const healthy = await isHealthy();
      if (active) setHealth(healthy ? 'connected' : 'offline');
    };

    void check();
    const timer = setInterval(check, INTERVAL_MS);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, []);

  return health;
}
