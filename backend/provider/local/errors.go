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

func mapError(err error) *domain.Error {
	if err == nil {
		return nil
	}
	var apiErr *sandbox.Error
	if errors.As(err, &apiErr) {
		return mapAPIError(apiErr)
	}
	if isDaemonUnreachable(err) || errors.Is(err, context.DeadlineExceeded) {
		return &domain.Error{Code: domain.ErrDaemonUnavailable, Message: err.Error()}
	}
	return &domain.Error{Code: domain.ErrInternal, Message: err.Error()}
}

func mapAPIError(apiErr *sandbox.Error) *domain.Error {
	code := domain.ErrInternal
	switch {
	case errors.Is(apiErr, sandbox.ErrNotFound):
		code = domain.ErrNotFound
	case errors.Is(apiErr, sandbox.ErrConflict),
		errors.Is(apiErr, sandbox.ErrAlreadyExists),
		errors.Is(apiErr, sandbox.ErrFailedPrecondition),
		errors.Is(apiErr, sandbox.ErrGone),
		errors.Is(apiErr, sandbox.ErrResourceExhausted):
		code = domain.ErrConflict
	case errors.Is(apiErr, sandbox.ErrInvalidArgument),
		errors.Is(apiErr, sandbox.ErrOutOfRange):
		code = domain.ErrInvalidInput
	case errors.Is(apiErr, sandbox.ErrUnavailable),
		errors.Is(apiErr, sandbox.ErrDeadlineExceeded):
		code = domain.ErrDaemonUnavailable
	}
	message := apiErr.Message
	if message == "" {
		message = apiErr.Error()
	}
	return &domain.Error{Code: code, Message: message}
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
