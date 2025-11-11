terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.23"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.11"
    }
  }
}

# Create namespace for portal
resource "kubernetes_namespace" "portal" {
  metadata {
    name = var.namespace
    labels = {
      name        = var.namespace
      environment = var.environment
    }
  }
}

# Create Git credentials secret
resource "kubernetes_secret" "git_credentials" {
  metadata {
    name      = "git-credentials"
    namespace = kubernetes_namespace.portal.metadata[0].name
  }

  data = {
    token = var.git_token
  }

  type = "Opaque"
}

# Deploy IDP Portal via Helm
resource "helm_release" "portal" {
  name      = "idp-portal"
  chart     = "${path.module}/../../../helm/charts/portal"
  namespace = kubernetes_namespace.portal.metadata[0].name

  set {
    name  = "portal.ingress.hosts[0].host"
    value = var.portal_domain
  }

  set {
    name  = "portal.ingress.tls[0].hosts[0]"
    value = var.portal_domain
  }

  set {
    name  = "portal.image.repository"
    value = var.portal_image
  }

  set {
    name  = "portal.image.tag"
    value = var.portal_image_tag
  }

  set {
    name  = "deploymentController.image.repository"
    value = var.controller_image
  }

  set {
    name  = "deploymentController.image.tag"
    value = var.controller_image_tag
  }

  set {
    name  = "deploymentController.env[0].value"
    value = var.gitops_repo_url
  }

  set {
    name  = "deploymentController.env[4].value"
    value = var.argocd_url
  }

  set {
    name  = "deploymentController.env[6].value"
    value = var.cluster_domain
  }

  depends_on = [kubernetes_secret.git_credentials]
}

