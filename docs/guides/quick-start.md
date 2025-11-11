# IDP Quick Start Guide

This guide will help you set up and use the IDP Portal with GitOps and ArgoCD.

## What You're Building

A simple Internal Developer Platform where developers can:
1. Enter a Git repository URL
2. Click "Deploy"
3. Get a live application URL in minutes

**How it works:**
- Portal detects your framework (Node.js, Go, Python, etc.)
- Generates Kubernetes manifests
- Commits them to a GitOps repository
- ArgoCD automatically deploys to your cluster

## Prerequisites

- AWS EKS cluster (or any Kubernetes cluster)
- `kubectl` configured
- `helm` installed
- `terraform` installed
- Git repository for GitOps (can be empty)
- GitHub/GitLab personal access token

## Quick Setup

### Option 1: Automated Setup (Recommended)

```bash
cd scripts/bootstrap
chmod +x setup.sh
./setup.sh
```

The script will:
1. Check prerequisites
2. Prompt for configuration
3. Create GitOps repository structure
4. Deploy ArgoCD and Portal
5. Provide access URLs

### Option 2: Manual Setup

#### Step 1: Create GitOps Repository

Create a new Git repository (e.g., `gitops-repo`) with this structure:

```
gitops-repo/
├── apps/
│   ├── dev/
│   ├── staging/
│   └── prod/
└── argocd-apps/
```

#### Step 2: Configure Terraform

```bash
cd infra/terraform/envs/dev
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars` with your values:

```hcl
eks_cluster_name = "my-cluster"
aws_region       = "us-west-2"
argocd_domain    = "argocd.example.com"
portal_domain    = "portal.example.com"
cluster_domain   = "example.com"
gitops_repo_url  = "https://github.com/your-org/gitops-repo"
```

Create `secrets.tfvars`:

```hcl
git_token = "ghp_your_token_here"
argocd_admin_password_bcrypt = "$2a$10$..."  # bcrypt hash
```

Generate bcrypt hash:
```bash
htpasswd -nbBC 10 "" "your-password" | tr -d ':\n' | sed 's/$2y/$2a/'
```

#### Step 3: Deploy

```bash
terraform init
terraform apply -var-file=secrets.tfvars
```

## Using the Portal

### Deploy Your First App

1. Open the Portal UI (get URL from Terraform output)
2. Enter your Git repository URL (e.g., `https://github.com/user/my-nodejs-app`)
3. Select environment (dev/staging/prod)
4. Click "Deploy"

The portal will:
- Clone your repository
- Detect the framework
- Generate Kubernetes manifests (Deployment, Service, Ingress)
- Commit to GitOps repo
- Create ArgoCD Application

ArgoCD will automatically sync and deploy your app in ~30 seconds.

### Supported Frameworks

The portal auto-detects:
- **Node.js** (detects `package.json`)
- **Go** (detects `go.mod`)
- **Python** (detects `requirements.txt`)
- **Docker** (detects `Dockerfile`)

### What Gets Created

For each deployment:

1. **Namespace**: `{app-name}-{environment}`
2. **Deployment**: Your application with 2 replicas
3. **Service**: ClusterIP service on port 80
4. **Ingress**: `https://{app-name}-{env}.{cluster-domain}`
5. **ArgoCD App**: Auto-sync enabled

### View Your Deployments

**In Portal UI:**
- Go to `/deployments`
- See all apps, their status, and URLs

**In ArgoCD:**
- Open ArgoCD UI
- See real-time sync status
- View resource tree
- Check logs and events

## Architecture

```
Developer
    ↓
Portal UI (Next.js)
    ↓
Deployment Controller (Go)
    ↓
GitOps Repo (Git)
    ↓
ArgoCD
    ↓
Kubernetes Cluster
```

### Key Components

- **Portal UI**: Simple web interface (Next.js + React)
- **Deployment Controller**: API that generates manifests and pushes to Git
- **GitOps Repo**: Single source of truth for all deployments
- **ArgoCD**: Watches GitOps repo and syncs to cluster

## Configuration

### Environment Variables (Deployment Controller)

```bash
GITOPS_REPO_URL=https://github.com/org/gitops-repo
GIT_TOKEN=ghp_...
ARGOCD_URL=https://argocd.example.com
CLUSTER_DOMAIN=example.com
```

### Adding Custom Components

Want to add a database? Add to your deployment request:

```json
{
  "gitUrl": "...",
  "components": [
    {
      "type": "postgres",
      "name": "db"
    }
  ]
}
```

(Feature coming soon - or extend the controller yourself!)

## Advanced Usage

### Custom Domains

Edit the generated Ingress manifest in GitOps repo:

```yaml
spec:
  rules:
  - host: custom-domain.com  # Change this
    http:
      paths:
      - path: /
        backend:
          service:
            name: my-app
            port:
              number: 80
```

Commit and push - ArgoCD will sync automatically.

### Rollback

**Option 1: Via ArgoCD UI**
- Open app in ArgoCD
- Go to "History & Rollback"
- Select previous version
- Click "Rollback"

**Option 2: Via Git**
```bash
cd gitops-repo
git revert HEAD
git push
```

### PR Previews (Coming Soon)

Automatically deploy preview environments for pull requests.

## Troubleshooting

### App Not Deploying

1. Check ArgoCD UI for sync errors
2. Check Portal deployment controller logs:
   ```bash
   kubectl logs -n idp-portal deployment/idp-portal-controller
   ```
3. Verify GitOps repo has manifests

### Can't Access Portal

1. Check ingress:
   ```bash
   kubectl get ingress -n idp-portal
   ```
2. Verify DNS points to ingress controller
3. Check cert-manager for TLS issues

### ArgoCD Not Syncing

1. Check ArgoCD application status:
   ```bash
   kubectl get applications -n argocd
   ```
2. Verify Git credentials:
   ```bash
   kubectl get secret git-credentials -n argocd -o yaml
   ```

## What's Next?

- [ ] Add support for more frameworks (Java, Ruby, Rust)
- [ ] Database provisioning (Postgres, Redis, MongoDB)
- [ ] PR preview environments
- [ ] Cost tracking per application
- [ ] Team management and RBAC
- [ ] Slack/Discord notifications
- [ ] Custom build pipelines

## Need Help?

- 📖 Docs: `/docs/`
- 🐛 Issues: GitHub Issues
- 💬 Chat: Slack/Discord

