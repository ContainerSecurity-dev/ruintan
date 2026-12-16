import type { SandboxStatus } from '../bridge/types';

export function StatusBadge({ status }: { status: SandboxStatus }) {
  return (
    <span className="status-badge" data-status={status}>
      {status}
    </span>
  );
}
