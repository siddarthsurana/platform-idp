# Integrating Consul Terminating Gateway with IDP

This guide shows how to integrate Consul Terminating Gateways into your IDP for secure external service access.

## Overview

Consul Terminating Gateways allow your applications to securely communicate with:
- Managed AWS RDS/Aurora databases
- Legacy on-premises services
- External SaaS APIs
- Shared infrastructure (Redis, ElasticSearch, etc.)

## Benefits for Your IDP

1. **Cost Savings**: Share expensive resources across multiple deployments
2. **Security**: Centralized mTLS termination and intention-based policies
3. **Simple Developer Experience**: Just use `service-name.virtual.consul` in your app
4. **Observability**: All external traffic flows through monitored gateways

## Setup

### Step 1: Add Consul to Your Infrastructure

Add to your Terraform:

```hcl
# infra/terraform/modules/consul-terminating-gateway/main.tf
module "consul" {
  source  = "hashicorp/consul/kubernetes"
  version = "~> 1.2"

  # ... consul configuration
}
```

### Step 2: Extend Deployment Controller

Add external services support:

```go
// services/deployment-controller/pkg/api/handlers.go
type DeployRequest struct {
    GitURL          string                  `json:"gitUrl"`
    Branch          string                  `json:"branch"`
    Environment     string                  `json:"environment"`
    AppName         string                  `json:"appName"`
    ExternalServices []ExternalServiceRequest `json:"externalServices"` // NEW
}

type ExternalServiceRequest struct {
    Name     string `json:"name"`     // e.g., "shared-postgres"
    Type     string `json:"type"`     // "postgres", "redis", "http"
    Required bool   `json:"required"` // fail deployment if unavailable
}
```

### Step 3: Register External Services

```go
// services/deployment-controller/pkg/consul/external.go
func RegisterExternalService(name, address string, port int) error {
    serviceConfig := ConsulService{
        Node:    "External",
        Address: address,
        Service: ServiceDef{
            ID:      name,
            Service: name,
            Tags:    []string{"external"},
            Port:    port,
        },
    }
    
    // Register with Consul API
    return consulClient.Catalog().Register(serviceConfig)
}
```

### Step 4: Update Portal UI

Add external services selector:

```typescript
// services/portal/src/pages/index.tsx
const externalServices = [
  { name: "shared-postgres", label: "Shared PostgreSQL" },
  { name: "shared-redis", label: "Shared Redis" },
  { name: "legacy-auth-api", label: "Legacy Auth API" }
];

// In your form:
<div>
  <label>External Services (optional)</label>
  {externalServices.map(svc => (
    <label key={svc.name}>
      <input type="checkbox" value={svc.name} />
      {svc.label}
    </label>
  ))}
</div>
```

### Step 5: Generate Consul Manifests

When external services are requested, generate additional manifests:

```go
// services/deployment-controller/pkg/generator/consul.go
func GenerateConsulConfig(appName string, externalSvcs []string) string {
    intentions := []Intention{}
    
    for _, svc := range externalSvcs {
        intentions = append(intentions, Intention{
            SourceName:      appName,
            DestinationName: svc,
            Action:          "allow",
        })
    }
    
    return renderConsulTemplate(intentions)
}
```

## Usage Example

### Deploy App with External Database

**Via Portal UI:**
1. Enter Git URL: `https://github.com/user/my-app`
2. Check "Shared PostgreSQL"
3. Click Deploy

**What happens:**
1. Portal creates deployment with Consul annotations
2. Deployment controller registers service intentions
3. Your app can connect to: `shared-postgres.virtual.consul:5432`

**In your application code:**

```javascript
// No changes needed! Just use the Consul DNS name
const dbConfig = {
  host: process.env.DB_HOST || 'shared-postgres.virtual.consul',
  port: 5432,
  user: 'myapp',
  password: process.env.DB_PASSWORD
};
```

## Pre-configured External Services

Create a catalog of available services:

```yaml
# infra/terraform/modules/consul-terminating-gateway/external-services.yaml
external_services:
  - name: shared-postgres
    address: mydb.cvjehh8zzfhg.us-west-2.rds.amazonaws.com
    port: 5432
    type: postgres
    description: Shared PostgreSQL 15 instance
    
  - name: shared-redis
    address: myredis.abc123.use1.cache.amazonaws.com
    port: 6379
    type: redis
    description: Shared Redis cluster
    
  - name: legacy-auth-api
    address: auth.internal.company.com
    port: 443
    type: http
    description: Legacy authentication service
```

## Security & Governance

### Approval Workflow

For production environments, require approval:

```typescript
// services/deployment-controller/pkg/approval/workflow.go
if env == "prod" && len(externalServices) > 0 {
    // Create approval ticket
    ticket := CreateApprovalTicket(appName, externalServices)
    
    // Wait for approval (via webhook or polling)
    WaitForApproval(ticket.ID)
}
```

### Audit Logging

Log all external service access:

```go
log.Info("External service access granted",
    "app", appName,
    "service", externalServiceName,
    "environment", environment,
    "user", userID,
    "timestamp", time.Now())
```

## Monitoring

Add dashboards for:
- External service connection counts
- Latency to external services
- Failed connection attempts
- Intention enforcement stats

Example Prometheus query:

```promql
# Connections to external services
sum by (destination_service) (
  consul_mesh_gateway_service_connections{direction="outbound"}
)
```

## Troubleshooting

### App Can't Connect to External Service

1. Check intentions:
```bash
consul intention check my-app shared-postgres
```

2. Verify service is registered:
```bash
consul catalog services | grep shared-postgres
```

3. Test DNS resolution:
```bash
kubectl exec -it my-app-pod -- nslookup shared-postgres.virtual.consul
```

### Service Not in Consul Catalog

Register manually:

```bash
curl -X PUT http://consul:8500/v1/catalog/register \
  -d '{
    "Node": "external",
    "Address": "db.example.com",
    "Service": {
      "ID": "shared-postgres",
      "Service": "shared-postgres",
      "Port": 5432
    }
  }'
```

## What's Next?

- [ ] Auto-detect required external services from code
- [ ] Cost allocation for shared resources
- [ ] Automatic credential injection via Vault
- [ ] Multi-region external service routing
- [ ] SLO tracking for external dependencies

## References

- [Consul Terminating Gateway Tutorial](https://developer.hashicorp.com/consul/tutorials/connect-services/terminating-gateway)
- [Consul Service Mesh Docs](https://www.consul.io/docs/connect)
- [HashiCorp Learn - Consul](https://learn.hashicorp.com/consul)

