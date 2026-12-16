package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/ContainerSecurity-dev/ruintan/backend/provider"
)

type fakeProvider struct {
	name string

	listFilter domain.ListFilter
	listResult []domain.Sandbox
	listErr    error

	getID  string
	getSbx domain.Sandbox
	getErr error

	createSpec domain.CreateSpec
	createSbx  domain.Sandbox
	createErr  error

	startID  string
	startSbx domain.Sandbox
	startErr error

	stopID  string
	stopSbx domain.Sandbox
	stopErr error

	deleteID  string
	deleteErr error
}

func (f *fakeProvider) Name() string { return f.name }

func (f *fakeProvider) List(_ context.Context, filter domain.ListFilter) ([]domain.Sandbox, error) {
	f.listFilter = filter
	return f.listResult, f.listErr
}

func (f *fakeProvider) Get(_ context.Context, id string) (domain.Sandbox, error) {
	f.getID = id
	return f.getSbx, f.getErr
}

func (f *fakeProvider) Create(_ context.Context, spec domain.CreateSpec) (domain.Sandbox, error) {
	f.createSpec = spec
	return f.createSbx, f.createErr
}

func (f *fakeProvider) Start(_ context.Context, id string) (domain.Sandbox, error) {
	f.startID = id
	return f.startSbx, f.startErr
}

func (f *fakeProvider) Stop(_ context.Context, id string) (domain.Sandbox, error) {
	f.stopID = id
	return f.stopSbx, f.stopErr
}

func (f *fakeProvider) Delete(_ context.Context, id string) error {
	f.deleteID = id
	return f.deleteErr
}

var _ provider.Provider = (*fakeProvider)(nil)

var testCtx = context.Background()

func invalidInputCode(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a *domain.Error, got %T: %v", err, err)
	}
	if domainErr.Code != domain.ErrInvalidInput {
		t.Errorf("error code = %q, want %q (message: %q)", domainErr.Code, domain.ErrInvalidInput, domainErr.Message)
	}
}

func TestProviderInfo(t *testing.T) {
	tests := []struct {
		name         string
		listErr      error
		wantName     string
		wantAvail    bool
		wantContains string
	}{
		{
			name:      "available",
			wantName:  "local",
			wantAvail: true,
		},
		{
			name:         "daemon unavailable carries the domain message",
			listErr:      &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "the local daemon is not running at /x"},
			wantName:     "local",
			wantContains: "the local daemon is not running at /x",
		},
		{
			name:         "non-domain errors fall back to the error text",
			listErr:      errors.New("boom"),
			wantName:     "local",
			wantContains: "boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := New(&fakeProvider{name: "local", listErr: tt.listErr})

			info := svc.ProviderInfo(testCtx)

			if info.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", info.Name, tt.wantName)
			}
			if info.Available != tt.wantAvail {
				t.Errorf("Available = %v, want %v", info.Available, tt.wantAvail)
			}
			if tt.wantAvail && info.Message != "" {
				t.Errorf("Message = %q, want empty", info.Message)
			}
			if tt.wantContains != "" && !strings.Contains(info.Message, tt.wantContains) {
				t.Errorf("Message = %q, want it to contain %q", info.Message, tt.wantContains)
			}
		})
	}
}

