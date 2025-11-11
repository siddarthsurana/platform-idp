variable "namespace" {
  description = "Kubernetes namespace for ArgoCD"
  type        = string
  default     = "argocd"
}

variable "environment" {
  description = "Environment name (dev, staging, prod)"
  type        = string
}

variable "argocd_version" {
  description = "ArgoCD Helm chart version"
  type        = string
  default     = "5.51.0"
}

variable "argocd_domain" {
  description = "Domain for ArgoCD UI"
  type        = string
}

variable "admin_password_bcrypt" {
  description = "Bcrypt hash of ArgoCD admin password"
  type        = string
  sensitive   = true
}

variable "git_token" {
  description = "Git token for repository access"
  type        = string
  sensitive   = true
}

variable "gitops_repo_url" {
  description = "GitOps repository URL"
  type        = string
}

variable "enable_app_of_apps" {
  description = "Enable App of Apps pattern with root application"
  type        = bool
  default     = true
}

