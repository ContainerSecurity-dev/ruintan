import { afterEach, describe, expect, it, vi } from 'vitest';
import { selectBridge } from './index';
import { createWailsBridge } from './wails';

const fakeApp = {
  ProviderInfo: vi.fn(),
  ListSandboxes: vi.fn(),
  CreateSandbox: vi.fn(),
  StartSandbox: vi.fn(),
  StopSandbox: vi.fn(),
  DeleteSandbox: vi.fn(),
};

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('bridge selection', () => {
  it('picks the mock bridge when window.go is absent', async () => {
    expect(window.go).toBeUndefined();
    const bridge = selectBridge();
    const info = await bridge.ProviderInfo();
    expect(info.available).toBe(true);
  });

  it('picks the wails bridge when bindings exist and normalizes rejections', async () => {
    vi.stubGlobal('go', { main: { App: fakeApp } });
    fakeApp.ListSandboxes.mockResolvedValue([]);
    fakeApp.StartSandbox.mockRejectedValue('conflict: already running');

    const bridge = selectBridge();
    await bridge.ListSandboxes('running');
    expect(fakeApp.ListSandboxes).toHaveBeenCalledWith('running');

    await expect(bridge.StartSandbox('sbx-1')).rejects.toMatchObject({
      code: 'conflict',
      message: 'already running',
    });
  });

  it('fails clearly when createWailsBridge runs outside Wails', () => {
    expect(() => createWailsBridge()).toThrow(/not running inside Wails/);
  });
});