func TestList(t *testing.T) {
	tests := []struct {
		name        string
		status      domain.SandboxStatus
		wantErrCode domain.ErrorCode
	}{
		{name: "no filter"},
		{name: "running filter", status: domain.StatusRunning},
		{name: "unknown filter", status: domain.StatusUnknown},
		{name: "bogus filter", status: domain.SandboxStatus("hibernating"), wantErrCode: domain.ErrInvalidInput},
		{name: "empty-string filter is fine", status: domain.SandboxStatus("")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProvider{name: "local", listResult: []domain.Sandbox{{ID: "sbx-1"}}}
			svc := New(p)

			got, err := svc.List(testCtx, domain.ListFilter{Status: tt.status})

			if tt.wantErrCode != "" {
				var domainErr *domain.Error
				if !errors.As(err, &domainErr) || domainErr.Code != tt.wantErrCode {
					t.Fatalf("List error = %v, want code %q", err, tt.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if !reflect.DeepEqual(p.listFilter, domain.ListFilter{Status: tt.status}) {
				t.Errorf("provider filter = %+v, want %+v", p.listFilter, domain.ListFilter{Status: tt.status})
			}
			if len(got) != 1 || got[0].ID != "sbx-1" {
				t.Errorf("List = %+v, want the provider result", got)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		wantName    string
		wantErrCode domain.ErrorCode
	}{
		{name: "valid name", displayName: "alpha", wantName: "alpha"},
		{name: "whitespace-padded name is forwarded as-is", displayName: " alpha ", wantName: " alpha "},
		{name: "exactly at the length limit", displayName: strings.Repeat("a", 100), wantName: strings.Repeat("a", 100)},
		{name: "one rune over the limit", displayName: strings.Repeat("a", 101), wantErrCode: domain.ErrInvalidInput},
		{name: "multibyte runes count as one", displayName: strings.Repeat("é", 100), wantName: strings.Repeat("é", 100)},
		{name: "empty name", displayName: "", wantErrCode: domain.ErrInvalidInput},
		{name: "whitespace-only name", displayName: "   ", wantErrCode: domain.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProvider{name: "local", createSbx: domain.Sandbox{ID: "sbx-new"}}
			svc := New(p)

			got, err := svc.Create(testCtx, domain.CreateSpec{DisplayName: tt.displayName})

			if tt.wantErrCode != "" {
				var domainErr *domain.Error
				if !errors.As(err, &domainErr) || domainErr.Code != tt.wantErrCode {
					t.Fatalf("Create error = %v, want code %q", err, tt.wantErrCode)
				}
				if p.createSpec.DisplayName != "" {
					t.Errorf("provider was called with %q despite invalid input", p.createSpec.DisplayName)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if p.createSpec.DisplayName != tt.wantName {
				t.Errorf("provider spec = %+v, want display name %q", p.createSpec, tt.wantName)
			}
			if got.ID != "sbx-new" {
				t.Errorf("Create = %+v, want the provider result", got)
			}
		})
	}
}

func TestIDValidation(t *testing.T) {
	tests := []struct {
		id        string
		wantValid bool
	}{
		{id: "sbx-1", wantValid: true},
		{id: " sbx-1 ", wantValid: true},
		{id: "", wantValid: false},
		{id: "   ", wantValid: false},
	}

	for _, tt := range tests {
		for _, call := range []struct {
			name string
			run  func(svc *Service) error
		}{
			{name: "Get", run: func(svc *Service) error { _, err := svc.Get(testCtx, tt.id); return err }},
			{name: "Start", run: func(svc *Service) error { _, err := svc.Start(testCtx, tt.id); return err }},
			{name: "Stop", run: func(svc *Service) error { _, err := svc.Stop(testCtx, tt.id); return err }},
			{name: "Delete", run: func(svc *Service) error { return svc.Delete(testCtx, tt.id) }},
		} {
			t.Run(fmt.Sprintf("%s with id %q", call.name, tt.id), func(t *testing.T) {
				p := &fakeProvider{name: "local", getSbx: domain.Sandbox{ID: "x"}, startSbx: domain.Sandbox{ID: "x"}, stopSbx: domain.Sandbox{ID: "x"}}
				svc := New(p)

				err := call.run(svc)

				if tt.wantValid {
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					return
				}
				invalidInputCode(t, err)
				if p.getID != "" || p.startID != "" || p.stopID != "" || p.deleteID != "" {
					t.Errorf("provider was reached despite the invalid id (get=%q start=%q stop=%q delete=%q)", p.getID, p.startID, p.stopID, p.deleteID)
				}
			})
		}
	}
}

func TestProviderErrorsPassThrough(t *testing.T) {
	daemonDown := &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "down"}

	p := &fakeProvider{name: "local", listErr: daemonDown, createErr: daemonDown, getErr: daemonDown, startErr: daemonDown, stopErr: daemonDown, deleteErr: daemonDown}
	svc := New(p)

	if _, err := svc.List(testCtx, domain.ListFilter{}); err != daemonDown {
		t.Errorf("List error = %v, want %v", err, daemonDown)
	}
	if _, err := svc.Get(testCtx, "sbx-1"); err != daemonDown {
		t.Errorf("Get error = %v, want %v", err, daemonDown)
	}
	if _, err := svc.Create(testCtx, domain.CreateSpec{DisplayName: "alpha"}); err != daemonDown {
		t.Errorf("Create error = %v, want %v", err, daemonDown)
	}
	if _, err := svc.Start(testCtx, "sbx-1"); err != daemonDown {
		t.Errorf("Start error = %v, want %v", err, daemonDown)
	}
	if _, err := svc.Stop(testCtx, "sbx-1"); err != daemonDown {
		t.Errorf("Stop error = %v, want %v", err, daemonDown)
	}
	if err := svc.Delete(testCtx, "sbx-1"); err != daemonDown {
		t.Errorf("Delete error = %v, want %v", err, daemonDown)
	}
}

func TestStartStopForwardIDs(t *testing.T) {
	p := &fakeProvider{name: "local", startSbx: domain.Sandbox{ID: "sbx-1", Status: domain.StatusRunning, CreatedAt: time.Time{}}, stopSbx: domain.Sandbox{ID: "sbx-1", Status: domain.StatusStopped}}
	svc := New(p)

	started, err := svc.Start(testCtx, " sbx-1 ")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if started.Status != domain.StatusRunning {
		t.Errorf("Start = %+v, want running", started)
	}
	if p.startID != " sbx-1 " {
		t.Errorf("provider saw id %q, want %q forwarded as-is", p.startID, " sbx-1 ")
	}

	stopped, err := svc.Stop(testCtx, "sbx-1")
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Status != domain.StatusStopped {
		t.Errorf("Stop = %+v, want stopped", stopped)
	}
	if p.stopID != "sbx-1" {
		t.Errorf("provider saw id %q, want %q", p.stopID, "sbx-1")
	}
}
