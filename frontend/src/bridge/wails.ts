import { toBridgeError } from './errors';
import type { Bridge, CreateSpec, ProviderInfo, Sandbox, SandboxStatus } from './types';

interface WailsApp {
  ProviderInfo(): Promise<ProviderInfo>;
  ListSandboxes(status: SandboxStatus | ''): Promise<Sandbox[]>;
  CreateSandbox(spec: CreateSpec): Promise<Sandbox>;
  StartSandbox(id: string): Promise<Sandbox>;
  StopSandbox(id: string): Promise<Sandbox>;
  DeleteSandbox(id: string): Promise<void>;
}

declare global {
  interface Window {
    go?: { main?: { App?: WailsApp } };
  }
}

export function wailsBindings(): WailsApp | null {
  return window.go?.main?.App ?? null;
}

async function call<T>(promise: Promise<T>): Promise<T> {
  try {
    return await promise;
  } catch (error) {
    throw toBridgeError(error);
  }
}

export function createWailsBridge(): Bridge {
  const app = wailsBindings();
  if (!app) {
    throw new Error(
      'RuinTan is not running inside Wails: window.go.main.App is unavailable. ' +
        'Run the UI through `wails dev`/`wails build`, or use the mock bridge in plain vite dev.',
    );
  }
  return {
    ProviderInfo: () => call(app.ProviderInfo()),
    ListSandboxes: (status) => call(app.ListSandboxes(status)),
    CreateSandbox: (spec) => call(app.CreateSandbox(spec)),
    StartSandbox: (id) => call(app.StartSandbox(id)),
    StopSandbox: (id) => call(app.StopSandbox(id)),
    DeleteSandbox: (id) => call(app.DeleteSandbox(id)),
  };
}
