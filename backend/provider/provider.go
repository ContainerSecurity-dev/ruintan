package provider

import (
	"context"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

type Provider interface {
	Name() string
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Sandbox, error)
	Get(ctx context.Context, id string) (domain.Sandbox, error)
	Create(ctx context.Context, spec domain.CreateSpec) (domain.Sandbox, error)
	Start(ctx context.Context, id string) (domain.Sandbox, error)
	Stop(ctx context.Context, id string) (domain.Sandbox, error)
	Delete(ctx context.Context, id string) error
}
