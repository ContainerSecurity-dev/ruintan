package main

import (
	"encoding/json"
	"errors"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

// See ADR-002.
type bridgeErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

const (
	internalBridgeErrorMessage = "an internal error occurred"
	internalBridgeErrorJSON    = `{"code":"internal","message":"an internal error occurred"}`
)

func bridgeError(err error) any {
	payload := bridgeErrorPayload{Code: string(domain.ErrInternal), Message: internalBridgeErrorMessage}
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		payload = bridgeErrorPayload{Code: string(domainErr.Code), Message: domainErr.Message}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return internalBridgeErrorJSON
	}
	return string(encoded)
}
