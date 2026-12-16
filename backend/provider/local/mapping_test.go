package local

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"syscall"
	"testing"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/docker/sandbox-sdk/go"
)

func TestFromSDKStatus(t *testing.T) {
	tests := []struct {
		sdk  sandbox.SandboxStatus
		want domain.SandboxStatus
	}{
		{sdk: sandbox.SandboxStatusCreating, want: domain.StatusCreating},
		{sdk: sandbox.SandboxStatusStarting, want: domain.StatusStarting},
		{sdk: sandbox.SandboxStatusRunning, want: domain.StatusRunning},
		{sdk: sandbox.SandboxStatusDegraded, want: domain.StatusDegraded},
		{sdk: sandbox.SandboxStatusStopping, want: domain.StatusStopping},
		{sdk: sandbox.SandboxStatusStopped, want: domain.StatusStopped},
		{sdk: sandbox.SandboxStatusDeleting, want: domain.StatusDeleting},
		{sdk: sandbox.SandboxStatusFailed, want: domain.StatusFailed},
		{sdk: sandbox.SandboxStatusUnspecified, want: domain.StatusUnknown},
		{sdk: sandbox.SandboxStatus(""), want: domain.StatusUnknown},
		{sdk: sandbox.SandboxStatus("hibernating"), want: domain.StatusUnknown},
	}

	for _, tt := range tests {
		if got := fromSDKStatus(tt.sdk); got != tt.want {
			t.Errorf("fromSDKStatus(%q) = %q, want %q", tt.sdk, got, tt.want)
		}
	}
}

func TestToSDKStatus(t *testing.T) {
	tests := []struct {
		domainStatus domain.SandboxStatus
		want         sandbox.SandboxStatus
	}{
		{domainStatus: domain.StatusCreating, want: sandbox.SandboxStatusCreating},
		{domainStatus: domain.StatusStarting, want: sandbox.SandboxStatusStarting},
		{domainStatus: domain.StatusRunning, want: sandbox.SandboxStatusRunning},
		{domainStatus: domain.StatusDegraded, want: sandbox.SandboxStatusDegraded},
		{domainStatus: domain.StatusStopping, want: sandbox.SandboxStatusStopping},
		{domainStatus: domain.StatusStopped, want: sandbox.SandboxStatusStopped},
		{domainStatus: domain.StatusDeleting, want: sandbox.SandboxStatusDeleting},
		{domainStatus: domain.StatusFailed, want: sandbox.SandboxStatusFailed},
		{domainStatus: domain.StatusUnknown, want: sandbox.SandboxStatusUnspecified},
		{domainStatus: domain.SandboxStatus(""), want: sandbox.SandboxStatus("")},
	}

	for _, tt := range tests {
		if got := toSDKStatus(tt.domainStatus); got != tt.want {
			t.Errorf("toSDKStatus(%q) = %q, want %q", tt.domainStatus, got, tt.want)
		}
	}
}

func TestToSDKListOptions(t *testing.T) {
	tests := []struct {
		filter domain.ListFilter
		want   sandbox.ListSandboxesOptions
	}{
		{filter: domain.ListFilter{}, want: sandbox.ListSandboxesOptions{}},
		{filter: domain.ListFilter{Status: domain.StatusRunning}, want: sandbox.ListSandboxesOptions{Status: sandbox.SandboxStatusRunning}},
		{filter: domain.ListFilter{Status: domain.StatusUnknown}, want: sandbox.ListSandboxesOptions{Status: sandbox.SandboxStatusUnspecified}},
	}

	for _, tt := range tests {
		if got := toSDKListOptions(tt.filter); got != tt.want {
			t.Errorf("toSDKListOptions(%+v) = %+v, want %+v", tt.filter, got, tt.want)
		}
	}
}

func TestKitNames(t *testing.T) {
	tests := []struct {
		name string
		kits []sandbox.SandboxKit
		want []string
	}{
		{
			name: "nil kits yield an empty slice",
			kits: nil,
			want: []string{},
		},
		{
			name: "name wins over ref",
			kits: []sandbox.SandboxKit{{Ref: "docker.io/kits/sh:v1", Name: "sh"}, {Ref: "docker.io/kits/claude:v1"}},
			want: []string{"sh", "docker.io/kits/claude:v1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kitNames(tt.kits); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("kitNames(%+v) = %+v, want %+v", tt.kits, got, tt.want)
			}
		})
	}
}

func TestLabelsOf(t *testing.T) {
	if got := labelsOf(nil); !reflect.DeepEqual(got, map[string]string{}) {
		t.Errorf("labelsOf(nil) = %#v, want an empty map", got)
	}
	original := map[string]string{"team": "infra"}
	if got := labelsOf(original); !reflect.DeepEqual(got, original) {
		t.Errorf("labelsOf(%v) = %v, want %v", original, got, original)
	}
}

