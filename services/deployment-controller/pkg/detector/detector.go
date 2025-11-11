package detector

import (
	"fmt"
	"os"
	"path/filepath"
)

type Framework struct {
	Name           string
	Port           int
	BuildCommand   string
	StartCommand   string
	HealthCheckPath string
}

func DetectFramework(repoPath string) (*Framework, error) {
	// Node.js
	if fileExists(filepath.Join(repoPath, "package.json")) {
		return &Framework{
			Name:           "nodejs",
			Port:           3000,
			BuildCommand:   "npm install && npm run build",
			StartCommand:   "npm start",
			HealthCheckPath: "/",
		}, nil
	}

	// Go
	if fileExists(filepath.Join(repoPath, "go.mod")) {
		return &Framework{
			Name:           "golang",
			Port:           8080,
			BuildCommand:   "go build -o app",
			StartCommand:   "./app",
			HealthCheckPath: "/health",
		}, nil
	}

	// Python
	if fileExists(filepath.Join(repoPath, "requirements.txt")) {
		return &Framework{
			Name:           "python",
			Port:           8000,
			BuildCommand:   "pip install -r requirements.txt",
			StartCommand:   "python main.py",
			HealthCheckPath: "/",
		}, nil
	}

	// Dockerfile exists (custom)
	if fileExists(filepath.Join(repoPath, "Dockerfile")) {
		return &Framework{
			Name:           "docker",
			Port:           8080,
			BuildCommand:   "",
			StartCommand:   "",
			HealthCheckPath: "/",
		}, nil
	}

	return nil, fmt.Errorf("unable to detect framework")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

