import type { BridgeError } from '../bridge/types';

export function ErrorBanner({
  error,
  onRetry,
  onDismiss,
}: {
  error: BridgeError;
  onRetry?: () => void;
  onDismiss?: () => void;
}) {
  return (
    <div className="error-banner" role="alert">
      <span className="error-message" title={error.code}>
        {error.message}
      </span>
      {(onRetry !== undefined || onDismiss !== undefined) && (
        <span className="error-actions">
          {onRetry !== undefined && (
            <button type="button" onClick={onRetry}>
              Retry
            </button>
          )}
          {onDismiss !== undefined && (
            <button type="button" onClick={onDismiss}>
              Dismiss
            </button>
          )}
        </span>
      )}
    </div>
  );
}
