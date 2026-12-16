import { describe, expect, it } from 'vitest';
import { formatAbsoluteTime, formatRelativeTime } from './format';

describe('formatRelativeTime', () => {
  const now = new Date('2026-12-16T12:00:00Z');

  it('renders fresh timestamps as just now', () => {
    expect(formatRelativeTime('2026-12-16T11:59:40Z', now)).toBe('just now');
  });

  it('treats slightly future timestamps as clock skew', () => {
    expect(formatRelativeTime('2026-12-16T12:00:30Z', now)).toBe('just now');
  });

  it('renders minutes, hours, days, months and years ago', () => {
    expect(formatRelativeTime('2026-12-16T11:55:00Z', now)).toBe('5 minutes ago');
    expect(formatRelativeTime('2026-12-16T08:00:00Z', now)).toBe('4 hours ago');
    expect(formatRelativeTime('2026-12-14T12:00:00Z', now)).toBe('2 days ago');
    expect(formatRelativeTime('2026-10-16T12:00:00Z', now)).toBe('2 months ago');
    expect(formatRelativeTime('2024-12-16T12:00:00Z', now)).toBe('2 years ago');
  });

  it('falls back for invalid dates', () => {
    expect(formatRelativeTime('not-a-date', now)).toBe('unknown');
  });
});

describe('formatAbsoluteTime', () => {
  it('falls back for invalid dates', () => {
    expect(formatAbsoluteTime('not-a-date')).toBe('unknown');
  });
});
