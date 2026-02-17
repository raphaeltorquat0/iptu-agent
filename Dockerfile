# IPTU Agent - Production Dockerfile
# Multi-stage build with security best practices

# Build stage
FROM golang:1.23-alpine AS builder

# Install security updates and build dependencies
RUN apk update && apk upgrade && \
    apk add --no-cache git ca-certificates tzdata && \
    update-ca-certificates

# Create non-root user for build
RUN adduser -D -g '' appuser

WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build with security flags
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
    -o /iptu-agent \
    ./examples/iptu-agent/cmd/agent

# Runtime stage - distroless for minimal attack surface
FROM gcr.io/distroless/static-debian12:nonroot

# Labels for container metadata
LABEL org.opencontainers.image.title="IPTU Agent"
LABEL org.opencontainers.image.description="AI Agent for Brazilian Real Estate Data"
LABEL org.opencontainers.image.vendor="Raphael Torquato"
LABEL org.opencontainers.image.licenses="Apache-2.0"
LABEL org.opencontainers.image.source="https://github.com/raphaeltorquat0/adk-go"

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /iptu-agent /iptu-agent

# Use non-root user
USER nonroot:nonroot

# Environment defaults
ENV TZ=America/Sao_Paulo
ENV APP_ENV=production
ENV LOG_FORMAT=json
ENV LOG_LEVEL=info
ENV HTTP_PORT=8080

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/iptu-agent", "--health"] || exit 1

# Run the agent
ENTRYPOINT ["/iptu-agent"]
CMD ["--api"]
