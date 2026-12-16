import { useCallback, useEffect, useState } from 'react';
import { toBridgeError } from '../bridge/errors';
import type { Bridge, ProviderInfo } from '../bridge/types';

export interface ProviderStatusState {
  provider: ProviderInfo | null;
  recheck: () => Promise<void>;
}

export function useProviderStatus(bridge: Bridge): ProviderStatusState {
  const [provider, setProvider] = useState<ProviderInfo | null>(null);

  const recheck = useCallback(async () => {
    try {
      setProvider(await bridge.ProviderInfo());
    } catch (cause) {
      const error = toBridgeError(cause);
      setProvider({ name: '', available: false, message: error.message });
    }
  }, [bridge]);

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      try {
        const info = await bridge.ProviderInfo();
        if (!cancelled) setProvider(info);
      } catch (cause) {
        if (cancelled) return;
        const error = toBridgeError(cause);
        setProvider({ name: '', available: false, message: error.message });
      }
    };
    void load();
    return () => {
      cancelled = true;
    };
  }, [bridge]);

  return { provider, recheck };
}
