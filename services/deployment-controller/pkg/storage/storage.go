package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Deployment struct {
	ID          string    `json:"id"`
	AppName     string    `json:"appName"`
	Environment string    `json:"environment"`
	GitURL      string    `json:"gitUrl"`
	Branch      string    `json:"branch"`
	Framework   string    `json:"framework"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

func SaveDeployment(dataDir string, deployment Deployment) error {
	deploymentsDir := filepath.Join(dataDir, "deployments")
	if err := os.MkdirAll(deploymentsDir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(deploymentsDir, fmt.Sprintf("%s.json", deployment.ID))
	data, err := json.MarshalIndent(deployment, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func GetDeployment(dataDir, id string) (*Deployment, error) {
	filePath := filepath.Join(dataDir, "deployments", fmt.Sprintf("%s.json", id))
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var deployment Deployment
	if err := json.Unmarshal(data, &deployment); err != nil {
		return nil, err
	}

	return &deployment, nil
}

func ListDeployments(dataDir string) ([]Deployment, error) {
	deploymentsDir := filepath.Join(dataDir, "deployments")
	
	// Create if doesn't exist
	if err := os.MkdirAll(deploymentsDir, 0755); err != nil {
		return nil, err
	}

	files, err := os.ReadDir(deploymentsDir)
	if err != nil {
		return nil, err
	}

	var deployments []Deployment
	for _, file := range files {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}

		data, err := os.ReadFile(filepath.Join(deploymentsDir, file.Name()))
		if err != nil {
			continue
		}

		var deployment Deployment
		if err := json.Unmarshal(data, &deployment); err != nil {
			continue
		}

		deployments = append(deployments, deployment)
	}

	return deployments, nil
}

