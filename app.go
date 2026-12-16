package main

import (
	"context"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/ContainerSecurity-dev/ruintan/backend/provider"
	"github.com/ContainerSecurity-dev/ruintan/backend/service"
)

type App struct {
	sandboxes *service.Service
}

func NewApp(p provider.Provider) *App {
	return &App{sandboxes: service.New(p)}
}

func (a *App) ProviderInfo(ctx context.Context) service.ProviderInfo {
	return a.sandboxes.ProviderInfo(ctx)
}

func (a *App) ListSandboxes(ctx context.Context, status domain.SandboxStatus) ([]domain.Sandbox, error) {
	return a.sandboxes.List(ctx, domain.ListFilter{Status: status})
}

func (a *App) CreateSandbox(ctx context.Context, spec domain.CreateSpec) (domain.Sandbox, error) {
	return a.sandboxes.Create(ctx, spec)
}

func (a *App) StartSandbox(ctx context.Context, id string) (domain.Sandbox, error) {
	return a.sandboxes.Start(ctx, id)
}

func (a *App) StopSandbox(ctx context.Context, id string) (domain.Sandbox, error) {
	return a.sandboxes.Stop(ctx, id)
}

func (a *App) DeleteSandbox(ctx context.Context, id string) error {
	return a.sandboxes.Delete(ctx, id)
}
