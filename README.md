# IDP Platform - GitOps Edition

A simple, powerful Internal Developer Platform that lets developers deploy applications by just providing a Git repository URL.

## ✨ Features

- **🚀 One-Click Deployment**: Paste Git URL → Get live application
- **🔍 Auto-Detection**: Automatically detects Node.js, Go, Python, and Docker apps
- **📦 GitOps**: All deployments managed through Git
- **🔄 Auto-Sync**: ArgoCD automatically deploys changes
- **🌐 HTTPS by Default**: Automatic TLS certificates
- **📊 Observability**: Built-in monitoring and logging

## 🏗️ Architecture

```
Portal UI → Deployment Controller → GitOps Repo → ArgoCD → Kubernetes
```

### Components

- **Portal UI** (`services/portal`): Simple Next.js web interface
- **Deployment Controller** (`services/deployment-controller`): Go API that generates K8s manifests
- **GitOps Repository**: Single source of truth for all deployments
- **ArgoCD**: Continuous deployment engine

## 🚀 Quick Start

### Prerequisites

- Kubernetes cluster (EKS, GKE, or any K8s)
- `kubectl`, `helm`, `terraform` installed
- Git repository for GitOps (can be empty)
- Git personal access token

### Installation

```bash
# Clone this repository
git clone https://github.com/your-org/platform-idp
cd platform-idp/SoFbC

# Run bootstrap script
cd scripts/bootstrap
chmod +x setup.sh
./setup.sh
```

The script will guide you through:
1. Configuration (domains, credentials)
2. GitOps repository setup
3. ArgoCD deployment
4. Portal deployment

### Manual Installation

See [Quick Start Guide](docs/guides/quick-start.md) for detailed manual setup instructions.

## 📖 Usage

### Deploy an Application

1. Open the Portal UI
2. Enter your Git repository URL
3. Select environment (dev/staging/prod)
4. Click "Deploy"

Your application will be live at `https://{app-name}-{env}.{cluster-domain}` in ~30 seconds.

### Supported Frameworks

- **Node.js**: Detects `package.json`
- **Go**: Detects `go.mod`
- **Python**: Detects `requirements.txt`
- **Docker**: Detects `Dockerfile`

### View Deployments

- **Portal**: `/deployments` page
- **ArgoCD**: Open ArgoCD UI to see sync status

## 📁 Repository Structure

```
SoFbC/
├── services/
│   ├── portal/                    # Next.js UI
│   └── deployment-controller/     # Go API
├── infra/
│   ├── helm/
│   │   └── charts/
│   │       ├── argocd/           # ArgoCD Helm chart
│   │       └── portal/           # Portal Helm chart
│   └── terraform/
│       ├── modules/
│       │   ├── argocd/           # ArgoCD Terraform module
│       │   └── portal/           # Portal Terraform module
│       └── envs/
│           ├── dev/              # Dev environment
│           ├── stage/            # Staging environment
│           └── prod/             # Production environment
├── scripts/
│   └── bootstrap/                # Setup scripts
└── docs/
    └── guides/                   # Documentation
```

## 🔧 Configuration

### Environment Variables

**Deployment Controller:**
```bash
GITOPS_REPO_URL=https://github.com/org/gitops-repo
GIT_TOKEN=ghp_...
ARGOCD_URL=https://argocd.example.com
CLUSTER_DOMAIN=example.com
INGRESS_CLASS=nginx
```

See [env.example](services/deployment-controller/env.example) for full list.

## 🛠️ Development

### Run Portal Locally

```bash
cd services/portal
npm install
npm run dev
# Open http://localhost:3000
```

### Run Deployment Controller Locally

```bash
cd services/deployment-controller
cp env.example .env
# Edit .env with your values
go run cmd/main.go
# API runs on http://localhost:3001
```

## 📚 Documentation

- [Quick Start Guide](docs/guides/quick-start.md)
- [Integrating Consul Terminating Gateway](docs/guides/integrating-consul-terminating-gateway.md)
- [Architecture Overview](docs/architecture/)

## 🔒 Security

- All deployments use Kubernetes NetworkPolicies
- HTTPS enforced with automatic TLS certificates
- Git credentials stored as Kubernetes secrets
- ArgoCD RBAC for access control

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## 📝 License

MIT License - see LICENSE file

## 🆘 Support

- **Issues**: [GitHub Issues](https://github.com/your-org/platform-idp/issues)
- **Docs**: [Documentation](docs/)

## 🎯 Roadmap

- [x] Basic GitOps workflow
- [x] Auto-detection for common frameworks
- [x] ArgoCD integration
- [ ] PR preview environments
- [ ] Database provisioning
- [ ] Consul service mesh integration
- [ ] Cost tracking
- [ ] Team management
- [ ] Slack notifications

## 🙏 Acknowledgments

Built with:
- [ArgoCD](https://argoproj.github.io/cd/)
- [Next.js](https://nextjs.org/)
- [Kubernetes](https://kubernetes.io/)
- [Terraform](https://www.terraform.io/)
- [Helm](https://helm.sh/)

