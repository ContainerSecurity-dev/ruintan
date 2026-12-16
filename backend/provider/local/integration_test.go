//go:build integration

package local

import (
	"context"
	"testing"
	"time"

	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
)

func knownStatuses() map[domain.SandboxStatus]bool {
	return map[domain.SandboxStatus]bool{
		domain.StatusCreating: true,
		domain.StatusStarting: true,
		domain.StatusRunning:  true,
		domain.StatusDegraded: true,
		domain.StatusStopping: true,
		domain.StatusStopped:  true,
		domain.StatusDeleting: true,
		domain.StatusFailed:   true,
		domain.StatusUnknown:  true,
	}
}

func TestLocalDaemonList(t *testing.T) {
	provider := New()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sandboxes, err := provider.List(ctx, domain.ListFilter{})
	if err != nil {
		t.Skipf("no local Docker Sandboxes daemon reachable: %v", err)
	}

	statuses := knownStatuses()
	for _, sbx := range sandboxes {
		if sbx.ID == "" {
			t.Errorf("sandbox %+v has an empty id", sbx)
		}
		if !statuses[sbx.Status] {
			t.Errorf("sandbox %s has status %q outside the domain set", sbx.ID, sbx.Status)
		}
		if sbx.Provider != "local" {
			t.Errorf("sandbox %s has provider %q, want %q", sbx.ID, sbx.Provider, "local")
		}
	}
}

func TestLocalDaemonGetMissing(t *testing.T) {
	provider := New()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := provider.List(ctx, domain.ListFilter{}); err != nil {
		t.Skipf("no local Docker Sandboxes daemon reachable: %v", err)
	}

	_, err := provider.Get(ctx, "ruintan-does-not-exist")
	domainErr := domainErrorOf(t, err)
	if domainErr.Code != domain.ErrNotFound {
		t.Errorf("Get of a missing sandbox = %q, want %q", domainErr.Code, domain.ErrNotFound)
	}
}
