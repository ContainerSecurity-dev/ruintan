import { render } from '@testing-library/react';
import { App } from '../App';
import { BridgeProvider } from '../bridge';
import { createMockBridge, type MockBridge, type MockBridgeOptions } from '../bridge/mock';

export function minutesAgo(minutes: number): string {
  return new Date(Date.now() - minutes * 60_000).toISOString();
}

export function createTestBridge(options: MockBridgeOptions = {}): MockBridge {
  return createMockBridge({ delayMs: 0, seed: [], ...options });
}

export function renderApp(bridge: MockBridge) {
  return render(
    <BridgeProvider bridge={bridge}>
      <App />
    </BridgeProvider>,
  );
}
