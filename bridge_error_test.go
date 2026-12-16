package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

func TestBridgeError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantCode    string
		wantMessage string
	}{
		{
			name:        "domain error",
			err:         &domain.Error{Code: domain.ErrConflict, Message: "name in use"},
			wantCode:    "conflict",
			wantMessage: "name in use",
		},
		{
			name:        "wrapped domain error",
			err:         fmt.Errorf("starting sandbox: %w", &domain.Error{Code: domain.ErrDaemonUnavailable, Message: "the local daemon is not running"}),
			wantCode:    "daemon_unavailable",
			wantMessage: "the local daemon is not running",
		},
		{
			name:        "plain error is sanitized",
			err:         errors.New("dial unix /root/.local/state/sandboxes/sandboxd.sock: connect: no such file or directory"),
			wantCode:    "internal",
			wantMessage: "an internal error occurred",
		},
		{
			name:        "wrapped plain error is sanitized",
			err:         fmt.Errorf("listing sandboxes: %w", errors.New("request id 4ce1624464aef889bd6adf6d3ccec518 leaked")),
			wantCode:    "internal",
			wantMessage: "an internal error occurred",
		},
		{
			name:        "nil error stays sanitized",
			wantCode:    "internal",
			wantMessage: "an internal error occurred",
		},
		{
			name:        "json-hostile message survives the round trip",
			err:         &domain.Error{Code: domain.ErrInvalidInput, Message: "a \"name\" & a\nnewline <tag>"},
			wantCode:    "invalid_input",
			wantMessage: "a \"name\" & a\nnewline <tag>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, ok := bridgeError(tt.err).(string)
			if !ok {
				t.Fatalf("bridgeError returned %T, want a string", bridgeError(tt.err))
			}
			if encoded == "" {
				t.Fatal("bridgeError returned an empty string: the wails runtime settles promises through `if (message.error)`, so a failed call would resolve as a success")
			}
			var payload bridgeErrorPayload
			if err := json.Unmarshal([]byte(encoded), &payload); err != nil {
				t.Fatalf("bridgeError returned %q, which is not valid JSON: %v", encoded, err)
			}
			if payload.Code != tt.wantCode {
				t.Errorf("code = %q, want %q (encoded %q)", payload.Code, tt.wantCode, encoded)
			}
			if payload.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q (encoded %q)", payload.Message, tt.wantMessage, encoded)
			}
		})
	}
}

func TestBridgeErrorWireStringIsStable(t *testing.T) {
	got := bridgeError(&domain.Error{Code: domain.ErrConflict, Message: "name in use"})
	if got != `{"code":"conflict","message":"name in use"}` {
		t.Errorf("wire string = %v, want the canonical JSON encoding of the payload", got)
	}
}

func TestInternalBridgeErrorFallbackMatchesThePayload(t *testing.T) {
	encoded, err := json.Marshal(bridgeErrorPayload{Code: string(domain.ErrInternal), Message: internalBridgeErrorMessage})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(encoded) != internalBridgeErrorJSON {
		t.Errorf("internal fallback %q does not match the marshalled internal payload %q", internalBridgeErrorJSON, encoded)
	}
}
