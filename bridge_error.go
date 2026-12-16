package main

import (
	"errors"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

// See ADR-002.
type bridgeErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

const internalBridgeErrorMessage = "an internal error occurred"

func bridgeError(err error) any {
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		return bridgeErrorPayload{Code: string(domainErr.Code), Message: domainErr.Message}
	}
	return bridgeErrorPayload{Code: string(domain.ErrInternal), Message: internalBridgeErrorMessage}
}
