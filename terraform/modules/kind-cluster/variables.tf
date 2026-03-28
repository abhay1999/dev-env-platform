variable "cluster_name" {
  description = "Name of the Kind cluster"
  type        = string
  default     = "dev-platform"
}

variable "node_count" {
  description = "Number of worker nodes"
  type        = number
  default     = 1
}

variable "install_ingress" {
  description = "Whether to install ingress-nginx via Helm"
  type        = bool
  default     = true
}
