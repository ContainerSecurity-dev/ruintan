import { describe, expect, it } from 'vitest';
import { SANDBOX_STATUSES, asStatusFilter, canDelete, canStart, canStop } from './status';

describe('lifecycle policy per status', () => {
  it('enables start only for stopped and failed', () => {
    for (const status of SANDBOX_STATUSES) {
      expect(canStart(status)).toBe(status === 'stopped' || status === 'failed');
    }
  });

  it('enables stop only for running and degraded', () => {
    for (const status of SANDBOX_STATUSES) {
      expect(canStop(status)).toBe(status === 'running' || status === 'degraded');
    }
  });

  it('enables delete only for stopped, failed and unknown', () => {
    for (const status of SANDBOX_STATUSES) {
      expect(canDelete(status)).toBe(
        status === 'stopped' || status === 'failed' || status === 'unknown',
      );
    }
  });

  it('parses status filter values defensively', () => {
    expect(asStatusFilter('running')).toBe('running');
    expect(asStatusFilter('')).toBe('');
    expect(asStatusFilter('bogus')).toBe('');
  });
});
