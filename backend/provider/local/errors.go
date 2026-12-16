package local

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"syscall"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/docker/sandbox-sdk/go"
)

const (
	daemonDownMessage    = "the local daemon is not running"
	daemonConnectMessage = "could not connect to the local daemon"
)

// See ADR-002 and ADR-004.
const (
	daemonNotRunningMessage  = "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`"
	daemonSignInMessage      = "sign in with `sbx login`, then try again"
	daemonUpdateMessage      = "this `sbx` version does not support the operation; update Docker Sandboxes and try again"
	daemonUnavailableMessage = "the local Docker Sandboxes daemon is not available; try again shortly"
	daemonTimeoutMessage     = "the local daemon did not respond in time"
	internalMessage          = "an internal error occurred"
	notFoundMessage          = "the sandbox was not found"
	conflictMessage          = "the operation conflicts with the current state of the sandbox"
	invalidInputMessage      = "the input is not valid"
)

func mapError(err error) *domain.Error {
	if err == nil {
		return nil
	}
	var apiErr *sandbox.Error
	if errors.As(err, &apiErr) {
		return mapAPIError(apiErr)
	}
	switch {
	case isDaemonUnreachable(err):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonNotRunningMessage}
	case errors.Is(err, context.DeadlineExceeded):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonTimeoutMessage}
	default:
		return &domain.Error{Code: domain.ErrInternal, Message: internalMessage}
	}
}

func mapAPIError(apiErr *sandbox.Error) *domain.Error {
	switch {
	case errors.Is(apiErr, sandbox.ErrNotFound):
		return &domain.Error{Code: domain.ErrNotFound, Message: messageOr(apiErr.Message, notFoundMessage)}
	case errors.Is(apiErr, sandbox.ErrConflict),
		errors.Is(apiErr, sandbox.ErrAlreadyExists),
		errors.Is(apiErr, sandbox.ErrFailedPrecondition),
		errors.Is(apiErr, sandbox.ErrGone),
		errors.Is(apiErr, sandbox.ErrResourceExhausted):
		return &domain.Error{Code: domain.ErrConflict, Message: messageOr(apiErr.Message, conflictMessage)}
	case errors.Is(apiErr, sandbox.ErrInvalidArgument),
		errors.Is(apiErr, sandbox.ErrOutOfRange),
		errors.Is(apiErr, sandbox.ErrRequestTooLarge),
		errors.Is(apiErr, sandbox.ErrUnsupportedMediaType):
		return &domain.Error{Code: domain.ErrInvalidInput, Message: messageOr(apiErr.Message, invalidInputMessage)}
	case errors.Is(apiErr, sandbox.ErrUnauthenticated),
		errors.Is(apiErr, sandbox.ErrPermissionDenied):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonSignInMessage}
	case errors.Is(apiErr, sandbox.ErrUnsupported),
		errors.Is(apiErr, sandbox.ErrUnimplemented):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonUpdateMessage}
	case errors.Is(apiErr, sandbox.ErrUnavailable):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonUnavailableMessage}
	case errors.Is(apiErr, sandbox.ErrDeadlineExceeded):
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: daemonTimeoutMessage}
	default:
		return &domain.Error{Code: domain.ErrInternal, Message: internalMessage}
	}
}

func messageOr(apiMessage, fallback string) string {
	if apiMessage != "" {
		return apiMessage
	}
	return fallback
}

func isDaemonUnreachable(err error) bool {
	if errors.Is(err, errDaemonUnreachable) {
		return true
	}
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true
	}
	message := err.Error()
	return strings.Contains(message, daemonDownMessage) ||
		strings.Contains(message, daemonConnectMessage)
}
