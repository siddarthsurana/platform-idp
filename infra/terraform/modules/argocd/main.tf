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

# Create ArgoCD namespace
resource "kubernetes_namespace" "argocd" {
  metadata {
    name = var.namespace
    labels = {
      name        = var.namespace
      environment = var.environment
    }
  }
}

# Deploy ArgoCD via Helm
resource "helm_release" "argocd" {
  name       = "argocd"
  repository = "https://argoproj.github.io/argo-helm"
  chart      = "argo-cd"
  version    = var.argocd_version
  namespace  = kubernetes_namespace.argocd.metadata[0].name

  values = [
    file("${path.module}/../../../helm/charts/argocd/values.yaml"),
    var.environment == "prod" ? file("${path.module}/../../../helm/charts/argocd/values-prod.yaml") : file("${path.module}/../../../helm/charts/argocd/values-dev.yaml")
  ]

  set {
    name  = "global.domain"
    value = var.argocd_domain
  }

  set {
    name  = "server.ingress.hosts[0]"
    value = var.argocd_domain
  }

  set {
    name  = "server.ingress.tls[0].hosts[0]"
    value = var.argocd_domain
  }

  set_sensitive {
    name  = "configs.secret.argocdServerAdminPassword"
    value = var.admin_password_bcrypt
  }

  depends_on = [kubernetes_namespace.argocd]
}

# Create secret for Git repository access
resource "kubernetes_secret" "git_credentials" {
  metadata {
    name      = "git-credentials"
    namespace = kubernetes_namespace.argocd.metadata[0].name
  }

  data = {
    token = var.git_token
  }

  type = "Opaque"
}

# Deploy root ArgoCD Application (App of Apps pattern)
resource "kubernetes_manifest" "root_app" {
  count = var.enable_app_of_apps ? 1 : 0

  manifest = {
    apiVersion = "argoproj.io/v1alpha1"
    kind       = "Application"
    metadata = {
      name      = "root"
      namespace = kubernetes_namespace.argocd.metadata[0].name
      finalizers = [
        "resources-finalizer.argocd.argoproj.io"
      ]
    }
    spec = {
      project = "default"
      source = {
        repoURL        = var.gitops_repo_url
        targetRevision = "HEAD"
        path           = "argocd-apps"
      }
      destination = {
        server    = "https://kubernetes.default.svc"
        namespace = kubernetes_namespace.argocd.metadata[0].name
      }
      syncPolicy = {
        automated = {
          prune    = true
          selfHeal = true
        }
        syncOptions = [
          "CreateNamespace=true"
        ]
      }
    }
  }

  depends_on = [helm_release.argocd]
}

