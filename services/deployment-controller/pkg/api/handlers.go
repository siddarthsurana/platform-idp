package api

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/your-org/idp/deployment-controller/pkg/config"
	"github.com/your-org/idp/deployment-controller/pkg/detector"
	"github.com/your-org/idp/deployment-controller/pkg/generator"
	"github.com/your-org/idp/deployment-controller/pkg/gitops"
	"github.com/your-org/idp/deployment-controller/pkg/storage"
)

type DeployRequest struct {
	GitURL      string `json:"gitUrl" binding:"required"`
	Branch      string `json:"branch"`
	Environment string `json:"environment" binding:"required"`
	AppName     string `json:"appName"`
}

type DeployResponse struct {
	ID         string    `json:"id"`
	AppName    string    `json:"appName"`
	Environment string   `json:"environment"`
	URL        string    `json:"url"`
	ArgoCDURL  string    `json:"argoCdUrl"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

func HandleDeploy(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DeployRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Set defaults
		if req.Branch == "" {
			req.Branch = "main"
		}

		// Extract app name from git URL if not provided
		if req.AppName == "" {
			req.AppName = extractAppName(req.GitURL)
		}

		// Sanitize app name
		req.AppName = sanitizeName(req.AppName)

		log.Printf("Deploying %s from %s (branch: %s) to %s", req.AppName, req.GitURL, req.Branch, req.Environment)

		// Clone and detect framework
		tempDir := filepath.Join(cfg.DataDir, "repos", fmt.Sprintf("%s-%d", req.AppName, time.Now().Unix()))
		
		repo, err := gitops.CloneRepo(req.GitURL, req.Branch, tempDir, cfg.GitToken)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to clone repo: %v", err)})
			return
		}

		// Detect framework
		framework, err := detector.DetectFramework(tempDir)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to detect framework: %v", err)})
			return
		}

		log.Printf("Detected framework: %s", framework.Name)

		// Generate Kubernetes manifests
		manifests, err := generator.GenerateManifests(generator.ManifestConfig{
			AppName:     req.AppName,
			Environment: req.Environment,
			GitURL:      req.GitURL,
			Branch:      req.Branch,
			Framework:   framework,
			Domain:      cfg.ClusterDomain,
			IngressClass: cfg.IngressClass,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate manifests: %v", err)})
			return
		}

		// Push to GitOps repo
		gitOpsPath := fmt.Sprintf("apps/%s/%s", req.Environment, req.AppName)
		err = gitops.PushToGitOpsRepo(cfg, gitOpsPath, manifests, repo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to push to GitOps repo: %v", err)})
			return
		}

		// Create ArgoCD application manifest
		argoCDApp, err := generator.GenerateArgoCDApplication(generator.ArgoCDConfig{
			AppName:     req.AppName,
			Environment: req.Environment,
			RepoURL:     cfg.GitOpsRepoURL,
			Path:        gitOpsPath,
			Namespace:   fmt.Sprintf("%s-%s", req.AppName, req.Environment),
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate ArgoCD app: %v", err)})
			return
		}

		// Push ArgoCD application to GitOps repo
		argoCDPath := fmt.Sprintf("argocd-apps/%s-%s.yaml", req.AppName, req.Environment)
		err = gitops.PushToGitOpsRepo(cfg, argoCDPath, map[string]string{
			"application.yaml": argoCDApp,
		}, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to push ArgoCD app: %v", err)})
			return
		}

		// Save deployment metadata
		deployment := storage.Deployment{
			ID:          fmt.Sprintf("%s-%s-%d", req.AppName, req.Environment, time.Now().Unix()),
			AppName:     req.AppName,
			Environment: req.Environment,
			GitURL:      req.GitURL,
			Branch:      req.Branch,
			Framework:   framework.Name,
			Status:      "Syncing",
			CreatedAt:   time.Now(),
		}
		storage.SaveDeployment(cfg.DataDir, deployment)

		appURL := fmt.Sprintf("https://%s-%s.%s", req.AppName, req.Environment, cfg.ClusterDomain)
		argoCDURL := fmt.Sprintf("%s/applications/%s-%s", cfg.ArgoCDURL, req.AppName, req.Environment)

		c.JSON(http.StatusOK, DeployResponse{
			ID:          deployment.ID,
			AppName:     req.AppName,
			Environment: req.Environment,
			URL:         appURL,
			ArgoCDURL:   argoCDURL,
			Status:      "Syncing",
			CreatedAt:   deployment.CreatedAt,
		})
	}
}

func HandleListDeployments(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		deployments, err := storage.ListDeployments(cfg.DataDir)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		response := make([]DeployResponse, len(deployments))
		for i, d := range deployments {
			response[i] = DeployResponse{
				ID:          d.ID,
				AppName:     d.AppName,
				Environment: d.Environment,
				URL:         fmt.Sprintf("https://%s-%s.%s", d.AppName, d.Environment, cfg.ClusterDomain),
				ArgoCDURL:   fmt.Sprintf("%s/applications/%s-%s", cfg.ArgoCDURL, d.AppName, d.Environment),
				Status:      d.Status,
				CreatedAt:   d.CreatedAt,
			}
		}

		c.JSON(http.StatusOK, response)
	}
}

func HandleGetDeployment(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		deployment, err := storage.GetDeployment(cfg.DataDir, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}

		c.JSON(http.StatusOK, DeployResponse{
			ID:          deployment.ID,
			AppName:     deployment.AppName,
			Environment: deployment.Environment,
			URL:         fmt.Sprintf("https://%s-%s.%s", deployment.AppName, deployment.Environment, cfg.ClusterDomain),
			ArgoCDURL:   fmt.Sprintf("%s/applications/%s-%s", cfg.ArgoCDURL, deployment.AppName, deployment.Environment),
			Status:      deployment.Status,
			CreatedAt:   deployment.CreatedAt,
		})
	}
}

func extractAppName(gitURL string) string {
	// Extract repo name from git URL
	parts := strings.Split(gitURL, "/")
	if len(parts) > 0 {
		repoName := parts[len(parts)-1]
		return strings.TrimSuffix(repoName, ".git")
	}
	return "app"
}

func sanitizeName(name string) string {
	// Make name DNS-safe
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ReplaceAll(name, " ", "-")
	return name
}

