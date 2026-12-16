import type { SandboxStatus } from '../bridge/types';

export const SANDBOX_STATUSES: readonly SandboxStatus[] = [
  'creating',
  'starting',
  'running',
  'degraded',
  'stopping',
  'stopped',
  'deleting',
  'failed',
  'unknown',
];

export function canStart(status: SandboxStatus): boolean {
  return status === 'stopped' || status === 'failed';
}

export function canStop(status: SandboxStatus): boolean {
  return status === 'running' || status === 'degraded';
}

export function canDelete(status: SandboxStatus): boolean {
  return status === 'stopped' || status === 'failed' || status === 'unknown';
}

export function asStatusFilter(value: string): SandboxStatus | '' {
  return SANDBOX_STATUSES.includes(value as SandboxStatus) ? (value as SandboxStatus) : '';
}
