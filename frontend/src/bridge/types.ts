export type SandboxStatus =
  | 'creating'
  | 'starting'
  | 'running'
  | 'degraded'
  | 'stopping'
  | 'stopped'
  | 'deleting'
  | 'failed'
  | 'unknown';

export interface Sandbox {
  id: string;
  displayName: string;
  status: SandboxStatus;
  imageRef: string;
  kits: string[];
  labels: Record<string, string>;
  createdAt: string;
  provider: string;
}

export interface CreateSpec {
  displayName: string;
}

export type BridgeErrorCode =
  'daemon_unavailable' | 'not_found' | 'invalid_input' | 'conflict' | 'internal';

export interface BridgeError {
  code: BridgeErrorCode;
  message: string;
}

export interface ProviderInfo {
  name: string;
  available: boolean;
  message: string;
}

export interface Bridge {
  ProviderInfo(): Promise<ProviderInfo>;
  ListSandboxes(status: SandboxStatus | ''): Promise<Sandbox[]>;
  CreateSandbox(spec: CreateSpec): Promise<Sandbox>;
  StartSandbox(id: string): Promise<Sandbox>;
  StopSandbox(id: string): Promise<Sandbox>;
  DeleteSandbox(id: string): Promise<void>;
}
