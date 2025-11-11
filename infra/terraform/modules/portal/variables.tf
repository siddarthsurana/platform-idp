variable "namespace" {
  description = "Kubernetes namespace for IDP Portal"
  type        = string
  default     = "idp-portal"
}

variable "environment" {
  description = "Environment name (dev, staging, prod)"
  type        = string
}

variable "portal_domain" {
  description = "Domain for Portal UI"
  type        = string
}

variable "portal_image" {
  description = "Portal Docker image"
  type        = string
}

variable "portal_image_tag" {
  description = "Portal Docker image tag"
  type        = string
  default     = "latest"
}

variable "controller_image" {
  description = "Deployment Controller Docker image"
  type        = string
}

variable "controller_image_tag" {
  description = "Deployment Controller Docker image tag"
  type        = string
  default     = "latest"
}

variable "gitops_repo_url" {
  description = "GitOps repository URL"
  type        = string
}

variable "git_token" {
  description = "Git token for repository access"
  type        = string
  sensitive   = true
}

variable "argocd_url" {
  description = "ArgoCD URL"
  type        = string
}

variable "cluster_domain" {
  description = "Cluster domain for application ingresses"
  type        = string
}

