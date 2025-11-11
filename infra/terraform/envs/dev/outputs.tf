output "argocd_url" {
  description = "ArgoCD URL"
  value       = module.argocd.argocd_url
}

output "portal_url" {
  description = "Portal URL"
  value       = module.portal.portal_url
}

output "argocd_admin_password_command" {
  description = "Command to retrieve ArgoCD admin password"
  value       = module.argocd.admin_password_command
}

output "next_steps" {
  description = "Next steps"
  value       = <<-EOT
    
    🎉 IDP Portal deployed successfully!
    
    ArgoCD UI: ${module.argocd.argocd_url}
    Portal UI: ${module.portal.portal_url}
    
    To get the ArgoCD admin password, run:
    ${module.argocd.admin_password_command}
    
    To deploy your first app:
    1. Open ${module.portal.portal_url}
    2. Paste your Git repository URL
    3. Click "Deploy"
    
    ArgoCD will automatically sync and deploy your application!
  EOT
}

