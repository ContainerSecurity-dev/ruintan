import type { Sandbox } from '../bridge/types';
import { Modal } from './Modal';

export function ConfirmDialog({
  sandbox,
  onConfirm,
  onCancel,
  pending,
}: {
  sandbox: Sandbox;
  onConfirm: () => void;
  onCancel: () => void;
  pending: boolean;
}) {
  return (
    <Modal titleId="delete-dialog-title" variant="alertdialog" onDismiss={onCancel}>
      <h2 id="delete-dialog-title">Delete sandbox</h2>
      <p>
        Delete <strong>{sandbox.displayName}</strong>? This permanently removes the sandbox from the
        Docker Sandboxes daemon. This action cannot be undone.
      </p>
      <div className="modal-actions">
        <button type="button" onClick={onCancel} disabled={pending}>
          Cancel
        </button>
        <button type="button" className="danger" onClick={onConfirm} disabled={pending}>
          {pending ? 'Deleting…' : 'Delete sandbox'}
        </button>
      </div>
    </Modal>
  );
}
