import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { Sandbox, SandboxStatus } from '../bridge/types';
import { minutesAgo } from '../test/helpers';
import { SandboxTable } from './SandboxTable';

const noop = () => {};

const sandbox = (overrides: Partial<Sandbox>): Sandbox => ({
  id: 'sbx-1',
  displayName: 'alpha',
  status: 'running',
  imageRef: 'docker.io/library/ubuntu:24.04',
  kits: ['python'],
  labels: {},
  createdAt: minutesAgo(5),
  provider: 'local',
  ...overrides,
});

describe('SandboxTable', () => {
  it('renders name, status, image, kits and created time per row', () => {
    render(
      <SandboxTable
        sandboxes={[sandbox({})]}
        asOf={new Date()}
        busy={null}
        onTransition={noop}
        onDelete={noop}
      />,
    );

    expect(screen.getByRole('table')).toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: 'Name' })).toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: 'Status' })).toBeInTheDocument();
    expect(screen.getByRole('rowheader', { name: 'alpha' })).toBeInTheDocument();
    expect(screen.getByText('running')).toBeInTheDocument();
    expect(screen.getByText('docker.io/library/ubuntu:24.04')).toBeInTheDocument();
    expect(screen.getByText('python')).toBeInTheDocument();
    expect(screen.getByText('5 minutes ago')).toBeInTheDocument();
  });

  it('marks empty kit lists with a dash', () => {
    render(
      <SandboxTable
        sandboxes={[sandbox({ kits: [] })]}
        asOf={new Date()}
        busy={null}
        onTransition={noop}
        onDelete={noop}
      />,
    );
    expect(screen.getByText('—')).toBeInTheDocument();
  });

  it('exposes statuses as data attributes for the theme', () => {
    render(
      <SandboxTable
        sandboxes={[sandbox({ status: 'failed' })]}
        asOf={new Date()}
        busy={null}
        onTransition={noop}
        onDelete={noop}
      />,
    );
    expect(screen.getByText('failed')).toHaveAttribute('data-status', 'failed');
  });

  it('enables actions only where the status allows', () => {
    const cases: Array<[SandboxStatus, boolean, boolean, boolean]> = [
      ['creating', false, false, false],
      ['starting', false, false, false],
      ['running', false, true, false],
      ['degraded', false, true, false],
      ['stopping', false, false, false],
      ['stopped', true, false, true],
      ['deleting', false, false, false],
      ['failed', true, false, true],
      ['unknown', false, false, true],
    ];

    for (const [status, startEnabled, stopEnabled, deleteEnabled] of cases) {
      const { unmount } = render(
        <SandboxTable
          sandboxes={[sandbox({ status })]}
          asOf={new Date()}
          busy={null}
          onTransition={noop}
          onDelete={noop}
        />,
      );
      const assertAction = (name: string, enabled: boolean) => {
        const button = screen.getByRole('button', { name });
        if (enabled) expect(button).toBeEnabled();
        else expect(button).toBeDisabled();
      };
      assertAction('Start sandbox alpha', startEnabled);
      assertAction('Stop sandbox alpha', stopEnabled);
      assertAction('Delete sandbox alpha', deleteEnabled);
      unmount();
    }
  });

  it('disables all row actions while the row is busy', () => {
    render(
      <SandboxTable
        sandboxes={[sandbox({ status: 'stopped' })]}
        asOf={new Date()}
        busy={{ id: 'sbx-1', action: 'start' }}
        onTransition={noop}
        onDelete={noop}
      />,
    );
    expect(screen.getByRole('button', { name: 'Start sandbox alpha' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Stop sandbox alpha' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Delete sandbox alpha' })).toBeDisabled();
  });
});
