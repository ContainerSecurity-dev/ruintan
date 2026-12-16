import { bridgeError } from './errors';
import type {
  Bridge,
  BridgeError,
  CreateSpec,
  ProviderInfo,
  Sandbox,
  SandboxStatus,
} from './types';

const DEFAULT_DELAY_MS = 220;
const CREATING_TO_STARTING_MS = 1200;
const STARTING_TO_RUNNING_MS = 1600;
const STOPPING_TO_STOPPED_MS = 1400;
const MAX_DISPLAY_NAME_LENGTH = 100;

const STARTABLE_STATUSES: readonly SandboxStatus[] = ['stopped', 'failed'];
const STOPPABLE_STATUSES: readonly SandboxStatus[] = ['running', 'degraded'];
const DELETABLE_STATUSES: readonly SandboxStatus[] = ['stopped', 'failed', 'unknown'];

export interface MockSandboxSeed {
  id: string;
  displayName: string;
  status?: SandboxStatus;
  imageRef?: string;
  kits?: string[];
  labels?: Record<string, string>;
  createdAt?: string;
  provider?: string;
}

export interface MockBridgeOptions {
  delayMs?: number;
  seed?: MockSandboxSeed[];
}

export interface MockBridge extends Bridge {
  setDaemonAvailable(available: boolean): void;
  seedSandboxes(seeds: MockSandboxSeed[]): void;
  simulateListFailure(error: BridgeError): void;
  snapshot(): Sandbox[];
}

