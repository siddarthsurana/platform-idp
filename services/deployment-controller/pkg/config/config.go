package config

import (
	"os"
)

type Config struct {
	// Git configuration
	GitOpsRepoURL   string
	GitOpsRepoBranch string
	GitToken        string
	GitUserName     string
	GitUserEmail    string

	// ArgoCD configuration
	ArgoCDURL       string
	ArgoCDNamespace string

	// Cluster configuration
	ClusterDomain   string
	IngressClass    string

	// Storage
	DataDir         string
}

func LoadConfig() *Config {
	return &Config{
		GitOpsRepoURL:    getEnv("GITOPS_REPO_URL", ""),
		GitOpsRepoBranch: getEnv("GITOPS_REPO_BRANCH", "main"),
		GitToken:         getEnv("GIT_TOKEN", ""),
		GitUserName:      getEnv("GIT_USER_NAME", "IDP Bot"),
		GitUserEmail:     getEnv("GIT_USER_EMAIL", "idp-bot@example.com"),
		ArgoCDURL:        getEnv("ARGOCD_URL", "https://argocd.example.com"),
		ArgoCDNamespace:  getEnv("ARGOCD_NAMESPACE", "argocd"),
		ClusterDomain:    getEnv("CLUSTER_DOMAIN", "example.com"),
		IngressClass:     getEnv("INGRESS_CLASS", "nginx"),
		DataDir:          getEnv("DATA_DIR", "/tmp/deployments"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

