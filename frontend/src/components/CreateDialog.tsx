import { useState, type FormEvent } from 'react';
import type { BridgeError } from '../bridge/types';
import { Modal } from './Modal';

const MAX_NAME_LENGTH = 100;

export function CreateDialog({
  onDismiss,
  onSubmit,
  pending,
  error,
}: {
  onDismiss: () => void;
  onSubmit: (displayName: string) => Promise<boolean>;
  pending: boolean;
  error: BridgeError | null;
}) {
  const [name, setName] = useState('');
  const [touched, setTouched] = useState(false);
  const [submitted, setSubmitted] = useState(false);

  const trimmed = name.trim();
  const clientError =
    trimmed === ''
      ? 'Display name is required.'
      : trimmed.length > MAX_NAME_LENGTH
        ? `Display name must be at most ${MAX_NAME_LENGTH} characters.`
        : null;
  const showClientError = clientError !== null && (touched || submitted);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSubmitted(true);
    if (clientError !== null || pending) return;
    await onSubmit(trimmed);
  };

  return (
    <Modal titleId="create-dialog-title" onDismiss={onDismiss}>
      <form className="dialog-form" onSubmit={handleSubmit} noValidate>
        <h2 id="create-dialog-title">New sandbox</h2>
        <p className="modal-hint">Creates a sandbox on the local Docker Sandboxes daemon.</p>
        <div className="field">
          <label htmlFor="sandbox-name">Display name</label>
          <input
            id="sandbox-name"
            name="displayName"
            type="text"
            value={name}
            onChange={(event) => setName(event.target.value)}
            onBlur={() => setTouched(true)}
            aria-invalid={showClientError}
            aria-describedby={showClientError ? 'sandbox-name-error' : undefined}
            disabled={pending}
            autoComplete="off"
          />
          {showClientError && (
            <p id="sandbox-name-error" className="field-error" role="alert">
              {clientError}
            </p>
          )}
          {error !== null && (
            <p className="field-error dialog-error" role="alert" title={error.code}>
              {error.message}
            </p>
          )}
        </div>
        <div className="modal-actions">
          <button type="button" onClick={onDismiss} disabled={pending}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={pending}>
            {pending ? 'Creating…' : 'Create sandbox'}
          </button>
        </div>
      </form>
    </Modal>
  );
}
