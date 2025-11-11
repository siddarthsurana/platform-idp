package generator

import (
	"fmt"
	"strings"

	"github.com/your-org/idp/deployment-controller/pkg/detector"
	"gopkg.in/yaml.v3"
)

type ManifestConfig struct {
	AppName      string
	Environment  string
	GitURL       string
	Branch       string
	Framework    *detector.Framework
	Domain       string
	IngressClass string
}

func GenerateManifests(cfg ManifestConfig) (map[string]string, error) {
	namespace := fmt.Sprintf("%s-%s", cfg.AppName, cfg.Environment)
	
	manifests := make(map[string]string)

	// Namespace
	manifests["namespace.yaml"] = generateNamespace(namespace)

	// Deployment
	manifests["deployment.yaml"] = generateDeployment(cfg, namespace)

	// Service
	manifests["service.yaml"] = generateService(cfg, namespace)

	// Ingress
	manifests["ingress.yaml"] = generateIngress(cfg, namespace)

	return manifests, nil
}

func generateNamespace(name string) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %s
`, name)
}

func generateDeployment(cfg ManifestConfig, namespace string) string {
	imageName := fmt.Sprintf("ghcr.io/%s:latest", strings.TrimPrefix(cfg.GitURL, "https://github.com/"))
	
	return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  namespace: %s
  labels:
    app: %s
    environment: %s
spec:
  replicas: 2
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
        environment: %s
    spec:
      containers:
      - name: app
        image: %s
        ports:
        - containerPort: %d
        env:
        - name: PORT
          value: "%d"
        - name: ENVIRONMENT
          value: %s
        livenessProbe:
          httpGet:
            path: %s
            port: %d
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: %s
            port: %d
          initialDelaySeconds: 10
          periodSeconds: 5
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
`,
		cfg.AppName,
		namespace,
		cfg.AppName,
		cfg.Environment,
		cfg.AppName,
		cfg.AppName,
		cfg.Environment,
		imageName,
		cfg.Framework.Port,
		cfg.Framework.Port,
		cfg.Environment,
		cfg.Framework.HealthCheckPath,
		cfg.Framework.Port,
		cfg.Framework.HealthCheckPath,
		cfg.Framework.Port,
	)
}

func generateService(cfg ManifestConfig, namespace string) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: %s
  namespace: %s
  labels:
    app: %s
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: %d
    protocol: TCP
    name: http
  selector:
    app: %s
`,
		cfg.AppName,
		namespace,
		cfg.AppName,
		cfg.Framework.Port,
		cfg.AppName,
	)
}

func generateIngress(cfg ManifestConfig, namespace string) string {
	host := fmt.Sprintf("%s-%s.%s", cfg.AppName, cfg.Environment, cfg.Domain)
	
	return fmt.Sprintf(`apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: %s
  namespace: %s
  annotations:
    kubernetes.io/ingress.class: %s
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - %s
    secretName: %s-tls
  rules:
  - host: %s
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: %s
            port:
              number: 80
`,
		cfg.AppName,
		namespace,
		cfg.IngressClass,
		host,
		cfg.AppName,
		host,
		cfg.AppName,
	)
}

type ArgoCDConfig struct {
	AppName     string
	Environment string
	RepoURL     string
	Path        string
	Namespace   string
}

func GenerateArgoCDApplication(cfg ArgoCDConfig) (string, error) {
	app := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Application",
		"metadata": map[string]interface{}{
			"name":      fmt.Sprintf("%s-%s", cfg.AppName, cfg.Environment),
			"namespace": "argocd",
		},
		"spec": map[string]interface{}{
			"project": "default",
			"source": map[string]interface{}{
				"repoURL":        cfg.RepoURL,
				"targetRevision": "HEAD",
				"path":           cfg.Path,
			},
			"destination": map[string]interface{}{
				"server":    "https://kubernetes.default.svc",
				"namespace": cfg.Namespace,
			},
			"syncPolicy": map[string]interface{}{
				"automated": map[string]interface{}{
					"prune":    true,
					"selfHeal": true,
				},
				"syncOptions": []string{
					"CreateNamespace=true",
				},
			},
		},
	}

	yamlBytes, err := yaml.Marshal(app)
	if err != nil {
		return "", err
	}

	return string(yamlBytes), nil
}

