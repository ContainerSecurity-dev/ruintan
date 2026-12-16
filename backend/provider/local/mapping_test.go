package local

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strings"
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
	socketPath := "/home/user/.docker/sandboxes/sandboxd.sock"
	tests := []struct {
		name        string
		err         error
		wantCode    domain.ErrorCode
		wantMessage string
		forbid      []string
	}{
		{
			name: "nil error",
			err:  nil,
		},
		{
			name:        "api invalid argument",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInvalidArgument, Message: "the display name must not be empty"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "the display name must not be empty",
		},
		{
			name:        "api out of range",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeOutOfRange, Message: "the cache size is out of range"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "the cache size is out of range",
		},
		{
			name:        "api request too large",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeRequestTooLarge, Message: "the request body is too large"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "the request body is too large",
		},
		{
			name:        "api unsupported media type",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnsupportedMediaType, Message: "the content type is not supported"},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: "the content type is not supported",
		},
		{
			name:        "api unauthenticated",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnauthenticated, Message: "authentication required"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonSignInMessage,
			forbid:      []string{"authentication required"},
		},
		{
			name:        "api permission denied",
			err:         &sandbox.Error{Code: sandbox.ErrorCodePermissionDenied, Message: "you do not have access to sandboxes"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonSignInMessage,
			forbid:      []string{"you do not have access"},
		},
		{
			name:        "api not found",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeNotFound, Message: "no such sandbox"},
			wantCode:    domain.ErrNotFound,
			wantMessage: "no such sandbox",
		},
		{
			name:        "api method not allowed",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeMethodNotAllowed, Message: "the method is not allowed for this resource"},
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
			forbid:      []string{"not allowed for this resource"},
		},
		{
			name:        "api conflict",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeConflict, Message: "the sandbox is already starting"},
			wantCode:    domain.ErrConflict,
			wantMessage: "the sandbox is already starting",
		},
		{
			name:        "api already exists",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeAlreadyExists, Message: "a sandbox with that display name already exists"},
			wantCode:    domain.ErrConflict,
			wantMessage: "a sandbox with that display name already exists",
		},
		{
			name:        "api failed precondition",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeFailedPrecondition, Message: "the sandbox is not running"},
			wantCode:    domain.ErrConflict,
			wantMessage: "the sandbox is not running",
		},
		{
			name:        "api gone",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeGone, Message: "the sandbox was already deleted"},
			wantCode:    domain.ErrConflict,
			wantMessage: "the sandbox was already deleted",
		},
		{
			name:        "api resource exhausted",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeResourceExhausted, Message: "the sandbox limit was reached"},
			wantCode:    domain.ErrConflict,
			wantMessage: "the sandbox limit was reached",
		},
		{
			name:        "api internal",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInternal, Message: "the daemon hit an unexpected condition"},
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
			forbid:      []string{"unexpected condition"},
		},
		{
			name:        "api upstream error",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUpstreamError, Message: "the container runtime failed"},
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
			forbid:      []string{"container runtime"},
		},
		{
			name:        "api unsupported",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnsupported, Message: "the daemon is too old for this endpoint"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonUpdateMessage,
			forbid:      []string{"too old"},
		},
		{
			name:        "api unimplemented",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnimplemented, Message: "the operation is not implemented"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonUpdateMessage,
			forbid:      []string{"not implemented"},
		},
		{
			name:        "api unavailable",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeUnavailable, Message: "the daemon is overloaded"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonUnavailableMessage,
			forbid:      []string{"overloaded"},
		},
		{
			name:        "api deadline exceeded",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeDeadlineExceeded, Message: "the request took too long"},
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonTimeoutMessage,
			forbid:      []string{"took too long"},
		},
		{
			name:        "api not found without a message",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeNotFound},
			wantCode:    domain.ErrNotFound,
			wantMessage: notFoundMessage,
		},
		{
			name:        "api conflict without a message",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeConflict},
			wantCode:    domain.ErrConflict,
			wantMessage: conflictMessage,
		},
		{
			name:        "api invalid argument without a message",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInvalidArgument},
			wantCode:    domain.ErrInvalidInput,
			wantMessage: invalidInputMessage,
		},
		{
			name:        "api internal without a message",
			err:         &sandbox.Error{Code: sandbox.ErrorCodeInternal},
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
		},
		{
			name:        "api not found wrapped by the transport",
			err:         fmt.Errorf("sandbox: GET /v0/sandboxes/abc (request id 1): %w", &sandbox.Error{Code: sandbox.ErrorCodeNotFound, Message: "no such sandbox"}),
			wantCode:    domain.ErrNotFound,
			wantMessage: "no such sandbox",
		},
		{
			name:        "transport daemon-down string with request id and socket path",
			err:         fmt.Errorf("sandbox: GET /v0/sandboxes (request id 84c4): the local daemon is not running at /root/.local/state/sandboxes/sandboxes/sandboxd/sandboxd.sock: %w", syscall.ENOENT),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
			forbid:      []string{"/root/.local"},
		},
		{
			name: "wrapped net op error with the socket path",
			err: fmt.Errorf("sandbox: GET /v0/sandboxes (request id 4f0a): %w", &net.OpError{
				Op:   "dial",
				Net:  "unix",
				Addr: &net.UnixAddr{Name: socketPath, Net: "unix"},
				Err:  syscall.ECONNREFUSED,
			}),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
			forbid:      []string{socketPath, "dial unix"},
		},
		{
			name:        "bare connection refused",
			err:         syscall.ECONNREFUSED,
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
			forbid:      []string{"connection refused"},
		},
		{
			name:        "socket file missing",
			err:         syscall.ENOENT,
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
		},
		{
			name:        "daemon connect failure string",
			err:         errors.New("sandbox: GET /v0/sandboxes (request id 9): could not connect to the local daemon at /x/sandboxd.sock: permission denied"),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
			forbid:      []string{"permission denied", "/x/"},
		},
		{
			name:        "construction failure sentinel",
			err:         unreachableDaemon{err: errors.New("no home directory")}.failure(),
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonNotRunningMessage,
			forbid:      []string{"no home directory"},
		},
		{
			name:        "context deadline exceeded",
			err:         context.DeadlineExceeded,
			wantCode:    domain.ErrDaemonUnavailable,
			wantMessage: daemonTimeoutMessage,
			forbid:      []string{"context deadline exceeded"},
		},
		{
			name:        "context canceled",
			err:         context.Canceled,
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
			forbid:      []string{"context canceled"},
		},
		{
			name:        "plain error",
			err:         errors.New("something else entirely"),
			wantCode:    domain.ErrInternal,
			wantMessage: internalMessage,
			forbid:      []string{"something else"},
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
			if got.Message != tt.wantMessage {
				t.Errorf("mapError message = %q, want %q", got.Message, tt.wantMessage)
			}
			banned := append([]string{".sock", "request id"}, tt.forbid...)
			for _, substring := range banned {
				if strings.Contains(got.Message, substring) {
					t.Errorf("mapError message = %q leaks %q", got.Message, substring)
				}
			}
		})
	}
}