func TestMapError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantCode    domain.ErrorCode
		wantMessage string
	}{
		{
			name:     "nil error",
			err:      nil,
			wantCode: "",
		},
		{
			name:        "api not found",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeNotFound, Message: "no such sandbox"},
			wantCode:    domain.ErrNotFound,
			wantMessage: "no such sandbox",
		},
		{
			name:        "api not found wrapped by the transport",
			err:         fmt.Errorf("sandbox: GET /v0/sandboxes/abc (request id 1): %w", &sandbox.Error{Code: sandbox.ErrorCodeNotFound, Message: "no such sandbox"}),
			wantCode:    domain.ErrNotFound,
			wantMessage: "no such sandbox",
		},
		{
			name:        "api conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeConflict, Message: "already starting"},
			wantCode:    domain.ErrConflict,
			wantMessage: "already starting",
		},
		{
			name:        "api already exists is conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeAlreadyExists, Message: "name in use"},
			wantCode:    domain.ErrConflict,
			wantMessage: "name in use",
		},
		{
			name:        "api failed precondition is conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeFailedPrecondition, Message: "still starting"},
			wantCode:    domain.ErrConflict,
			wantMessage: "still starting",
		},
		{
			name:        "api resource exhausted is conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeResourceExhausted, Message: "too many sandboxes"},
			wantCode:    domain.ErrConflict,
			wantMessage: "too many sandboxes",
		},
		{
			name:        "api gone is conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeGone, Message: "deleted"},
			wantCode:    domain.ErrConflict,
			wantMessage: "deleted",
		},
		{
			name:        "api invalid argument",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInvalidArgument, Message: "bad name"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "bad name",
		},
		{
			name:        "api out of range is invalid input",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeOutOfRange, Message: "too big"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "too big",
		},
		{
			name:        "api unavailable is daemon unavailable",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnavailable, Message: "overloaded"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "overloaded",
		},
		{
			name:        "api deadline exceeded is daemon unavailable",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeDeadlineExceeded, Message: "too slow"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "too slow",
		},
		{
			name:        "api internal",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInternal, Message: "kaboom"},
			wantCode:    domain.ErrInternal,
			wantMessage: "kaboom",
		},
		{
			name:     "api error without message falls back to the full error",
			err:      &sandbox.Error{Code: sandbox.ErrorCodeInternal},
			wantCode: domain.ErrInternal,
		},
		{
			name:        "daemon not running (unix socket missing)",
			err:         fmt.Errorf("sandbox: GET /v0/sandboxes (request id 84c4): the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: %w", syscall.ENOENT),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "sandbox: GET /v0/sandboxes (request id 84c4): the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: no such file or directory",
		},
		{
			name:        "daemon refused the connection",
			err:         fmt.Errorf("the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: %w", syscall.ECONNREFUSED),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: connection refused",
		},
		{
			name:        "bare connection refused maps to daemon unavailable",
			err:         syscall.ECONNREFUSED,
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "connection refused",
		},
		{
			name:        "daemon connect failure string",
			err:         errors.New("sandbox: GET /v0/sandboxes (request id 9): could not connect to the local daemon at /x/sandboxd.sock: permission denied"),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "sandbox: GET /v0/sandboxes (request id 9): could not connect to the local daemon at /x/sandboxd.sock: permission denied",
		},
		{
			name:        "construction failure sentinel",
			err:         unreachableDaemon{err: errors.New("no home directory")}.failure(),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "the local Docker Sandboxes daemon is not reachable: no home directory",
		},
		{
			name:        "context deadline exceeded",
			err:         context.DeadlineExceeded,
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: "context deadline exceeded",
		},
		{
			name:        "context canceled",
			err:         context.Canceled,
			wantCode:    domain.ErrInternal,
			wantMessage: "context canceled",
		},
		{
			name:        "plain error",
			err:         errors.New("something else entirely"),
			wantCode:    domain.ErrInternal,
			wantMessage: "something else entirely",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.err)
			if tt.wantCode == "" {
				if got != nil {
					t.Fatalf("mapError(nil) = %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("mapError returned nil, want an error")
			}
			if got.Code != tt.wantCode {
				t.Errorf("mapError code = %q, want %q", got.Code, tt.wantCode)
			}
			if tt.wantMessage != "" && got.Message != tt.wantMessage {
				t.Errorf("mapError message = %q, want %q", got.Message, tt.wantMessage)
			}
		})
	}
}
