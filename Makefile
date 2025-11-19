.PHONY: build docker-build test clean deploy undeploy

# Variables
IMAGE_NAME ?= test-writer
IMAGE_TAG ?= latest
NAMESPACE ?= test-writer

# Build the Go binary locally
build:
	go build -o test-writer main.go

# Build Docker image
docker-build:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f test-writer

# Deploy to OpenShift
deploy:
	@echo "Deploying to OpenShift..."
	oc apply -f openshift/serviceaccount.yaml
	oc apply -f openshift/pvc.yaml
	oc apply -f openshift/deployment.yaml
	@echo "Waiting for deployment to be ready..."
	oc wait --for=condition=available --timeout=300s deployment/test-writer

# Undeploy from OpenShift
undeploy:
	@echo "Removing from OpenShift..."
	oc delete -f openshift/deployment.yaml || true
	oc delete -f openshift/pvc.yaml || true
	oc delete -f openshift/serviceaccount.yaml || true

# Show logs
logs:
	oc logs -f deployment/test-writer

# Show pod status
status:
	oc get pods -l app=test-writer
	oc get pvc test-writer-pvc

