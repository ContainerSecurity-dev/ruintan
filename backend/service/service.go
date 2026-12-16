package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/ContainerSecurity-dev/ruintan/backend/provider"
)

const maxDisplayNameLength = 100

type Service struct {
	provider provider.Provider
}

func New(p provider.Provider) *Service {
	return &Service{provider: p}
}

type ProviderInfo struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Message   string `json:"message"`
}

func (s *Service) ProviderInfo(ctx context.Context) ProviderInfo {
	info := ProviderInfo{Name: s.provider.Name()}
	if _, err := s.provider.List(ctx, domain.ListFilter{}); err != nil {
		info.Message = messageOf(err)
		return info
	}
	info.Available = true
	return info
}

func (s *Service) List(ctx context.Context, filter domain.ListFilter) ([]domain.Sandbox, error) {
	if filter.Status != "" && !isValidStatus(filter.Status) {
		return nil, invalidInputf("unknown sandbox status %q", filter.Status)
	}
	return s.provider.List(ctx, filter)
}

func (s *Service) Get(ctx context.Context, id string) (domain.Sandbox, error) {
	if err := validateID(id); err != nil {
		return domain.Sandbox{}, err
	}
	return s.provider.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, spec domain.CreateSpec) (domain.Sandbox, error) {
	name := strings.TrimSpace(spec.DisplayName)
	if name == "" {
		return domain.Sandbox{}, invalidInputf("a display name is required")
	}
	if utf8.RuneCountInString(spec.DisplayName) > maxDisplayNameLength {
		return domain.Sandbox{}, invalidInputf("the display name is longer than %d characters", maxDisplayNameLength)
	}
	return s.provider.Create(ctx, spec)
}

func (s *Service) Start(ctx context.Context, id string) (domain.Sandbox, error) {
	if err := validateID(id); err != nil {
		return domain.Sandbox{}, err
	}
	return s.provider.Start(ctx, id)
}

func (s *Service) Stop(ctx context.Context, id string) (domain.Sandbox, error) {
	if err := validateID(id); err != nil {
		return domain.Sandbox{}, err
	}
	return s.provider.Stop(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	return s.provider.Delete(ctx, id)
}

func isValidStatus(status domain.SandboxStatus) bool {
	switch status {
	case domain.StatusCreating,
		domain.StatusStarting,
		domain.StatusRunning,
		domain.StatusDegraded,
		domain.StatusStopping,
		domain.StatusStopped,
		domain.StatusDeleting,
		domain.StatusFailed,
		domain.StatusUnknown:
		return true
	}
	return false
}

func validateID(id string) error {
	if strings.TrimSpace(id) == "" {
		return invalidInputf("a sandbox id is required")
	}
	return nil
}

func invalidInputf(format string, args ...any) error {
	return &domain.Error{Code: domain.ErrInvalidInput, Message: fmt.Sprintf(format, args...)}
}

func messageOf(err error) string {
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		return domainErr.Message
	}
	return err.Error()
}
