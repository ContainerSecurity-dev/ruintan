import { useBridge } from './bridge';
import { ConfirmDialog } from './components/ConfirmDialog';
import { CreateDialog } from './components/CreateDialog';
import { DaemonUnavailable } from './components/DaemonUnavailable';
import { ErrorBanner } from './components/ErrorBanner';
import { SandboxTable } from './components/SandboxTable';
import { StatusFilter } from './components/StatusFilter';
import { useAppState } from './hooks/useAppState';

export function App() {
  const bridge = useBridge();
  const state = useAppState(bridge);

  return (
    <div className="app">
      <header className="app-header">
        <h1>RuinTan</h1>
        {state.provider !== null && state.provider.available && (
          <p className="muted">Docker Sandboxes — {state.provider.name}</p>
        )}
      </header>
      {state.screen === 'connecting' && (
        <p className="state-line" role="status">
          Connecting to Docker Sandboxes…
        </p>
      )}
      {state.screen === 'daemon-unavailable' && (
        <DaemonUnavailable
          provider={state.provider}
          message={state.providerMessage}
          onRetry={state.retryDaemon}
          retrying={state.retrying}
        />
      )}
      {state.screen === 'ready' && (
        <main>
          <div className="toolbar">
            <StatusFilter value={state.statusFilter} onChange={state.setStatusFilter} />
            <button type="button" className="primary" onClick={state.openCreate}>
              New sandbox
            </button>
          </div>
          {state.listError !== null && (
            <ErrorBanner error={state.listError} onRetry={state.retryList} />
          )}
          {state.actionError !== null && (
            <ErrorBanner error={state.actionError} onDismiss={state.clearActionError} />
          )}
          {state.isListLoading ? (
            <p className="state-line" role="status">
              Loading sandboxes…
            </p>
          ) : state.sandboxes.length === 0 ? (
            <p className="state-line empty-state">
              {state.statusFilter === ''
                ? 'No sandboxes yet. Create one to get started.'
                : `No sandboxes with status '${state.statusFilter}'.`}
            </p>
          ) : (
            <SandboxTable
              sandboxes={state.sandboxes}
              asOf={state.asOf}
              busy={state.busy}
              onTransition={state.runTransition}
              onDelete={state.requestDelete}
            />
          )}
        </main>
      )}
      {state.isCreateOpen && (
        <CreateDialog
          onDismiss={state.closeCreate}
          onSubmit={state.submitCreate}
          pending={state.createPending}
          error={state.createError}
        />
      )}
      {state.confirmTarget !== null && (
        <ConfirmDialog
          sandbox={state.confirmTarget}
          onConfirm={state.confirmDelete}
          onCancel={state.cancelDelete}
          pending={state.deletePending}
        />
      )}
    </div>
  );
}
