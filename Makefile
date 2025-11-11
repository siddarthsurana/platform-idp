.PHONY: help build-portal build-controller deploy-dev deploy-prod test clean

help:
	@echo "IDP Platform - Makefile Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev-portal        - Run portal locally"
	@echo "  make dev-controller    - Run deployment controller locally"
	@echo ""
	@echo "Build:"
	@echo "  make build-portal      - Build portal Docker image"
	@echo "  make build-controller  - Build deployment controller Docker image"
	@echo "  make build-all         - Build all Docker images"
	@echo ""
	@echo "Deploy:"
	@echo "  make deploy-dev        - Deploy to dev environment"
	@echo "  make deploy-staging    - Deploy to staging environment"
	@echo "  make deploy-prod       - Deploy to prod environment"
	@echo ""
	@echo "Utilities:"
	@echo "  make test              - Run tests"
	@echo "  make clean             - Clean build artifacts"
	@echo "  make bootstrap         - Run bootstrap setup script"

# Development
dev-portal:
	cd services/portal && npm install && npm run dev

dev-controller:
	cd services/deployment-controller && go run cmd/main.go

# Build
build-portal:
	docker build -t idp-portal:latest services/portal

build-controller:
	docker build -t deployment-controller:latest services/deployment-controller

build-all: build-portal build-controller

# Deploy
deploy-dev:
	cd infra/terraform/envs/dev && terraform init && terraform apply -var-file=secrets.tfvars

deploy-staging:
	cd infra/terraform/envs/stage && terraform init && terraform apply -var-file=secrets.tfvars

deploy-prod:
	cd infra/terraform/envs/prod && terraform init && terraform apply -var-file=secrets.tfvars

# Bootstrap
bootstrap:
	chmod +x scripts/bootstrap/setup.sh && scripts/bootstrap/setup.sh

# Test
test:
	cd services/deployment-controller && go test ./...

# Clean
clean:
	rm -rf services/portal/.next
	rm -rf services/portal/node_modules
	rm -rf services/deployment-controller/deployment-controller
	find . -name "*.log" -delete

