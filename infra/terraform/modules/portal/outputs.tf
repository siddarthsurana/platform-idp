output "namespace" {
  description = "Portal namespace"
  value       = kubernetes_namespace.portal.metadata[0].name
}

output "portal_url" {
  description = "Portal URL"
  value       = "https://${var.portal_domain}"
}