func TestReasonSentinelsMapToConflict(t *testing.T) {
	tests := []struct {
		name     string
		sentinel error
		apiErr   *sandbox.Error
	}{
		{
			name:     "name in use",
			sentinel: sandbox.ErrNameInUse,
			apiErr: &sandbox.Error{
				Code:    sandbox.ErrorCodeAlreadyExists,
				Details: sandbox.ErrorDetails{Reason: "NAME_IN_USE"},
				Message: "a sandbox with that display name already exists",
			},
		},
		{
			name:     "sandbox not running",
			sentinel: sandbox.ErrSandboxNotRunning,
			apiErr: &sandbox.Error{
				Code:    sandbox.ErrorCodeFailedPrecondition,
				Details: sandbox.ErrorDetails{Reason: "SANDBOX_NOT_RUNNING"},
				Message: "the sandbox is not running",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.apiErr, tt.sentinel) {
				t.Fatalf("errors.Is(%+v, %v) = false; the SDK no longer matches this reason sentinel", tt.apiErr, tt.sentinel)
			}
			got := mapError(tt.apiErr)
			if got.Code != domain.ErrConflict {
				t.Errorf("mapError code = %q, want %q", got.Code, domain.ErrConflict)
			}
			if got.Message != tt.apiErr.Message {
				t.Errorf("mapError message = %q, want the API message %q", got.Message, tt.apiErr.Message)
			}
		})
	}
}
