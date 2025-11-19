# Test Writer - OpenShift Persistent Volume Writer

A simple Go application designed to run on OpenShift that continuously writes files to a persistent volume at a configurable rate.

## Features

- Writes files of configurable size (default: 10MB) to a mounted persistent volume
- Configurable write interval (default: 1 minute)
- OpenShift Security Context Constraints (SCC) compliant (runs as non-root user)
- Low resource footprint
- Proper error handling and logging

## Requirements

- Go 1.21 or later
- Docker (for building the container image)
- OpenShift CLI (`oc`) or Kubernetes CLI (`kubectl`)
- Access to an OpenShift cluster

## Building the Application

### Local Build

```bash
go build -o test-writer main.go
```

### Docker Build

```bash
docker build -t test-writer:latest .
```

### OpenShift Build

```bash
oc new-build --name test-writer --binary --strategy=docker
oc start-build test-writer --from-dir=. --follow
```

## Configuration

The application accepts the following command-line arguments:

- `-size`: Size of each file to write in MB (default: 10)
- `-path`: Path to the mounted volume (default: /data)
- `-interval`: Interval between writes, e.g., "1m", "30s" (default: 1m)

### Examples

```bash
# Write 20MB files every 30 seconds
./test-writer -size=20 -interval=30s

# Write 5MB files every 2 minutes
./test-writer -size=5 -interval=2m
```

## Deployment on OpenShift

### Prerequisites

1. Ensure you're logged into your OpenShift cluster:
   ```bash
   oc login <your-openshift-cluster-url>
   ```

2. Create a new project (or use an existing one):
   ```bash
   oc new-project test-writer
   ```

### Step 1: Build and Push Image

If using an internal registry:

```bash
# Tag for OpenShift internal registry
oc registry login
docker tag test-writer:latest $(oc registry info)/test-writer/test-writer:latest
docker push $(oc registry info)/test-writer/test-writer:latest
```

Or use OpenShift build:

```bash
oc new-build --name test-writer --binary --strategy=docker
oc start-build test-writer --from-dir=. --follow
```

### Step 2: Deploy Resources

Deploy all resources in order:

```bash
# Create service account
oc apply -f openshift/serviceaccount.yaml

# Create persistent volume claim
oc apply -f openshift/pvc.yaml

# Update deployment.yaml with the correct image reference
# Then create deployment
oc apply -f openshift/deployment.yaml
```

### Step 3: Verify Deployment

```bash
# Check pod status
oc get pods -l app=test-writer

# Check logs
oc logs -f deployment/test-writer

# Check PVC
oc get pvc test-writer-pvc
```

## Deployment with Helm

The project includes a Helm chart for easier deployment and configuration management.

### Prerequisites

- Helm 3.0+
- OpenShift/Kubernetes cluster access

### Install with Default Values

```bash
helm install test-writer ./helm/test-writer
```

### Install with Custom Configuration

```bash
# Custom write size and interval
helm install test-writer ./helm/test-writer \
  --set app.writeSizeMB=20 \
  --set app.interval=30s

# Custom storage class and size
helm install test-writer ./helm/test-writer \
  --set persistentVolumeClaim.storageClassName=gp3 \
  --set persistentVolumeClaim.size=50Gi
```

### Upgrade Deployment

```bash
helm upgrade test-writer ./helm/test-writer
```

### Uninstall

```bash
helm uninstall test-writer
```

**Note:** The PVC is not deleted by default during uninstall. Delete it manually if needed.

For more details, see [helm/test-writer/README.md](helm/test-writer/README.md).

## Customizing Write Size

### Using Helm

```bash
helm install test-writer ./helm/test-writer \
  --set app.writeSizeMB=20 \
  --set app.interval=2m
```

### Using YAML Manifests

To customize the write size, edit the `args` section in `openshift/deployment.yaml`:

```yaml
args:
  - "-size=20"      # Change to desired MB
  - "-path=/data"
  - "-interval=1m"
```

## Security Context Constraints (SCC)

The application is configured to run with the `restricted` SCC:

- Runs as non-root user (UID 1001)
- No privileged access
- No host access
- Read-only root filesystem (except mounted volume)

If you need to use a different SCC, you may need to adjust the `securityContext` in the deployment.

## Monitoring

### View Logs

```bash
oc logs -f deployment/test-writer
```

### Check Written Files

```bash
# Get pod name
POD=$(oc get pod -l app=test-writer -o jsonpath='{.items[0].metadata.name}')

# List files in the volume
oc exec $POD -- ls -lh /data/data/

# Check disk usage
oc exec $POD -- df -h /data
```

## Resource Limits

Default resource limits are set in the deployment:

- Memory: 64Mi request, 128Mi limit
- CPU: 100m request, 500m limit

Adjust these in `openshift/deployment.yaml` based on your requirements.

## Troubleshooting

### Pod Not Starting

1. Check pod events:
   ```bash
   oc describe pod -l app=test-writer
   ```

2. Check if PVC is bound:
   ```bash
   oc get pvc test-writer-pvc
   ```

3. Verify SCC permissions:
   ```bash
   oc get scc restricted -o yaml
   ```

### Permission Denied Errors

Ensure the volume is mounted correctly and the user has write permissions. The application runs as UID 1001 with fsGroup 1001.

### Storage Issues

If the PVC is not binding, check:
- Available storage classes: `oc get storageclass`
- Storage quota: `oc describe quota`
- Adjust PVC size if needed

## Cleanup

To remove all resources:

```bash
oc delete deployment test-writer
oc delete pvc test-writer-pvc
oc delete serviceaccount test-writer
```

**Note:** Deleting the PVC will delete all data. Make sure to backup if needed.

## License

This project is provided as-is for testing purposes.

