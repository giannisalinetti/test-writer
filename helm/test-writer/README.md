# test-writer Helm Chart

This Helm chart deploys the test-writer application on OpenShift/Kubernetes.

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+
- OpenShift 4.x (for OpenShift-specific features)

## Installation

### Install with default values

```bash
helm install test-writer ./helm/test-writer
```

### Install with custom values

```bash
helm install test-writer ./helm/test-writer -f my-values.yaml
```

### Install with custom write size

```bash
helm install test-writer ./helm/test-writer \
  --set app.writeSizeMB=20 \
  --set app.interval=30s
```

## Configuration

The following table lists the configurable parameters and their default values:

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of replicas | `1` |
| `image.fullImage` | Full image path (overrides registry/repository/tag) | `""` |
| `image.registry` | Image registry (e.g., "quay.io", "registry.example.com") | `""` |
| `image.repository` | Image repository/name | `test-writer` |
| `image.tag` | Image tag | `latest` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `app.writeSizeMB` | Size of each file in MB | `10` |
| `app.mountPath` | Mount path for volume | `/data` |
| `app.interval` | Write interval (e.g., "1m", "30s") | `1m` |
| `persistentVolumeClaim.create` | Create PVC | `true` |
| `persistentVolumeClaim.size` | PVC size | `10Gi` |
| `persistentVolumeClaim.storageClassName` | Storage class name | `""` (default) |
| `persistentVolumeClaim.accessMode` | Access mode | `ReadWriteOnce` |
| `serviceAccount.create` | Create service account | `true` |
| `resources.requests.cpu` | CPU request | `100m` |
| `resources.requests.memory` | Memory request | `64Mi` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `128Mi` |

## Examples

### Custom write size and interval

```bash
helm install test-writer ./helm/test-writer \
  --set app.writeSizeMB=50 \
  --set app.interval=2m
```

### Custom storage class

```bash
helm install test-writer ./helm/test-writer \
  --set persistentVolumeClaim.storageClassName=gp3 \
  --set persistentVolumeClaim.size=50Gi
```

### Use existing PVC

```bash
helm install test-writer ./helm/test-writer \
  --set persistentVolumeClaim.create=false \
  --set persistentVolumeClaim.name=existing-pvc-name
```

### Custom image from registry

```bash
# Using registry + repository + tag
helm install test-writer ./helm/test-writer \
  --set image.registry=quay.io \
  --set image.repository=myorg/test-writer \
  --set image.tag=v1.0.0

# Using full image path (overrides registry/repository/tag)
helm install test-writer ./helm/test-writer \
  --set image.fullImage=registry.example.com/namespace/test-writer:1.0.0
```

## Upgrading

```bash
helm upgrade test-writer ./helm/test-writer
```

## Uninstallation

```bash
helm uninstall test-writer
```

**Note:** By default, the PVC is not deleted when uninstalling. To delete the PVC, you need to manually remove it:

```bash
kubectl delete pvc <pvc-name>
```

## Security

The chart is configured to be OpenShift SCC compliant:

- Runs as non-root user (UID 1001)
- No privileged access
- Read-only root filesystem (except mounted volume)
- Drops all capabilities
- Uses RuntimeDefault seccomp profile

## Troubleshooting

### Check deployment status

```bash
helm status test-writer
```

### View logs

```bash
kubectl logs -l app.kubernetes.io/name=test-writer -f
```

### Check PVC status

```bash
kubectl get pvc -l app.kubernetes.io/name=test-writer
```

### Dry run to see rendered templates

```bash
helm install test-writer ./helm/test-writer --dry-run --debug
```

