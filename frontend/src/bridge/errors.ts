import type { BridgeError, BridgeErrorCode } from './types';

const CODES: readonly BridgeErrorCode[] = [
  'daemon_unavailable',
  'not_found',
  'invalid_input',
  'conflict',
  'internal',
];

const codeMessagePattern = new RegExp(`^(${CODES.join('|')}):\\s*(.*)$`);

export function isBridgeErrorCode(value: unknown): value is BridgeErrorCode {
  return typeof value === 'string' && (CODES as readonly string[]).includes(value);
}

export function isBridgeError(value: unknown): value is BridgeError {
  return (
    typeof value === 'object' &&
    value !== null &&
    isBridgeErrorCode((value as { code?: unknown }).code) &&
    typeof (value as { message?: unknown }).message === 'string'
  );
}

export function bridgeError(code: BridgeErrorCode, message: string): BridgeError {
  return Object.freeze({ code, message });
}

export function toBridgeError(value: unknown): BridgeError {
  if (isBridgeError(value)) return value;
  const text = errorText(value);
  const parsed = parseJsonError(text);
  if (parsed) return parsed;
  const match = codeMessagePattern.exec(text);
  if (match) {
    return bridgeError(match[1] as BridgeErrorCode, match[2] === '' ? text : match[2]);
  }
  return bridgeError('internal', text.trim() === '' ? 'Unexpected error' : text);
}

function errorText(value: unknown): string {
  if (typeof value === 'string') return value;
  if (value === null || value === undefined) return '';
  if (value instanceof Error) return value.message;
  try {
    return JSON.stringify(value) ?? String(value);
  } catch {
    return String(value);
  }
}

function parseJsonError(text: string): BridgeError | null {
  if (!text.startsWith('{')) return null;
  try {
    const parsed = JSON.parse(text) as unknown;
    return isBridgeError(parsed) ? parsed : null;
  } catch {
    return null;
  }
}
