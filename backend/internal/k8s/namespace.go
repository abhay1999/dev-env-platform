package k8s

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CreateNamespace creates a Kubernetes namespace with devctl management labels and TTL annotation.
func (c *Client) CreateNamespace(ctx context.Context, name, username, template string, expiresAt time.Time) error {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"devctl.io/managed":  "true",
				"devctl.io/username": username,
				"devctl.io/template": template,
			},
			Annotations: map[string]string{
				"devctl.io/expires":  expiresAt.UTC().Format(time.RFC3339),
				"devctl.io/template": template,
				"devctl.io/username": username,
			},
		},
	}

	_, err := c.Clientset.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			return fmt.Errorf("namespace %q already exists — run 'devctl down' first", name)
		}
		return fmt.Errorf("failed to create namespace %q: %w", name, err)
	}
	return nil
}

// DeleteNamespace deletes a namespace and all its contents.
func (c *Client) DeleteNamespace(ctx context.Context, name string) error {
	err := c.Clientset.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		if errors.IsNotFound(err) {
			return nil // already gone
		}
		return fmt.Errorf("failed to delete namespace %q: %w", name, err)
	}
	return nil
}

// NamespaceExists returns true if the namespace exists.
func (c *Client) NamespaceExists(ctx context.Context, name string) (bool, error) {
	_, err := c.Clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if errors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ListManagedNamespaces returns all namespaces managed by devctl.
func (c *Client) ListManagedNamespaces(ctx context.Context) ([]corev1.Namespace, error) {
	list, err := c.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{
		LabelSelector: "devctl.io/managed=true",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list managed namespaces: %w", err)
	}
	return list.Items, nil
}
