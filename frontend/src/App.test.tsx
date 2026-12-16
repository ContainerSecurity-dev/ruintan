import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { bridgeError } from './bridge/errors';
import type { Sandbox } from './bridge/types';
import { createTestBridge, minutesAgo, renderApp } from './test/helpers';

const stoppedSeed = [
  { id: 'sbx-1', displayName: 'alpha', status: 'stopped' as const, createdAt: minutesAgo(30) },
];

describe('App', () => {
  it('lists sandboxes from the bridge, newest first', async () => {
    const bridge = createTestBridge({
      seed: [
        { id: 'sbx-1', displayName: 'alpha', status: 'running', createdAt: minutesAgo(3) },
        { id: 'sbx-2', displayName: 'beta', status: 'stopped', createdAt: minutesAgo(90) },
      ],
    });
    renderApp(bridge);

    expect(await screen.findByRole('button', { name: 'Stop sandbox alpha' })).toBeEnabled();
    const rows = screen.getAllByRole('row');
    expect(rows[1]).toHaveTextContent('alpha');
    expect(rows[2]).toHaveTextContent('beta');
  });

  it('shows an empty state when there are no sandboxes', async () => {
    const bridge = createTestBridge({ seed: [] });
    renderApp(bridge);
    expect(
      await screen.findByText('No sandboxes yet. Create one to get started.'),
    ).toBeInTheDocument();
  });

  it('shows a loading state while the first list is in flight', async () => {
    const bridge = createTestBridge({ seed: [] });
    let resolveList: (sandboxes: Sandbox[]) => void = () => {};
    vi.spyOn(bridge, 'ListSandboxes').mockReturnValue(
      new Promise((resolve) => {
        resolveList = resolve;
      }),
    );
    renderApp(bridge);

    expect(await screen.findByText('Loading sandboxes…')).toBeInTheDocument();
    resolveList([]);
    expect(
      await screen.findByText('No sandboxes yet. Create one to get started.'),
    ).toBeInTheDocument();
  });

  it('filters sandboxes by status', async () => {
    const bridge = createTestBridge({
      seed: [
        { id: 'sbx-1', displayName: 'alpha', status: 'running' },
        { id: 'sbx-2', displayName: 'beta', status: 'stopped' },
      ],
    });
    const user = userEvent.setup();
    renderApp(bridge);
    await screen.findByText('alpha');

    await user.selectOptions(screen.getByLabelText('Status'), 'running');
    await waitFor(() => expect(screen.queryByText('beta')).not.toBeInTheDocument());
    expect(screen.getByText('alpha')).toBeInTheDocument();

    await user.selectOptions(screen.getByLabelText('Status'), 'failed');
    expect(await screen.findByText("No sandboxes with status 'failed'.")).toBeInTheDocument();

    await user.selectOptions(screen.getByLabelText('Status'), 'All');
    await screen.findByText('beta');
  });

  it('validates the display name in the create dialog', async () => {
    const bridge = createTestBridge({ seed: [] });
    const user = userEvent.setup();
    renderApp(bridge);
    await user.click(await screen.findByRole('button', { name: 'New sandbox' }));

    const input = screen.getByLabelText('Display name');
    await user.click(screen.getByRole('button', { name: 'Create sandbox' }));
    expect(screen.getByText('Display name is required.')).toBeInTheDocument();
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    expect(bridge.snapshot()).toHaveLength(0);

    await user.type(input, '   ');
    await user.click(screen.getByRole('button', { name: 'Create sandbox' }));
    expect(screen.getByText('Display name is required.')).toBeInTheDocument();

    fireEvent.change(input, { target: { value: 'x'.repeat(101) } });
    await user.click(screen.getByRole('button', { name: 'Create sandbox' }));
    expect(screen.getByText('Display name must be at most 100 characters.')).toBeInTheDocument();

    fireEvent.change(input, { target: { value: '  ruintan-suite  ' } });
    await user.click(screen.getByRole('button', { name: 'Create sandbox' }));
    expect(await screen.findByText('ruintan-suite')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(bridge.snapshot()).toHaveLength(1);
    expect(bridge.snapshot()[0].displayName).toBe('ruintan-suite');
  });

  it('shows bridge errors from create, e.g. duplicate names', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    const user = userEvent.setup();
    renderApp(bridge);
    await user.click(await screen.findByRole('button', { name: 'New sandbox' }));

    await user.type(screen.getByLabelText('Display name'), 'alpha');
    await user.click(screen.getByRole('button', { name: 'Create sandbox' }));

    expect(await screen.findByText("A sandbox named 'alpha' already exists.")).toBeInTheDocument();
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('asks for confirmation before deleting', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    const user = userEvent.setup();
    renderApp(bridge);
    await user.click(await screen.findByRole('button', { name: 'Delete sandbox alpha' }));

    const dialog = screen.getByRole('alertdialog');
    expect(within(dialog).getByRole('heading', { name: 'Delete sandbox' })).toBeInTheDocument();
    expect(within(dialog).getByText('alpha')).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
    expect(bridge.snapshot()).toHaveLength(1);

    await user.click(screen.getByRole('button', { name: 'Delete sandbox alpha' }));
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Delete sandbox' }),
    );

    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument());
    expect(bridge.snapshot()).toHaveLength(0);
    expect(screen.getByText('No sandboxes yet. Create one to get started.')).toBeInTheDocument();
  });

  it('starts a stopped sandbox and reflects the transitional status', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    const user = userEvent.setup();
    renderApp(bridge);

    await user.click(await screen.findByRole('button', { name: 'Start sandbox alpha' }));
    expect(await screen.findByText('starting', { selector: '.status-badge' })).toBeInTheDocument();
    expect(bridge.snapshot()[0].status).toBe('starting');
  });

  it('surfaces action errors with a dismiss control', async () => {
    const bridge = createTestBridge({
      seed: [{ id: 'sbx-1', displayName: 'alpha', status: 'running', createdAt: minutesAgo(5) }],
    });
    vi.spyOn(bridge, 'StopSandbox').mockRejectedValue(bridgeError('conflict', 'stop refused'));
    const user = userEvent.setup();
    renderApp(bridge);

    await user.click(await screen.findByRole('button', { name: 'Stop sandbox alpha' }));
    expect(await screen.findByText('stop refused')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Dismiss' }));
    expect(screen.queryByText('stop refused')).not.toBeInTheDocument();
  });

  it('shows an error banner when listing fails and retries', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    const user = userEvent.setup();
    renderApp(bridge);
    await screen.findByText('alpha');

    bridge.simulateListFailure(bridgeError('internal', 'listing exploded'));
    await user.selectOptions(screen.getByLabelText('Status'), 'running');
    expect(await screen.findByText('listing exploded')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Retry' }));
    await screen.findByText("No sandboxes with status 'running'.");
    expect(screen.queryByText('listing exploded')).not.toBeInTheDocument();
  });

  it('shows the daemon-unavailable state and recovers on retry', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    bridge.setDaemonAvailable(false);
    const user = userEvent.setup();
    renderApp(bridge);

    expect(
      await screen.findByRole('heading', { name: 'Docker Sandboxes daemon not available' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'New sandbox' })).not.toBeInTheDocument();

    bridge.setDaemonAvailable(true);
    await user.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('alpha')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'New sandbox' })).toBeInTheDocument();
  });

  it('falls back to the daemon state when a poll loses the daemon', async () => {
    const bridge = createTestBridge({ seed: stoppedSeed });
    renderApp(bridge);
    await screen.findByText('alpha');

    bridge.setDaemonAvailable(false);
    bridge.simulateListFailure(bridgeError('daemon_unavailable', 'daemon went away'));
    const user = userEvent.setup();
    await user.selectOptions(screen.getByLabelText('Status'), 'running');

    expect(
      await screen.findByRole('heading', { name: 'Docker Sandboxes daemon not available' }),
    ).toBeInTheDocument();
    expect(screen.getByText('daemon went away')).toBeInTheDocument();
  });
});

describe('App polling', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('polls every 3 seconds while visible and pauses while hidden', async () => {
    const bridge = createTestBridge({ seed: [] });
    const listSpy = vi.spyOn(bridge, 'ListSandboxes');
    renderApp(bridge);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(listSpy).toHaveBeenCalledTimes(1);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });
    expect(listSpy).toHaveBeenCalledTimes(2);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(6000);
    });
    expect(listSpy).toHaveBeenCalledTimes(4);

    setPageVisibility('hidden');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(9000);
    });
    expect(listSpy).toHaveBeenCalledTimes(4);

    setPageVisibility('visible');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });
    expect(listSpy).toHaveBeenCalledTimes(6);
  });
});

function setPageVisibility(state: DocumentVisibilityState) {
  Object.defineProperty(document, 'visibilityState', {
    configurable: true,
    get: () => state,
  });
  document.dispatchEvent(new Event('visibilitychange'));
}
