terraform {
  required_version = ">= 1.5"

  required_providers {
    kind = {
      source  = "tehcyx/kind"
      version = "~> 0.2"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.12"
    }
  }
}

provider "kind" {}

module "kind_cluster" {
  source = "./modules/kind-cluster"

  cluster_name    = var.cluster_name
  node_count      = var.node_count
  install_ingress = var.install_ingress
}
