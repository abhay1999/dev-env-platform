package k8s

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
)

// GetEnvironmentStatus aggregates pod phases in a namespace into an EnvironmentStatusResponse.
func (c *Client) GetEnvironmentStatus(ctx context.Context, namespace string) (*models.EnvironmentStatusResponse, error) {
	ns, err := c.Clientset.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("namespace %q not found: %w", namespace, err)
	}

	expiresStr := ns.Annotations["devctl.io/expires"]
	var expiresAt time.Time
	if expiresStr != "" {
		expiresAt, _ = time.Parse(time.RFC3339, expiresStr)
	}

	pods, err := c.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods in %q: %w", namespace, err)
	}

	serviceStatuses := make([]models.ServiceStatus, 0, len(pods.Items))
	allReady := len(pods.Items) > 0
	hasError := false

	for _, pod := range pods.Items {
		ss := models.ServiceStatus{
			Name:  pod.Labels["app"],
			Phase: string(pod.Status.Phase),
		}

		if pod.Status.Phase == corev1.PodRunning {
			ss.Ready = isPodReady(pod)
			if !ss.Ready {
				allReady = false
			}
		} else {
			allReady = false
			if pod.Status.Phase == corev1.PodFailed {
				hasError = true
				ss.Message = "Pod failed"
			}
		}

		// Check for CrashLoopBackOff
		for _, cs := range pod.Status.ContainerStatuses {
			if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
				hasError = true
				ss.Message = "CrashLoopBackOff"
				ss.Ready = false
			}
		}

		serviceStatuses = append(serviceStatuses, ss)
	}

	phase := models.StatusProvisioning
	switch {
	case hasError:
		phase = models.StatusError
	case allReady:
		phase = models.StatusReady
	}

	url := ""
	if phase == models.StatusReady {
		url, _ = c.GetIngressURL(ctx, namespace)
	}

	return &models.EnvironmentStatusResponse{
		Phase:     phase,
		Services:  serviceStatuses,
		URL:       url,
		CreatedAt: ns.CreationTimestamp.Time,
		ExpiresAt: expiresAt,
	}, nil
}

func isPodReady(pod corev1.Pod) bool {
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}