export function createMockBridge(options: MockBridgeOptions = {}): MockBridge {
  const delayMs = options.delayMs ?? DEFAULT_DELAY_MS;
  const sandboxes = new Map<string, Sandbox>();
  let daemonAvailable = true;
  let nextId = 1;
  let listFailure: BridgeError | null = null;

  const minutesAgo = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

  const defaultSeed: MockSandboxSeed[] = [
    {
      id: 'sbx-mock-demo-1',
      displayName: 'ruintan-demo',
      status: 'running',
      kits: ['python'],
      createdAt: minutesAgo(12),
    },
    {
      id: 'sbx-mock-demo-2',
      displayName: 'sandbox-alpha',
      status: 'stopped',
      createdAt: minutesAgo(140),
    },
    {
      id: 'sbx-mock-demo-3',
      displayName: 'flaky-agent',
      status: 'failed',
      kits: ['node'],
      createdAt: minutesAgo(1500),
    },
    {
      id: 'sbx-mock-demo-4',
      displayName: 'kit-builder',
      status: 'degraded',
      kits: ['go'],
      createdAt: minutesAgo(45),
    },
    {
      id: 'sbx-mock-demo-5',
      displayName: 'fresh-spin',
      status: 'creating',
      createdAt: minutesAgo(1),
    },
  ];

  const toSandbox = (seed: MockSandboxSeed): Sandbox => ({
    id: seed.id,
    displayName: seed.displayName,
    status: seed.status ?? 'stopped',
    imageRef: seed.imageRef ?? 'docker.io/library/ubuntu:24.04',
    kits: [...(seed.kits ?? [])],
    labels: { ...(seed.labels ?? {}) },
    createdAt: seed.createdAt ?? new Date().toISOString(),
    provider: seed.provider ?? 'local',
  });

  seedSandboxes(options.seed ?? defaultSeed);

  function seedSandboxes(seeds: MockSandboxSeed[]): void {
    sandboxes.clear();
    for (const seed of seeds) sandboxes.set(seed.id, toSandbox(seed));
  }

  function delay(): Promise<void> {
    if (delayMs <= 0) return Promise.resolve();
    return new Promise((resolve) => setTimeout(resolve, delayMs));
  }

  function requireDaemon(): void {
    if (!daemonAvailable) {
      throw bridgeError(
        'daemon_unavailable',
        'Cannot reach the local Docker Sandboxes daemon (mock).',
      );
    }
  }

  async function withDaemon<T>(operation: () => T): Promise<T> {
    await delay();
    requireDaemon();
    return operation();
  }

  function requireSandbox(id: string): Sandbox {
    const sandbox = sandboxes.get(id);
    if (!sandbox) throw bridgeError('not_found', `No sandbox with id '${id}'.`);
    return sandbox;
  }

  function transition(
    id: string,
    expected: SandboxStatus,
    next: SandboxStatus,
    afterMs: number,
  ): void {
    setTimeout(() => {
      const sandbox = sandboxes.get(id);
      if (sandbox && sandbox.status === expected) sandboxes.set(id, { ...sandbox, status: next });
    }, afterMs);
  }

  function beginTransition(id: string, intermediate: SandboxStatus, final: SandboxStatus): Sandbox {
    sandboxes.set(id, { ...requireSandbox(id), status: intermediate });
    transition(
      id,
      intermediate,
      final,
      intermediate === 'stopping' ? STOPPING_TO_STOPPED_MS : STARTING_TO_RUNNING_MS,
    );
    return sandboxes.get(id) as Sandbox;
  }

  return {
    async ProviderInfo(): Promise<ProviderInfo> {
      await delay();
      return {
        name: 'docker-sandboxes',
        available: daemonAvailable,
        message: daemonAvailable ? '' : 'Cannot reach the local Docker Sandboxes daemon (mock).',
      };
    },

    async ListSandboxes(status: SandboxStatus | ''): Promise<Sandbox[]> {
      await delay();
      if (listFailure) {
        const failure = listFailure;
        listFailure = null;
        throw failure;
      }
      requireDaemon();
      const all = [...sandboxes.values()];
      return status === '' ? all : all.filter((sandbox) => sandbox.status === status);
    },

    async CreateSandbox(spec: CreateSpec): Promise<Sandbox> {
      return withDaemon(() => {
        const displayName = spec.displayName.trim();
        if (displayName === '') {
          throw bridgeError('invalid_input', 'Display name is required.');
        }
        if (displayName.length > MAX_DISPLAY_NAME_LENGTH) {
          throw bridgeError(
            'invalid_input',
            `Display name must be at most ${MAX_DISPLAY_NAME_LENGTH} characters.`,
          );
        }
        const nameTaken = [...sandboxes.values()].some(
          (sandbox) => sandbox.displayName === displayName,
        );
        if (nameTaken) {
          throw bridgeError('conflict', `A sandbox named '${displayName}' already exists.`);
        }
        const sandbox: Sandbox = {
          id: `sbx-mock-${nextId++}`,
          displayName,
          status: 'creating',
          imageRef: 'docker.io/library/ubuntu:24.04',
          kits: [],
          labels: {},
          createdAt: new Date().toISOString(),
          provider: 'local',
        };
        sandboxes.set(sandbox.id, sandbox);
        transition(sandbox.id, 'creating', 'starting', CREATING_TO_STARTING_MS);
        transition(
          sandbox.id,
          'starting',
          'running',
          CREATING_TO_STARTING_MS + STARTING_TO_RUNNING_MS,
        );
        return sandbox;
      });
    },

    async StartSandbox(id: string): Promise<Sandbox> {
      return withDaemon(() => {
        const sandbox = requireSandbox(id);
        if (!STARTABLE_STATUSES.includes(sandbox.status)) {
          throw bridgeError(
            'conflict',
            `Sandbox '${sandbox.displayName}' is ${sandbox.status}, not stopped.`,
          );
        }
        return beginTransition(id, 'starting', 'running');
      });
    },

    async StopSandbox(id: string): Promise<Sandbox> {
      return withDaemon(() => {
        const sandbox = requireSandbox(id);
        if (!STOPPABLE_STATUSES.includes(sandbox.status)) {
          throw bridgeError(
            'conflict',
            `Sandbox '${sandbox.displayName}' is ${sandbox.status}, not running.`,
          );
        }
        return beginTransition(id, 'stopping', 'stopped');
      });
    },

    async DeleteSandbox(id: string): Promise<void> {
      await withDaemon(() => {
        const sandbox = requireSandbox(id);
        if (!DELETABLE_STATUSES.includes(sandbox.status)) {
          throw bridgeError(
            'conflict',
            `Sandbox '${sandbox.displayName}' is ${sandbox.status}. Stop it before deleting.`,
          );
        }
        sandboxes.delete(id);
      });
    },

    setDaemonAvailable(available: boolean): void {
      daemonAvailable = available;
    },

    seedSandboxes,

    simulateListFailure(error: BridgeError): void {
      listFailure = error;
    },

    snapshot(): Sandbox[] {
      return [...sandboxes.values()].map((sandbox) => ({ ...sandbox, kits: [...sandbox.kits] }));
    },
  };
}
