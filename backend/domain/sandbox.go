package domain

import "time"

type SandboxStatus string

const (
	StatusCreating SandboxStatus = "creating"
	StatusStarting SandboxStatus = "starting"
	StatusRunning  SandboxStatus = "running"
	StatusDegraded SandboxStatus = "degraded"
	StatusStopping SandboxStatus = "stopping"
	StatusStopped  SandboxStatus = "stopped"
	StatusDeleting SandboxStatus = "deleting"
	StatusFailed   SandboxStatus = "failed"
	StatusUnknown  SandboxStatus = "unknown"
)

type Sandbox struct {
	ID          string            `json:"id"`
	DisplayName string            `json:"displayName"`
	Status      SandboxStatus     `json:"status"`
	ImageRef    string            `json:"imageRef"`
	Kits        []string          `json:"kits"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"createdAt"`
	Provider    string            `json:"provider"`
}

type CreateSpec struct {
	DisplayName string `json:"displayName"`
}

type ListFilter struct {
	Status SandboxStatus `json:"status"`
}
