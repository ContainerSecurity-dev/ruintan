import type { SandboxStatus } from '../bridge/types';
import { SANDBOX_STATUSES, asStatusFilter } from '../domain/status';

export function StatusFilter({
  value,
  onChange,
}: {
  value: SandboxStatus | '';
  onChange: (status: SandboxStatus | '') => void;
}) {
  return (
    <div className="filter">
      <label htmlFor="status-filter">Status</label>
      <select
        id="status-filter"
        value={value}
        onChange={(event) => onChange(asStatusFilter(event.target.value))}
      >
        <option value="">All</option>
        {SANDBOX_STATUSES.map((status) => (
          <option key={status} value={status}>
            {status}
          </option>
        ))}
      </select>
    </div>
  );
}
