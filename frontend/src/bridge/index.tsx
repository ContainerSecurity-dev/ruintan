import { createContext, useContext, type ReactNode } from 'react';
import { createMockBridge } from './mock';
import { createWailsBridge, wailsBindings } from './wails';
import type { Bridge } from './types';

export function selectBridge(): Bridge {
  return wailsBindings() ? createWailsBridge() : createMockBridge();
}

const BridgeContext = createContext<Bridge | null>(null);

export function BridgeProvider({ bridge, children }: { bridge: Bridge; children: ReactNode }) {
  return <BridgeContext.Provider value={bridge}>{children}</BridgeContext.Provider>;
}

export function useBridge(): Bridge {
  const bridge = useContext(BridgeContext);
  if (!bridge) throw new Error('useBridge requires a BridgeProvider.');
  return bridge;
}
