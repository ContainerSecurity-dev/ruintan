package main

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/ContainerSecurity-dev/ruintan/backend/provider"
)

type fakeProvider struct {
	listResult []domain.Sandbox
	listErr    error
	createSbx  domain.Sandbox
	createErr  error
	startErr   error
	deleteErr  error
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) List(context.Context, domain.ListFilter) ([]domain.Sandbox, error) {
	return f.listResult, f.listErr
}

func (f *fakeProvider) Get(context.Context, string) (domain.Sandbox, error) {
	return domain.Sandbox{}, nil
}

func (f *fakeProvider) Create(_ context.Context, spec domain.CreateSpec) (domain.Sandbox, error) {
	return f.createSbx, f.createErr
}

func (f *fakeProvider) Start(context.Context, string) (domain.Sandbox, error) {
	return domain.Sandbox{}, f.startErr
}

func (f *fakeProvider) Stop(context.Context, string) (domain.Sandbox, error) {
	return domain.Sandbox{}, nil
}

func (f *fakeProvider) Delete(context.Context, string) error {
	return f.deleteErr
}

var _ provider.Provider = (*fakeProvider)(nil)

func TestAppProviderInfo(t *testing.T) {
	app := NewApp(&fakeProvider{listErr: &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "down"}})

	info := app.ProviderInfo(context.Background())

	if info.Name != "fake" {
		t.Errorf("Name = %q, want %q", info.Name, "fake")
	}
	if info.Available {
		t.Error("Available = true, want false")
	}
	if info.Message != "down" {
		t.Errorf("Message = %q, want %q", info.Message, "down")
	}
}

func TestAppListSandboxes(t *testing.T) {
	app := NewApp(&fakeProvider{listResult: []domain.Sandbox{{ID: "sbx-1"}}})

	got, err := app.ListSandboxes(context.Background(), "")
	if err != nil {
		t.Fatalf("ListSandboxes: %v", err)
	}
	if !reflect.DeepEqual(got, []domain.Sandbox{{ID: "sbx-1"}}) {
		t.Errorf("ListSandboxes = %+v, want the provider result", got)
	}

	_, err = app.ListSandboxes(context.Background(), domain.SandboxStatus("bogus"))
	if err == nil {
		t.Fatal("ListSandboxes accepted a bogus status")
	}
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrInvalidInput {
		t.Fatalf("ListSandboxes error = %v, want invalid_input", err)
	}
}

func TestAppLifecycle(t *testing.T) {
	app := NewApp(&fakeProvider{createSbx: domain.Sandbox{ID: "sbx-new"}})

	created, err := app.CreateSandbox(context.Background(), domain.CreateSpec{DisplayName: "alpha"})
	if err != nil {
		t.Fatalf("CreateSandbox: %v", err)
	}
	if created.ID != "sbx-new" {
		t.Errorf("CreateSandbox = %+v, want the provider result", created)
	}

	failing := NewApp(&fakeProvider{createErr: &domain.Error{Code: domain.ErrConflict, Message: "name in use"}})
	_, err = failing.CreateSandbox(context.Background(), domain.CreateSpec{DisplayName: "alpha"})
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrConflict {
		t.Fatalf("CreateSandbox error = %v, want conflict", err)
	}

	_, err = app.CreateSandbox(context.Background(), domain.CreateSpec{DisplayName: ""})
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrInvalidInput {
		t.Fatalf("CreateSandbox with an empty name error = %v, want invalid_input", err)
	}

	if _, err := app.StartSandbox(context.Background(), "sbx-1"); err != nil {
		t.Errorf("StartSandbox: %v", err)
	}
	if _, err := app.StopSandbox(context.Background(), "sbx-1"); err != nil {
		t.Errorf("StopSandbox: %v", err)
	}
	if err := app.DeleteSandbox(context.Background(), "sbx-1"); err != nil {
		t.Errorf("DeleteSandbox: %v", err)
	}
	if err := app.DeleteSandbox(context.Background(), ""); err == nil {
		t.Error("DeleteSandbox accepted an empty id")
	}
}
