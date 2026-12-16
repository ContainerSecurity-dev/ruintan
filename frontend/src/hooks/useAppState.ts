import { useCallback, useMemo, useState } from 'react';
import { toBridgeError } from '../bridge/errors';
import type { Bridge, BridgeError, Sandbox, SandboxStatus } from '../bridge/types';
import { useProviderStatus } from './useProviderStatus';
import { useSandboxes } from './useSandboxes';

export type ProviderStatus = 'checking' | 'available' | 'unavailable';
export type AppScreen = 'connecting' | 'daemon-unavailable' | 'ready';
export type TransitionAction = 'start' | 'stop';

export interface BusyAction {
  id: string;
  action: TransitionAction;
}

export function useAppState(bridge: Bridge) {
  const [retrying, setRetrying] = useState(false);
  const [statusFilter, setStatusFilter] = useState<SandboxStatus | ''>('');
  const [actionError, setActionError] = useState<BridgeError | null>(null);
  const [busy, setBusy] = useState<BusyAction | null>(null);
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [createPending, setCreatePending] = useState(false);
  const [createError, setCreateError] = useState<BridgeError | null>(null);
  const [confirmTarget, setConfirmTarget] = useState<Sandbox | null>(null);
  const [deletePending, setDeletePending] = useState(false);

  const { provider, recheck } = useProviderStatus(bridge);

  const providerStatus: ProviderStatus =
    provider === null ? 'checking' : provider.available ? 'available' : 'unavailable';

  const list = useSandboxes(bridge, statusFilter, providerStatus === 'available');
  const { refresh: refreshList, reset: resetList } = list;

  const daemonDown = providerStatus === 'unavailable' || list.error?.code === 'daemon_unavailable';

  const providerMessage =
    list.error?.code === 'daemon_unavailable' && list.error.message !== ''
      ? list.error.message
      : (provider?.message ?? '');

  const screen: AppScreen =
    providerStatus === 'checking' ? 'connecting' : daemonDown ? 'daemon-unavailable' : 'ready';

  const sandboxes = useMemo(
    () =>
      [...list.sandboxes].sort(
        (a, b) =>
          b.createdAt.localeCompare(a.createdAt) || a.displayName.localeCompare(b.displayName),
      ),
    [list.sandboxes],
  );

  const runTransition = useCallback(
    async (sandbox: Sandbox, action: TransitionAction) => {
      setBusy({ id: sandbox.id, action });
      setActionError(null);
      try {
        if (action === 'start') await bridge.StartSandbox(sandbox.id);
        else await bridge.StopSandbox(sandbox.id);
        refreshList();
      } catch (cause) {
        setActionError(toBridgeError(cause));
      } finally {
        setBusy(null);
      }
    },
    [bridge, refreshList],
  );

  const retryDaemon = useCallback(() => {
    setRetrying(true);
    resetList();
    void recheck().finally(() => setRetrying(false));
  }, [recheck, resetList]);

  const openCreate = useCallback(() => {
    setCreateError(null);
    setIsCreateOpen(true);
  }, []);

  const closeCreate = useCallback(() => setIsCreateOpen(false), []);

  const submitCreate = useCallback(
    async (displayName: string): Promise<boolean> => {
      setCreatePending(true);
      setCreateError(null);
      try {
        await bridge.CreateSandbox({ displayName });
        setIsCreateOpen(false);
        refreshList();
        return true;
      } catch (cause) {
        setCreateError(toBridgeError(cause));
        return false;
      } finally {
        setCreatePending(false);
      }
    },
    [bridge, refreshList],
  );

  const requestDelete = useCallback((sandbox: Sandbox) => setConfirmTarget(sandbox), []);
  const cancelDelete = useCallback(() => setConfirmTarget(null), []);

  const confirmDelete = useCallback(async () => {
    const target = confirmTarget;
    if (!target) return;
    setDeletePending(true);
    setActionError(null);
    try {
      await bridge.DeleteSandbox(target.id);
      setConfirmTarget(null);
      refreshList();
    } catch (cause) {
      setConfirmTarget(null);
      setActionError(toBridgeError(cause));
    } finally {
      setDeletePending(false);
    }
  }, [bridge, confirmTarget, refreshList]);

  const clearActionError = useCallback(() => setActionError(null), []);

  return {
    screen,
    provider,
    providerMessage,
    retrying,
    statusFilter,
    setStatusFilter,
    sandboxes,
    asOf: list.asOf,
    isListLoading: list.isLoading,
    listError: daemonDown ? null : list.error,
    actionError,
    clearActionError,
    retryList: refreshList,
    busy,
    runTransition,
    isCreateOpen,
    openCreate,
    closeCreate,
    createPending,
    createError,
    submitCreate,
    confirmTarget,
    requestDelete,
    cancelDelete,
    confirmDelete,
    deletePending,
    retryDaemon,
  };
}

export type AppState = ReturnType<typeof useAppState>;
