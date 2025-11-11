package gitops

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/your-org/idp/deployment-controller/pkg/config"
)

func CloneRepo(url, branch, dest, token string) (*git.Repository, error) {
	auth := &http.BasicAuth{
		Username: "git",
		Password: token,
	}

	repo, err := git.PlainClone(dest, false, &git.CloneOptions{
		URL:           url,
		Auth:          auth,
		ReferenceName: fmt.Sprintf("refs/heads/%s", branch),
		SingleBranch:  true,
		Depth:         1,
	})

	return repo, err
}

func PushToGitOpsRepo(cfg *config.Config, path string, manifests map[string]string, existingRepo *git.Repository) error {
	// Clone or use existing GitOps repo
	gitOpsDir := filepath.Join(cfg.DataDir, "gitops")
	
	var repo *git.Repository
	var err error
	
	if existingRepo != nil {
		repo = existingRepo
	} else {
		// Clean up if exists
		os.RemoveAll(gitOpsDir)
		
		auth := &http.BasicAuth{
			Username: "git",
			Password: cfg.GitToken,
		}

		repo, err = git.PlainClone(gitOpsDir, false, &git.CloneOptions{
			URL:  cfg.GitOpsRepoURL,
			Auth: auth,
		})
		if err != nil {
			return fmt.Errorf("failed to clone GitOps repo: %w", err)
		}
	}

	// Create directory structure
	manifestsDir := filepath.Join(gitOpsDir, path)
	if err := os.MkdirAll(manifestsDir, 0755); err != nil {
		return fmt.Errorf("failed to create manifests directory: %w", err)
	}

	// Write manifests
	for filename, content := range manifests {
		filePath := filepath.Join(manifestsDir, filename)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write manifest %s: %w", filename, err)
		}
	}

	// Git add
	worktree, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	if _, err := worktree.Add(path); err != nil {
		return fmt.Errorf("failed to add files: %w", err)
	}

	// Commit
	commitMsg := fmt.Sprintf("Deploy application to %s", path)
	_, err = worktree.Commit(commitMsg, &git.CommitOptions{
		Author: &object.Signature{
			Name:  cfg.GitUserName,
			Email: cfg.GitUserEmail,
			When:  time.Now(),
		},
	})
	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	// Push
	auth := &http.BasicAuth{
		Username: "git",
		Password: cfg.GitToken,
	}

	err = repo.Push(&git.PushOptions{
		Auth: auth,
	})
	if err != nil {
		return fmt.Errorf("failed to push: %w", err)
	}

	return nil
}

