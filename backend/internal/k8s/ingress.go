package k8s

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetIngressURL returns the first host from any Ingress in the namespace.
func (c *Client) GetIngressURL(ctx context.Context, namespace string) (string, error) {
	ingresses, err := c.Clientset.NetworkingV1().Ingresses(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list ingresses in %q: %w", namespace, err)
	}

	for _, ing := range ingresses.Items {
		if len(ing.Spec.Rules) > 0 && ing.Spec.Rules[0].Host != "" {
			return "http://" + ing.Spec.Rules[0].Host, nil
		}
	}
	return "", nil
}
