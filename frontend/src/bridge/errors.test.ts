import { describe, expect, it } from 'vitest';
import { bridgeError, isBridgeError, toBridgeError } from './errors';

describe('toBridgeError', () => {
  it('passes bridge errors through unchanged', () => {
    const error = bridgeError('not_found', 'no such sandbox');
    expect(toBridgeError(error)).toEqual({ code: 'not_found', message: 'no such sandbox' });
  });

  it('parses JSON-encoded bridge errors', () => {
    expect(toBridgeError('{"code":"conflict","message":"already running"}')).toEqual({
      code: 'conflict',
      message: 'already running',
    });
  });

  it('parses code-prefixed error strings', () => {
    expect(toBridgeError('daemon_unavailable: socket closed')).toEqual({
      code: 'daemon_unavailable',
      message: 'socket closed',
    });
  });

  it('keeps the full text when a code-prefixed string has no message', () => {
    expect(toBridgeError('internal:')).toEqual({ code: 'internal', message: 'internal:' });
  });

  it('maps plain errors to internal', () => {
    expect(toBridgeError(new Error('boom'))).toEqual({ code: 'internal', message: 'boom' });
  });

  it('maps arbitrary values to internal with a stringified message', () => {
    expect(toBridgeError({ weird: true })).toEqual({ code: 'internal', message: '{"weird":true}' });
  });

  it('maps nullish values to a generic internal message', () => {
    expect(toBridgeError(undefined)).toEqual({ code: 'internal', message: 'Unexpected error' });
    expect(toBridgeError(null)).toEqual({ code: 'internal', message: 'Unexpected error' });
  });
});

describe('isBridgeError', () => {
  it('accepts bridge error shapes', () => {
    expect(isBridgeError({ code: 'conflict', message: 'm' })).toBe(true);
  });

  it('rejects values that are not bridge errors', () => {
    expect(isBridgeError({ code: 'nope', message: 'm' })).toBe(false);
    expect(isBridgeError('conflict: m')).toBe(false);
    expect(isBridgeError(null)).toBe(false);
  });
});
