# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod ./

# Initialize go module and download dependencies
RUN go mod download

# Copy source code
COPY main.go .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o test-writer main.go

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS if needed
RUN apk --no-cache add ca-certificates

# Create non-root user for OpenShift SCC compliance
# Note: OpenShift will assign a user ID from the allowed range [1001000000, 1001009999]
# The USER directive will be overridden by OpenShift's security context
RUN addgroup -g 1001 appgroup && \
    adduser -D -u 1001 -G appgroup appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/test-writer .

# Make binary executable and set permissions for OpenShift user assignment
RUN chmod 755 /app/test-writer && \
    chown -R appuser:appgroup /app

# Switch to non-root user (will be overridden by OpenShift)
USER appuser

# Default mount path
VOLUME ["/data"]

# Run the application
ENTRYPOINT ["./test-writer"]

