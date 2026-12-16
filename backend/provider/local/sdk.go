package local

import (
	"context"
	"fmt"

	"github.com/docker/sandbox-sdk/go"
)

type sandboxHandle interface {
	ID() string
	Info() sandbox.SandboxInfo
	Start(ctx context.Context, opts ...sandbox.CallOption) error
	Stop(ctx context.Context, opts ...sandbox.CallOption) error
}

type daemonClient interface {
	List(ctx context.Context, opts sandbox.ListSandboxesOptions) ([]sandboxHandle, error)
	Get(ctx context.Context, id string) (sandboxHandle, error)
	Create(ctx context.Context, displayName string) (sandboxHandle, error)
	Delete(ctx context.Context, id string) error
}

func newLocalDaemonClient() (daemonClient, error) {
	client, err := sandbox.NewLocalClient()
	if err != nil {
		return nil, err
	}
	return sdkDaemonClient{sandboxes: client.Sandboxes}, nil
}

type sdkDaemonClient struct {
	sandboxes *sandbox.SandboxesClient
}

func (c sdkDaemonClient) List(ctx context.Context, opts sandbox.ListSandboxesOptions) ([]sandboxHandle, error) {
	var handles []sandboxHandle
	for sbx, err := range c.sandboxes.List(ctx, opts) {
		if err != nil {
			return nil, err
		}
		handles = append(handles, sbx)
	}
	return handles, nil
}

func (c sdkDaemonClient) Get(ctx context.Context, id string) (sandboxHandle, error) {
	return c.sandboxes.Get(ctx, id)
}

func (c sdkDaemonClient) Create(ctx context.Context, displayName string) (sandboxHandle, error) {
	return c.sandboxes.Create(ctx, sandbox.WithCreateDisplayName(displayName))
}

func (c sdkDaemonClient) Delete(ctx context.Context, id string) error {
	return c.sandboxes.Delete(ctx, id)
}

var errDaemonUnreachable = fmt.Errorf("the local Docker Sandboxes daemon is not reachable")

type unreachableDaemon struct {
	err error
}

func (u unreachableDaemon) List(context.Context, sandbox.ListSandboxesOptions) ([]sandboxHandle, error) {
	return nil, u.failure()
}

func (u unreachableDaemon) Get(context.Context, string) (sandboxHandle, error) {
	return nil, u.failure()
}

func (u unreachableDaemon) Create(context.Context, string) (sandboxHandle, error) {
	return nil, u.failure()
}

func (u unreachableDaemon) Delete(context.Context, string) error {
	return u.failure()
}

func (u unreachableDaemon) failure() error {
	return fmt.Errorf("%w: %w", errDaemonUnreachable, u.err)
}
