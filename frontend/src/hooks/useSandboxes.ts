import { useCallback, useEffect, useState } from 'react';
import { toBridgeError } from '../bridge/errors';
import type { Bridge, BridgeError, Sandbox, SandboxStatus } from '../bridge/types';

export const POLL_INTERVAL_MS = 3000;

export interface SandboxesState {
  sandboxes: Sandbox[];
  asOf: Date;
  isLoading: boolean;
  error: BridgeError | null;
  refresh: () => void;
  reset: () => void;
}

export function useSandboxes(
  bridge: Bridge,
  filter: SandboxStatus | '',
  enabled: boolean,
): SandboxesState {
  const [sandboxes, setSandboxes] = useState<Sandbox[]>([]);
  const [asOf, setAsOf] = useState(() => new Date(0));
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<BridgeError | null>(null);
  const [refreshNonce, setRefreshNonce] = useState(0);

  const refresh = useCallback(() => setRefreshNonce((nonce) => nonce + 1), []);
  const reset = useCallback(() => {
    setSandboxes([]);
    setError(null);
    setIsLoading(true);
    setRefreshNonce((nonce) => nonce + 1);
  }, []);

  useEffect(() => {
    if (!enabled) return;

    let cancelled = false;
    let interval: ReturnType<typeof setInterval> | undefined;

    const run = async () => {
      try {
        const result = await bridge.ListSandboxes(filter);
        if (cancelled) return;
        setSandboxes(result);
        setAsOf(new Date());
        setError(null);
      } catch (cause) {
        if (cancelled) return;
        setError(toBridgeError(cause));
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    };

    const startPolling = () => {
      if (interval === undefined) interval = setInterval(() => void run(), POLL_INTERVAL_MS);
    };
    const stopPolling = () => {
      if (interval !== undefined) {
        clearInterval(interval);
        interval = undefined;
      }
    };
    const onVisibilityChange = () => {
      if (document.visibilityState === 'visible') {
        void run();
        startPolling();
      } else {
        stopPolling();
      }
    };

    void run();
    if (document.visibilityState === 'visible') startPolling();
    document.addEventListener('visibilitychange', onVisibilityChange);

    return () => {
      cancelled = true;
      stopPolling();
      document.removeEventListener('visibilitychange', onVisibilityChange);
    };
  }, [bridge, filter, refreshNonce, enabled]);

  return { sandboxes, asOf, isLoading, error, refresh, reset };
}
