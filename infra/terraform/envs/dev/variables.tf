variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-west-2"
}

variable "eks_cluster_name" {
  description = "EKS cluster name"
  type        = string
}

variable "argocd_domain" {
  description = "ArgoCD domain"
  type        = string
  default     = "argocd-dev.example.com"
}

variable "portal_domain" {
  description = "Portal domain"
  type        = string
  default     = "portal-dev.example.com"
}

variable "cluster_domain" {
  description = "Base cluster domain for applications"
  type        = string
  default     = "dev.example.com"
}

variable "argocd_admin_password_bcrypt" {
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

variable "portal_image" {
  description = "Portal Docker image"
  type        = string
  default     = "your-registry/idp-portal"
}

variable "controller_image" {
  description = "Deployment Controller Docker image"
  type        = string
  default     = "your-registry/deployment-controller"
}

