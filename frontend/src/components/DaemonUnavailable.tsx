import type { ProviderInfo } from '../bridge/types';

export function DaemonUnavailable({
  provider,
  message,
  onRetry,
  retrying,
}: {
  provider: ProviderInfo | null;
  message: string;
  onRetry: () => void;
  retrying: boolean;
}) {
  return (
    <section className="daemon-state" aria-labelledby="daemon-title">
      <h2 id="daemon-title">Docker Sandboxes daemon not available</h2>
      <p role="alert">{message === '' ? 'The daemon cannot be reached.' : message}</p>
      {provider?.name !== '' && provider !== null && (
        <p className="muted">Provider: {provider.name}</p>
      )}
      <button type="button" className="primary" onClick={onRetry} disabled={retrying}>
        {retrying ? 'Retrying…' : 'Retry'}
      </button>
    </section>
  );
}
