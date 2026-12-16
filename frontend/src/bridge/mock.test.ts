import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { bridgeError } from './errors';
import { createMockBridge, type MockSandboxSeed } from './mock';
import type { SandboxStatus } from './types';

const minutesAgo = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

const seed = (
  id: string,
  displayName: string,
  status: SandboxStatus = 'stopped',
): MockSandboxSeed => ({
  id,
  displayName,
  status,
  createdAt: minutesAgo(10),
});

describe('mock bridge', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('lists seeded sandboxes and filters by status', async () => {
    const bridge = createMockBridge({
      delayMs: 0,
      seed: [seed('a', 'alpha', 'running'), seed('b', 'beta', 'stopped')],
    });

    const all = await bridge.ListSandboxes('');
    expect(all.map((sandbox) => sandbox.id)).toEqual(['a', 'b']);

    const running = await bridge.ListSandboxes('running');
    expect(running.map((sandbox) => sandbox.id)).toEqual(['a']);
  });

  it('reports daemon availability and rejects operations while unavailable', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [seed('a', 'alpha')] });
    expect((await bridge.ProviderInfo()).available).toBe(true);

    bridge.setDaemonAvailable(false);
    const info = await bridge.ProviderInfo();
    expect(info.available).toBe(false);
    expect(info.message).not.toBe('');

    await expect(bridge.ListSandboxes('')).rejects.toMatchObject({ code: 'daemon_unavailable' });
    await expect(bridge.CreateSandbox({ displayName: 'gamma' })).rejects.toMatchObject({
      code: 'daemon_unavailable',
    });
    await expect(bridge.StartSandbox('a')).rejects.toMatchObject({ code: 'daemon_unavailable' });
    await expect(bridge.StopSandbox('a')).rejects.toMatchObject({ code: 'daemon_unavailable' });
    await expect(bridge.DeleteSandbox('a')).rejects.toMatchObject({ code: 'daemon_unavailable' });
  });

  it('creates a sandbox that walks creating → starting → running', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [] });
    const created = await bridge.CreateSandbox({ displayName: 'fresh' });
    expect(created.status).toBe('creating');
    expect(created.displayName).toBe('fresh');

    await vi.advanceTimersByTimeAsync(1200);
    expect((await bridge.ListSandboxes(''))[0].status).toBe('starting');

    await vi.advanceTimersByTimeAsync(1600);
    expect((await bridge.ListSandboxes(''))[0].status).toBe('running');
  });

  it('rejects invalid and duplicate create specs', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [seed('a', 'alpha')] });
    await expect(bridge.CreateSandbox({ displayName: '   ' })).rejects.toMatchObject({
      code: 'invalid_input',
    });
    await expect(bridge.CreateSandbox({ displayName: 'x'.repeat(101) })).rejects.toMatchObject({
      code: 'invalid_input',
    });
    await expect(bridge.CreateSandbox({ displayName: 'alpha' })).rejects.toMatchObject({
      code: 'conflict',
    });
    expect(await bridge.ListSandboxes('')).toHaveLength(1);
  });

  it('starts and stops through transitional statuses', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [seed('a', 'alpha', 'stopped')] });

    const started = await bridge.StartSandbox('a');
    expect(started.status).toBe('starting');
    await vi.advanceTimersByTimeAsync(1600);
    expect((await bridge.ListSandboxes(''))[0].status).toBe('running');

    const stopped = await bridge.StopSandbox('a');
    expect(stopped.status).toBe('stopping');
    await vi.advanceTimersByTimeAsync(1400);
    expect((await bridge.ListSandboxes(''))[0].status).toBe('stopped');
  });

  it('rejects transitions that do not fit the status', async () => {
    const bridge = createMockBridge({
      delayMs: 0,
      seed: [seed('a', 'alpha', 'running'), seed('b', 'beta', 'stopped')],
    });
    await expect(bridge.StartSandbox('a')).rejects.toMatchObject({ code: 'conflict' });
    await expect(bridge.StopSandbox('b')).rejects.toMatchObject({ code: 'conflict' });
    await expect(bridge.DeleteSandbox('a')).rejects.toMatchObject({ code: 'conflict' });
    await expect(bridge.StartSandbox('missing')).rejects.toMatchObject({ code: 'not_found' });
  });

  it('deletes deletable sandboxes and removes them from the list', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [seed('a', 'alpha', 'failed')] });
    await bridge.DeleteSandbox('a');
    expect(await bridge.ListSandboxes('')).toEqual([]);
  });

  it('injects a one-shot list failure', async () => {
    const bridge = createMockBridge({ delayMs: 0, seed: [seed('a', 'alpha')] });
    bridge.simulateListFailure(bridgeError('internal', 'kaboom'));
    await expect(bridge.ListSandboxes('')).rejects.toMatchObject({
      code: 'internal',
      message: 'kaboom',
    });
    expect(await bridge.ListSandboxes('')).toHaveLength(1);
  });

  it('adds realistic latency before resolving', async () => {
    const bridge = createMockBridge({ delayMs: 220, seed: [] });
    let resolved = false;
    const pending = bridge.ProviderInfo().then(() => {
      resolved = true;
    });

    await vi.advanceTimersByTimeAsync(219);
    expect(resolved).toBe(false);

    await vi.advanceTimersByTimeAsync(1);
    expect(resolved).toBe(true);
    await pending;
  });
});
