package local

import (
	"context"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

type Provider struct {
	client daemonClient
}

func New() *Provider {
	client, err := newLocalDaemonClient()
	if err != nil {
		return &Provider{client: unreachableDaemon{err: err}}
	}
	return &Provider{client: client}
}

func (p *Provider) Name() string {
	return "local"
}

func (p *Provider) List(ctx context.Context, filter domain.ListFilter) ([]domain.Sandbox, error) {
	handles, err := p.client.List(ctx, toSDKListOptions(filter))
	if err != nil {
		return nil, mapError(err)
	}
	sandboxes := make([]domain.Sandbox, 0, len(handles))
	for _, handle := range handles {
		sandboxes = append(sandboxes, p.toDomain(handle))
	}
	return sandboxes, nil
}

func (p *Provider) Get(ctx context.Context, id string) (domain.Sandbox, error) {
	handle, err := p.client.Get(ctx, id)
	if err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	return p.toDomain(handle), nil
}

func (p *Provider) Create(ctx context.Context, spec domain.CreateSpec) (domain.Sandbox, error) {
	handle, err := p.client.Create(ctx, spec.DisplayName)
	if err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	return p.toDomain(handle), nil
}

func (p *Provider) Start(ctx context.Context, id string) (domain.Sandbox, error) {
	handle, err := p.client.Get(ctx, id)
	if err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	if err := handle.Start(ctx); err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	return p.toDomain(handle), nil
}

func (p *Provider) Stop(ctx context.Context, id string) (domain.Sandbox, error) {
	handle, err := p.client.Get(ctx, id)
	if err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	if err := handle.Stop(ctx); err != nil {
		return domain.Sandbox{}, mapError(err)
	}
	return p.toDomain(handle), nil
}

func (p *Provider) Delete(ctx context.Context, id string) error {
	if err := p.client.Delete(ctx, id); err != nil {
		return mapError(err)
	}
	return nil
}

func (p *Provider) toDomain(handle sandboxHandle) domain.Sandbox {
	info := handle.Info()
	return domain.Sandbox{
		ID:          info.ID,
		DisplayName: info.DisplayName,
		Status:      fromSDKStatus(info.Status),
		ImageRef:    info.ImageRef,
		Kits:        kitNames(info.Kits),
		Labels:      labelsOf(info.Labels),
		CreatedAt:   info.CreatedAt,
		Provider:    p.Name(),
	}
}
