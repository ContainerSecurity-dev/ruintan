package main

import (
	"context"
	"sync"
	"time"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/ContainerSecurity-dev/ruintan/backend/provider"
	"github.com/ContainerSecurity-dev/ruintan/backend/service"
)

// See ADR-002.
const (
	listTimeout   = 10 * time.Second
	actionTimeout = 2 * time.Minute
	createTimeout = 5 * time.Minute
)

type App struct {
	sandboxes *service.Service

	ctxMu      sync.Mutex
	runtimeCtx context.Context
}

func NewApp(p provider.Provider) *App {
	return &App{sandboxes: service.New(p)}
}

func (a *App) startup(ctx context.Context) {
	a.ctxMu.Lock()
	defer a.ctxMu.Unlock()
	a.runtimeCtx = ctx
}

func (a *App) callContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	a.ctxMu.Lock()
	base := a.runtimeCtx
	a.ctxMu.Unlock()
	if base == nil {
		base = context.Background()
	}
	return context.WithTimeout(base, timeout)
}

func (a *App) ProviderInfo() service.ProviderInfo {
	ctx, cancel := a.callContext(listTimeout)
	defer cancel()
	return a.sandboxes.ProviderInfo(ctx)
}

func (a *App) ListSandboxes(status domain.SandboxStatus) ([]domain.Sandbox, error) {
	ctx, cancel := a.callContext(listTimeout)
	defer cancel()
	return a.sandboxes.List(ctx, domain.ListFilter{Status: status})
}

func (a *App) CreateSandbox(spec domain.CreateSpec) (domain.Sandbox, error) {
	ctx, cancel := a.callContext(createTimeout)
	defer cancel()
	return a.sandboxes.Create(ctx, spec)
}

func (a *App) StartSandbox(id string) (domain.Sandbox, error) {
	ctx, cancel := a.callContext(actionTimeout)
	defer cancel()
	return a.sandboxes.Start(ctx, id)
}

func (a *App) StopSandbox(id string) (domain.Sandbox, error) {
	ctx, cancel := a.callContext(actionTimeout)
	defer cancel()
	return a.sandboxes.Stop(ctx, id)
}

func (a *App) DeleteSandbox(id string) error {
	ctx, cancel := a.callContext(actionTimeout)
	defer cancel()
	return a.sandboxes.Delete(ctx, id)
}
