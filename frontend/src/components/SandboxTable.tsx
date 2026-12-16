import type { Sandbox } from '../bridge/types';
import { canDelete, canStart, canStop } from '../domain/status';
import type { BusyAction, TransitionAction } from '../hooks/useAppState';
import { formatAbsoluteTime, formatRelativeTime } from '../utils/format';
import { StatusBadge } from './StatusBadge';

export function SandboxTable({
  sandboxes,
  asOf,
  busy,
  onTransition,
  onDelete,
}: {
  sandboxes: Sandbox[];
  asOf: Date;
  busy: BusyAction | null;
  onTransition: (sandbox: Sandbox, action: TransitionAction) => void;
  onDelete: (sandbox: Sandbox) => void;
}) {
  return (
    <div className="table-wrap">
      <table>
        <caption className="visually-hidden">Sandboxes</caption>
        <thead>
          <tr>
            <th scope="col">Name</th>
            <th scope="col">Status</th>
            <th scope="col">Image</th>
            <th scope="col">Kits</th>
            <th scope="col">Created</th>
            <th scope="col">
              <span className="visually-hidden">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {sandboxes.map((sandbox) => (
            <SandboxRow
              key={sandbox.id}
              sandbox={sandbox}
              asOf={asOf}
              busy={busy}
              onTransition={onTransition}
              onDelete={onDelete}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}

function SandboxRow({
  sandbox,
  asOf,
  busy,
  onTransition,
  onDelete,
}: {
  sandbox: Sandbox;
  asOf: Date;
  busy: BusyAction | null;
  onTransition: (sandbox: Sandbox, action: TransitionAction) => void;
  onDelete: (sandbox: Sandbox) => void;
}) {
  const rowBusy = busy !== null && busy.id === sandbox.id;
  return (
    <tr>
      <th scope="row">{sandbox.displayName}</th>
      <td>
        <StatusBadge status={sandbox.status} />
      </td>
      <td className="mono">{sandbox.imageRef}</td>
      <td>
        {sandbox.kits.length === 0 ? (
          <span className="muted">—</span>
        ) : (
          <ul className="kit-list">
            {sandbox.kits.map((kit) => (
              <li key={kit}>{kit}</li>
            ))}
          </ul>
        )}
      </td>
      <td>
        <time dateTime={sandbox.createdAt} title={formatAbsoluteTime(sandbox.createdAt)}>
          {formatRelativeTime(sandbox.createdAt, asOf)}
        </time>
      </td>
      <td>
        <div className="row-actions">
          <button
            type="button"
            disabled={!canStart(sandbox.status) || rowBusy}
            aria-label={`Start sandbox ${sandbox.displayName}`}
            onClick={() => onTransition(sandbox, 'start')}
          >
            Start
          </button>
          <button
            type="button"
            disabled={!canStop(sandbox.status) || rowBusy}
            aria-label={`Stop sandbox ${sandbox.displayName}`}
            onClick={() => onTransition(sandbox, 'stop')}
          >
            Stop
          </button>
          <button
            type="button"
            className="danger"
            disabled={!canDelete(sandbox.status) || rowBusy}
            aria-label={`Delete sandbox ${sandbox.displayName}`}
            onClick={() => onDelete(sandbox)}
          >
            Delete
          </button>
        </div>
      </td>
    </tr>
  );
}
