package local

import (
	"github.com/ContainerSecurity-dev/ruintan/backend/domain"
	"github.com/docker/sandbox-sdk/go"
)

func toSDKStatus(status domain.SandboxStatus) sandbox.SandboxStatus {
	if status == domain.StatusUnknown {
		return sandbox.SandboxStatusUnspecified
	}
	return sandbox.SandboxStatus(status)
}

func toSDKListOptions(filter domain.ListFilter) sandbox.ListSandboxesOptions {
	return sandbox.ListSandboxesOptions{Status: toSDKStatus(filter.Status)}
}

func fromSDKStatus(status sandbox.SandboxStatus) domain.SandboxStatus {
	switch status {
	case sandbox.SandboxStatusCreating:
		return domain.StatusCreating
	case sandbox.SandboxStatusStarting:
		return domain.StatusStarting
	case sandbox.SandboxStatusRunning:
		return domain.StatusRunning
	case sandbox.SandboxStatusDegraded:
		return domain.StatusDegraded
	case sandbox.SandboxStatusStopping:
		return domain.StatusStopping
	case sandbox.SandboxStatusStopped:
		return domain.StatusStopped
	case sandbox.SandboxStatusDeleting:
		return domain.StatusDeleting
	case sandbox.SandboxStatusFailed:
		return domain.StatusFailed
	default:
		return domain.StatusUnknown
	}
}

func kitNames(kits []sandbox.SandboxKit) []string {
	names := make([]string, 0, len(kits))
	for _, kit := range kits {
		name := kit.Name
		if name == "" {
			name = kit.Ref
		}
		names = append(names, name)
	}
	return names
}

func labelsOf(labels map[string]string) map[string]string {
	if labels == nil {
		return map[string]string{}
	}
	return labels
}
