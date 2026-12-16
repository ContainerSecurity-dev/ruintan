package local

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/docker/sandbox-sdk/go"
)

var ctx = context.Background()

func domainErrorOf(t *testing.T, err error) *domain.Error {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a *domain.Error, got %T: %v", err, err)
	}
	return domainErr
}

func TestName(t *testing.T) {
	p := New()
	if p.Name() != "local" {
		t.Fatalf("Name() = %q, want %q", p.Name(), "local")
	}
}

func TestList(t *testing.T) {
	createdAt := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	tests := []struct {
		name        string
		handles     []sandboxHandle
		listErr     error
		filter      domain.ListFilter
		want        []domain.Sandbox
		wantOpts    sandbox.ListSandboxesOptions
		wantErrCode domain.ErrorCode
	}{
		{
			name:     "maps handles",
			handles:  []sandboxHandle{&fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-1", DisplayName: "alpha", Status: sandbox.SandboxStatusRunning, ImageRef: "docker.io/library/alpine:latest", Kits: []sandbox.SandboxKit{{Ref: "docker.io/kits/shell:v1", Name: "shell"}}, Labels: map[string]string{"team": "infra"}, CreatedAt: createdAt}}},
			filter:   domain.ListFilter{},
			wantOpts: sandbox.ListSandboxesOptions{},
			want: []domain.Sandbox{{
				ID: "sbx-1", DisplayName: "alpha", Status: domain.StatusRunning,
				ImageRef: "docker.io/library/alpine:latest", Kits: []string{"shell"},
				Labels: map[string]string{"team": "infra"}, CreatedAt: createdAt, Provider: "local",
			}},
		},
		{
			name:     "empty list yields an empty slice",
			handles:  nil,
			filter:   domain.ListFilter{},
			wantOpts: sandbox.ListSandboxesOptions{},
			want:     []domain.Sandbox{},
		},
		{
			name:     "unspecified status maps to unknown and nil maps to empty collections",
			handles:  []sandboxHandle{&fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-2", Status: sandbox.SandboxStatusUnspecified}}},
			filter:   domain.ListFilter{},
			wantOpts: sandbox.ListSandboxesOptions{},
			want: []domain.Sandbox{{
				ID: "sbx-2", Status: domain.StatusUnknown, Kits: []string{},
				Labels: map[string]string{}, Provider: "local",
			}},
		},
		{
			name:     "running filter forwards the status",
			filter:   domain.ListFilter{Status: domain.StatusRunning},
			wantOpts: sandbox.ListSandboxesOptions{Status: sandbox.SandboxStatusRunning},
			want:     []domain.Sandbox{},
		},
		{
			name:     "unknown filter forwards as unspecified",
			filter:   domain.ListFilter{Status: domain.StatusUnknown},
			wantOpts: sandbox.ListSandboxesOptions{Status: sandbox.SandboxStatusUnspecified},
			want:     []domain.Sandbox{},
		},
		{
			name:        "api error is mapped",
			listErr:     &sandbox.Error{Code: sandbox.ErrorCodeUnavailable, Message: "the daemon is overloaded"},
			filter:      domain.ListFilter{},
			wantOpts:    sandbox.ListSandboxesOptions{},
			wantErrCode: domain.ErrDaemonUnavailable,
		},
		{
			name:        "daemon socket missing is daemon_unavailable",
			listErr:     fmt.Errorf("sandbox: GET /v0/sandboxes (request id 84c4f2): the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: %w", syscall.ENOENT),
			filter:      domain.ListFilter{},
			wantOpts:    sandbox.ListSandboxesOptions{},
			wantErrCode: domain.ErrDaemonUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeClient{listHandles: tt.handles, listErr: tt.listErr}
			p := &Provider{client: client}

			got, err := p.List(ctx, tt.filter)

			if len(client.listOpts) != 1 || client.listOpts[0] != tt.wantOpts {
				t.Errorf("List opts = %+v, want %+v", client.listOpts, tt.wantOpts)
			}
			if tt.wantErrCode != "" {
				domainErr := domainErrorOf(t, err)
				if domainErr.Code != tt.wantErrCode {
					t.Errorf("List error code = %q, want %q (message: %q)", domainErr.Code, tt.wantErrCode, domainErr.Message)
				}
				return
			}
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("List returned %d sandboxes, want %d: %+v", len(got), len(tt.want), got)
			}
			for i := range got {
				if !reflect.DeepEqual(got[i], tt.want[i]) {
					t.Errorf("List[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name        string
		handle      sandboxHandle
		getErr      error
		want        domain.Sandbox
		wantErrCode domain.ErrorCode
	}{
		{
			name:   "maps the handle",
			handle: &fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-1", DisplayName: "alpha", Status: sandbox.SandboxStatusStopped}},
			want:   domain.Sandbox{ID: "sbx-1", DisplayName: "alpha", Status: domain.StatusStopped, Kits: []string{}, Labels: map[string]string{}, Provider: "local"},
		},
		{
			name:        "not found",
			getErr:      &sandbox.Error{Code: sandbox.ErrorCodeNotFound, Message: "no such sandbox"},
			wantErrCode: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeClient{getHandle: tt.handle, getErr: tt.getErr}
			p := &Provider{client: client}

			got, err := p.Get(ctx, "sbx-1")

			if tt.wantErrCode != "" {
				domainErr := domainErrorOf(t, err)
				if domainErr.Code != tt.wantErrCode {
					t.Errorf("Get error code = %q, want %q", domainErr.Code, tt.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Get = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name        string
		spec        domain.CreateSpec
		handle      sandboxHandle
		createErr   error
		wantName    string
		want        domain.Sandbox
		wantErrCode domain.ErrorCode
	}{
		{
			name:     "creates with the display name",
			spec:     domain.CreateSpec{DisplayName: "beta"},
			handle:   &fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-new", DisplayName: "beta", Status: sandbox.SandboxStatusCreating}},
			wantName: "beta",
			want:     domain.Sandbox{ID: "sbx-new", DisplayName: "beta", Status: domain.StatusCreating, Kits: []string{}, Labels: map[string]string{}, Provider: "local"},
		},
		{
			name:        "conflict maps to conflict",
			spec:        domain.CreateSpec{DisplayName: "beta"},
			createErr:   &sandbox.Error{Code: sandbox.ErrorCodeAlreadyExists, Message: "name in use"},
			wantName:    "beta",
			wantErrCode: domain.ErrConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeClient{createHandle: tt.handle, createErr: tt.createErr}
			p := &Provider{client: client}

			got, err := p.Create(ctx, tt.spec)

			if client.createName != tt.wantName {
				t.Errorf("Create passed display name %q, want %q", client.createName, tt.wantName)
			}
			if tt.wantErrCode != "" {
				domainErr := domainErrorOf(t, err)
				if domainErr.Code != tt.wantErrCode {
					t.Errorf("Create error code = %q, want %q", domainErr.Code, tt.wantErrCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Create = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLifecycle(t *testing.T) {
	startedHandle := &fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-1", DisplayName: "alpha", Status: sandbox.SandboxStatusRunning}}
	stoppedHandle := &fakeHandle{info: sandbox.SandboxInfo{ID: "sbx-1", DisplayName: "alpha", Status: sandbox.SandboxStatusStopped}}

	t.Run("start returns the refreshed handle", func(t *testing.T) {
		client := &fakeClient{getHandle: startedHandle}
		p := &Provider{client: client}

		got, err := p.Start(ctx, "sbx-1")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		if client.getID != "sbx-1" {
			t.Errorf("Start fetched id %q, want %q", client.getID, "sbx-1")
		}
		if startedHandle.starts != 1 {
			t.Errorf("Start called Start %d times, want 1", startedHandle.starts)
		}
		if got.Status != domain.StatusRunning {
			t.Errorf("Start = %+v, want running status", got)
		}
	})

	t.Run("stop returns the refreshed handle", func(t *testing.T) {
		client := &fakeClient{getHandle: stoppedHandle}
		p := &Provider{client: client}

		got, err := p.Stop(ctx, "sbx-1")
		if err != nil {
			t.Fatalf("Stop: %v", err)
		}
		if stoppedHandle.stops != 1 {
			t.Errorf("Stop called Stop %d times, want 1", stoppedHandle.stops)
		}
		if got.Status != domain.StatusStopped {
			t.Errorf("Stop = %+v, want stopped status", got)
		}
	})

	t.Run("start with a missing sandbox is not_found", func(t *testing.T) {
		client := &fakeClient{getErr: &sandbox.Error{Code: sandbox.ErrorCodeNotFound}}
		p := &Provider{client: client}

		_, err := p.Start(ctx, "gone")
		domainErr := domainErrorOf(t, err)
		if domainErr.Code != domain.ErrNotFound {
			t.Errorf("Start error code = %q, want %q", domainErr.Code, domain.ErrNotFound)
		}
	})

	t.Run("stop error is mapped", func(t *testing.T) {
		client := &fakeClient{getHandle: &fakeHandle{stopErr: &sandbox.Error{Code: sandbox.ErrorCodeFailedPrecondition, Message: "still starting"}}}
		p := &Provider{client: client}

		_, err := p.Stop(ctx, "sbx-1")
		domainErr := domainErrorOf(t, err)
		if domainErr.Code != domain.ErrConflict {
			t.Errorf("Stop error code = %q, want %q", domainErr.Code, domain.ErrConflict)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("deletes by id", func(t *testing.T) {
		client := &fakeClient{}
		p := &Provider{client: client}

		if err := p.Delete(ctx, "sbx-1"); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		if client.deleteID != "sbx-1" {
			t.Errorf("Delete passed id %q, want %q", client.deleteID, "sbx-1")
		}
	})

	t.Run("delete error is mapped", func(t *testing.T) {
		client := &fakeClient{deleteErr: fmt.Errorf("the local daemon is not running at /x: %w", syscall.ECONNREFUSED)}
		p := &Provider{client: client}

		err := p.Delete(ctx, "sbx-1")
		domainErr := domainErrorOf(t, err)
		if domainErr.Code != domain.ErrDaemonUnavailable {
			t.Errorf("Delete error code = %q, want %q", domainErr.Code, domain.ErrDaemonUnavailable)
		}
	})
}

func TestUnreachableDaemonClient(t *testing.T) {
	p := &Provider{client: unreachableDaemon{err: errors.New("no home directory")}}

	sandboxes, err := p.List(ctx, domain.ListFilter{})
	domainErr := domainErrorOf(t, err)
	if domainErr.Code != domain.ErrDaemonUnavailable {
		t.Errorf("List error code = %q, want %q", domainErr.Code, domain.ErrDaemonUnavailable)
	}
	if sandboxes != nil {
		t.Errorf("List = %+v, want nil", sandboxes)
	}

	err = p.Delete(ctx, "sbx-1")
	domainErr = domainErrorOf(t, err)
	if domainErr.Code != domain.ErrDaemonUnavailable {
		t.Errorf("Delete error code = %q, want %q", domainErr.Code, domain.ErrDaemonUnavailable)
	}
}
