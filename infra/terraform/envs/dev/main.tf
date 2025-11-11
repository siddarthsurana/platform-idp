terraform {
  required_version = ">= 1.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.23"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.11"
    }
  }

  backend "s3" {
    bucket = "your-terraform-state-bucket"
    key    = "idp/dev/terraform.tfstate"
    region = "us-west-2"
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_eks_cluster" "cluster" {
  name = var.eks_cluster_name
}

data "aws_eks_cluster_auth" "cluster" {
  name = var.eks_cluster_name
}

provider "kubernetes" {
  host                   = data.aws_eks_cluster.cluster.endpoint
  cluster_ca_certificate = base64decode(data.aws_eks_cluster.cluster.certificate_authority[0].data)
  token                  = data.aws_eks_cluster_auth.cluster.token
}

provider "helm" {
  kubernetes {
    host                   = data.aws_eks_cluster.cluster.endpoint
    cluster_ca_certificate = base64decode(data.aws_eks_cluster.cluster.certificate_authority[0].data)
    token                  = data.aws_eks_cluster_auth.cluster.token
  }
}

# Deploy ArgoCD
module "argocd" {
  source = "../../modules/argocd"

  environment            = "dev"
  argocd_domain         = var.argocd_domain
  admin_password_bcrypt = var.argocd_admin_password_bcrypt
  git_token             = var.git_token
  gitops_repo_url       = var.gitops_repo_url
  enable_app_of_apps    = true
}

# Deploy IDP Portal
module "portal" {
  source = "../../modules/portal"

  environment        = "dev"
  portal_domain      = var.portal_domain
  portal_image       = var.portal_image
  controller_image   = var.controller_image
  gitops_repo_url    = var.gitops_repo_url
  git_token          = var.git_token
  argocd_url         = module.argocd.argocd_url
  cluster_domain     = var.cluster_domain

  depends_on = [module.argocd]
}

