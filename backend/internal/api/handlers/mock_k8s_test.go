package handlers

import (
	"context"
	"time"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
)

// mockK8s is a test double for K8sBackend.
type mockK8s struct {
	createNSErr   error
	deleteNSErr   error
	statusResp    *models.EnvironmentStatusResponse
	statusErr     error
	applyErr      error
}

func (m *mockK8s) CreateNamespace(_ context.Context, _, _, _ string, _ time.Time) error {
	return m.createNSErr
}

func (m *mockK8s) DeleteNamespace(_ context.Context, _ string) error {
	return m.deleteNSErr
}

func (m *mockK8s) GetEnvironmentStatus(_ context.Context, _ string) (*models.EnvironmentStatusResponse, error) {
	return m.statusResp, m.statusErr
}

func (m *mockK8s) ApplyResourceQuota(_ context.Context, _ string, _ []byte) error { return m.applyErr }
func (m *mockK8s) ApplyConfigMap(_ context.Context, _ string, _ []byte) error     { return m.applyErr }
func (m *mockK8s) ApplyService(_ context.Context, _ string, _ []byte) error       { return m.applyErr }
func (m *mockK8s) ApplyDeployment(_ context.Context, _ string, _ []byte) error    { return m.applyErr }
func (m *mockK8s) ApplyIngress(_ context.Context, _ string, _ []byte) error       { return m.applyErr }
func (m *mockK8s) ApplyPVC(_ context.Context, _ string, _ []byte) error           { return m.applyErr }
