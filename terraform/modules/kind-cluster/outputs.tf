output "kubeconfig_path" {
  description = "Path to the generated kubeconfig file"
  value       = kind_cluster.dev_platform.kubeconfig_path
}

output "cluster_name" {
  description = "Name of the Kind cluster"
  value       = kind_cluster.dev_platform.name
}

output "endpoint" {
  description = "Kubernetes API server endpoint"
  value       = kind_cluster.dev_platform.endpoint
}
