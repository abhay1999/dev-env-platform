package k8s

import (
	"bytes"
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/yaml"
)

// ApplyPVC creates or updates a PersistentVolumeClaim in the given namespace.
func (c *Client) ApplyPVC(ctx context.Context, namespace string, manifest []byte) error {
	var pvc corev1.PersistentVolumeClaim
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&pvc); err != nil {
		return fmt.Errorf("failed to decode pvc: %w", err)
	}
	pvc.Namespace = namespace

	_, err := c.Clientset.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, &pvc, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			return nil // PVCs are immutable after creation; skip update
		}
		return fmt.Errorf("failed to apply pvc %q: %w", pvc.Name, err)
	}
	return nil
}

// ApplyDeployment creates or updates a Deployment in the given namespace.
func (c *Client) ApplyDeployment(ctx context.Context, namespace string, manifest []byte) error {
	var deploy appsv1.Deployment
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&deploy); err != nil {
		return fmt.Errorf("failed to decode deployment: %w", err)
	}
	deploy.Namespace = namespace

	_, err := c.Clientset.AppsV1().Deployments(namespace).Create(ctx, &deploy, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			_, err = c.Clientset.AppsV1().Deployments(namespace).Update(ctx, &deploy, metav1.UpdateOptions{})
		}
	}
	if err != nil {
		return fmt.Errorf("failed to apply deployment %q: %w", deploy.Name, err)
	}
	return nil
}

// ApplyService creates or updates a Service in the given namespace.
func (c *Client) ApplyService(ctx context.Context, namespace string, manifest []byte) error {
	var svc corev1.Service
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&svc); err != nil {
		return fmt.Errorf("failed to decode service: %w", err)
	}
	svc.Namespace = namespace

	existing, err := c.Clientset.CoreV1().Services(namespace).Get(ctx, svc.Name, metav1.GetOptions{})
	if err != nil {
		if errors.IsNotFound(err) {
			_, err = c.Clientset.CoreV1().Services(namespace).Create(ctx, &svc, metav1.CreateOptions{})
		}
	} else {
		svc.ResourceVersion = existing.ResourceVersion
		svc.Spec.ClusterIP = existing.Spec.ClusterIP
		_, err = c.Clientset.CoreV1().Services(namespace).Update(ctx, &svc, metav1.UpdateOptions{})
	}
	if err != nil {
		return fmt.Errorf("failed to apply service %q: %w", svc.Name, err)
	}
	return nil
}

// ApplyConfigMap creates or updates a ConfigMap in the given namespace.
func (c *Client) ApplyConfigMap(ctx context.Context, namespace string, manifest []byte) error {
	var cm corev1.ConfigMap
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&cm); err != nil {
		return fmt.Errorf("failed to decode configmap: %w", err)
	}
	cm.Namespace = namespace

	_, err := c.Clientset.CoreV1().ConfigMaps(namespace).Create(ctx, &cm, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			_, err = c.Clientset.CoreV1().ConfigMaps(namespace).Update(ctx, &cm, metav1.UpdateOptions{})
		}
	}
	if err != nil {
		return fmt.Errorf("failed to apply configmap %q: %w", cm.Name, err)
	}
	return nil
}

// ApplyResourceQuota creates or updates a ResourceQuota in the given namespace.
func (c *Client) ApplyResourceQuota(ctx context.Context, namespace string, manifest []byte) error {
	var rq corev1.ResourceQuota
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&rq); err != nil {
		return fmt.Errorf("failed to decode resourcequota: %w", err)
	}
	rq.Namespace = namespace

	_, err := c.Clientset.CoreV1().ResourceQuotas(namespace).Create(ctx, &rq, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			_, err = c.Clientset.CoreV1().ResourceQuotas(namespace).Update(ctx, &rq, metav1.UpdateOptions{})
		}
	}
	if err != nil {
		return fmt.Errorf("failed to apply resourcequota: %w", err)
	}
	return nil
}

// ApplyIngress creates or updates an Ingress in the given namespace.
func (c *Client) ApplyIngress(ctx context.Context, namespace string, manifest []byte) error {
	var ing networkingv1.Ingress
	if err := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096).Decode(&ing); err != nil {
		return fmt.Errorf("failed to decode ingress: %w", err)
	}
	ing.Namespace = namespace

	_, err := c.Clientset.NetworkingV1().Ingresses(namespace).Create(ctx, &ing, metav1.CreateOptions{})
	if err != nil {
		if errors.IsAlreadyExists(err) {
			_, err = c.Clientset.NetworkingV1().Ingresses(namespace).Update(ctx, &ing, metav1.UpdateOptions{})
		}
	}
	if err != nil {
		return fmt.Errorf("failed to apply ingress %q: %w", ing.Name, err)
	}
	return nil
}
