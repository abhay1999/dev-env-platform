output "kubeconfig_path" {
  description = "Path to the kubeconfig for the Kind cluster"
  value       = module.kind_cluster.kubeconfig_path
}

output "cluster_name" {
  description = "Name of the provisioned cluster"
  value       = module.kind_cluster.cluster_name
}

output "cluster_endpoint" {
  description = "Kubernetes API server endpoint"
  value       = module.kind_cluster.endpoint
}
