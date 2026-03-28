package models

import "time"

// EnvironmentStatus represents the lifecycle phase of a dev environment.
type EnvironmentStatus string

const (
	StatusProvisioning EnvironmentStatus = "Provisioning"
	StatusReady        EnvironmentStatus = "Ready"
	StatusError        EnvironmentStatus = "Error"
	StatusTerminating  EnvironmentStatus = "Terminating"
)

// Environment holds the full state of a provisioned dev environment.
type Environment struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Template  string            `json:"template"`
	Username  string            `json:"username"`
	Status    EnvironmentStatus `json:"status"`
	URL       string            `json:"url"`
	CreatedAt time.Time         `json:"createdAt"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

// ServiceStatus holds per-service readiness inside an environment.
type ServiceStatus struct {
	Name    string `json:"name"`
	Phase   string `json:"phase"`
	Ready   bool   `json:"ready"`
	Message string `json:"message,omitempty"`
}

// EnvironmentStatusResponse is the API response for GET /status.
type EnvironmentStatusResponse struct {
	Phase     EnvironmentStatus `json:"phase"`
	Services  []ServiceStatus   `json:"services"`
	URL       string            `json:"url,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

// CreateEnvRequest is the payload for POST /api/v1/environments.
type CreateEnvRequest struct {
	Template string `json:"template"`
	Username string `json:"username"`
	TTL      string `json:"ttl"` // e.g. "30m", "1h"
}

// CreateEnvResponse is returned on successful environment creation.
type CreateEnvResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	URL       string `json:"url"`
}
