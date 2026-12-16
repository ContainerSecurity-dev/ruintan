package main

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

func TestBridgeError(t *testing.T) {
	internalPayload := bridgeErrorPayload{Code: string(domain.ErrInternal), Message: "an internal error occurred"}

	tests := []struct {
		name string
		err  error
		want bridgeErrorPayload
	}{
		{
			name: "domain error",
			err:  &domain.Error{Code: domain.ErrConflict, Message: "name in use"},
			want: bridgeErrorPayload{Code: "conflict", Message: "name in use"},
		},
		{
			name: "wrapped domain error",
			err:  fmt.Errorf("starting sandbox: %w", &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "the local daemon is not running"}),
			want: bridgeErrorPayload{Code: "daemon_unavailable", Message: "the local daemon is not running"},
		},
		{
			name: "plain error is sanitized",
			err:  errors.New("dial unix /root/.local/state/sandboxes/sandboxd.sock: connect: no such file or directory"),
			want: internalPayload,
		},
		{
			name: "wrapped plain error is sanitized",
			err:  fmt.Errorf("listing sandboxes: %w", errors.New("request id 4ce1624464aef889bd6adf6d3ccec518 leaked")),
			want: internalPayload,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bridgeError(tt.err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("bridgeError(%v) = %+v, want %+v", tt.err, got, tt.want)
			}
		})
	}
}
