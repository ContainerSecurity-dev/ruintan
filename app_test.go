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

func (f *fakeProvider) List(ctx context.Context, _ domain.ListFilter) ([]domain.Sandbox, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return f.listResult, f.listErr
}

func (f *fakeProvider) Get(ctx context.Context, _ string) (domain.Sandbox, error) {
	if ctx.Err() != nil {
		return domain.Sandbox{}, ctx.Err()
	}
	return domain.Sandbox{}, nil
}

func (f *fakeProvider) Create(ctx context.Context, _ domain.CreateSpec) (domain.Sandbox, error) {
	if ctx.Err() != nil {
		return domain.Sandbox{}, ctx.Err()
	}
	return f.createSbx, f.createErr
}

func (f *fakeProvider) Start(ctx context.Context, _ string) (domain.Sandbox, error) {
	if ctx.Err() != nil {
		return domain.Sandbox{}, ctx.Err()
	}
	return domain.Sandbox{}, f.startErr
}

func (f *fakeProvider) Stop(ctx context.Context, _ string) (domain.Sandbox, error) {
	if ctx.Err() != nil {
		return domain.Sandbox{}, ctx.Err()
	}
	return domain.Sandbox{}, nil
}

func (f *fakeProvider) Delete(ctx context.Context, _ string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return f.deleteErr
}

var _ provider.Provider = (*fakeProvider)(nil)

func TestBridgeContractMatchesPlan(t *testing.T) {
	want := map[string][]reflect.Type{
		"ProviderInfo":  {},
		"ListSandboxes": {reflect.TypeOf(domain.SandboxStatus(""))},
		"CreateSandbox": {reflect.TypeOf(domain.CreateSpec{})},
		"StartSandbox":  {reflect.TypeOf("")},
		"StopSandbox":   {reflect.TypeOf("")},
		"DeleteSandbox": {reflect.TypeOf("")},
	}
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	appType := reflect.TypeOf(&App{})

	exported := map[string]bool{}
	for i := 0; i < appType.NumMethod(); i++ {
		m := appType.Method(i)
		exported[m.Name] = true

		wantParams, ok := want[m.Name]
		if !ok {
			t.Errorf("exported method App.%s is not part of the plan.md bridge contract", m.Name)
			continue
		}
		if m.Type.In(0) != appType {
			t.Fatalf("Method(%d).Type.In(0) = %s, want the *App receiver", i, m.Type.In(0))
		}
		params := make([]reflect.Type, 0, m.Type.NumIn()-1)
		for j := 1; j < m.Type.NumIn(); j++ {
			if m.Type.In(j) == ctxType {
				t.Errorf("App.%s must not take context.Context: wails registers every parameter as a JS input", m.Name)
			}
			params = append(params, m.Type.In(j))
		}
		if !reflect.DeepEqual(params, wantParams) {
			t.Errorf("App.%s parameters = %v, want %v", m.Name, params, wantParams)
		}
	}

	for name := range want {
		if !exported[name] {
			t.Errorf("plan.md bridge method App.%s is missing", name)
		}
	}
}

func TestBridgeCallsDeriveFromWailsStartupContext(t *testing.T) {
	app := NewApp(&fakeProvider{listResult: []domain.Sandbox{{ID: "sbx-1"}}})

	if _, err := app.ListSandboxes(""); err != nil {
		t.Fatalf("before startup, calls must fall back to context.Background: %v", err)
	}

	wailsCtx, cancel := context.WithCancel(context.Background())
	app.startup(wailsCtx)
	cancel()

	if info := app.ProviderInfo(); info.Available {
		t.Errorf("ProviderInfo().Available = true after the wails context was canceled, want false (message %q)", info.Message)
	}
	if _, err := app.ListSandboxes(""); !errors.Is(err, context.Canceled) {
		t.Errorf("ListSandboxes error = %v, want context.Canceled", err)
	}
	if _, err := app.CreateSandbox(domain.CreateSpec{DisplayName: "alpha"}); !errors.Is(err, context.Canceled) {
		t.Errorf("CreateSandbox error = %v, want context.Canceled", err)
	}
	if _, err := app.StartSandbox("sbx-1"); !errors.Is(err, context.Canceled) {
		t.Errorf("StartSandbox error = %v, want context.Canceled", err)
	}
	if _, err := app.StopSandbox("sbx-1"); !errors.Is(err, context.Canceled) {
		t.Errorf("StopSandbox error = %v, want context.Canceled", err)
	}
	if err := app.DeleteSandbox("sbx-1"); !errors.Is(err, context.Canceled) {
		t.Errorf("DeleteSandbox error = %v, want context.Canceled", err)
	}
}

func TestAppProviderInfo(t *testing.T) {
	app := NewApp(&fakeProvider{listErr: &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "down"}})

	info := app.ProviderInfo()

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

	got, err := app.ListSandboxes("")
	if err != nil {
		t.Fatalf("ListSandboxes: %v", err)
	}
	if !reflect.DeepEqual(got, []domain.Sandbox{{ID: "sbx-1"}}) {
		t.Errorf("ListSandboxes = %+v, want the provider result", got)
	}

	_, err = app.ListSandboxes(domain.SandboxStatus("bogus"))
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrInvalidInput {
		t.Fatalf("ListSandboxes error = %v, want invalid_input", err)
	}
}

func TestAppLifecycle(t *testing.T) {
	app := NewApp(&fakeProvider{createSbx: domain.Sandbox{ID: "sbx-new"}})

	created, err := app.CreateSandbox(domain.CreateSpec{DisplayName: "alpha"})
	if err != nil {
		t.Fatalf("CreateSandbox: %v", err)
	}
	if created.ID != "sbx-new" {
		t.Errorf("CreateSandbox = %+v, want the provider result", created)
	}

	_, err = app.CreateSandbox(domain.CreateSpec{DisplayName: ""})
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrInvalidInput {
		t.Fatalf("CreateSandbox with an empty name error = %v, want invalid_input", err)
	}

	failing := NewApp(&fakeProvider{createErr: &domain.Error{Code: domain.ErrConflict, Message: "name in use"}})
	_, err = failing.CreateSandbox(domain.CreateSpec{DisplayName: "alpha"})
	if !errors.As(err, &domainErr) || domainErr.Code != domain.ErrConflict {
		t.Fatalf("CreateSandbox error = %v, want conflict", err)
	}

	if _, err := app.StartSandbox("sbx-1"); err != nil {
		t.Errorf("StartSandbox: %v", err)
	}
	if _, err := app.StopSandbox("sbx-1"); err != nil {
		t.Errorf("StopSandbox: %v", err)
	}
	if err := app.DeleteSandbox("sbx-1"); err != nil {
		t.Errorf("DeleteSandbox: %v", err)
	}
	if err := app.DeleteSandbox(""); err == nil {
		t.Error("DeleteSandbox accepted an empty id")
	}
}
