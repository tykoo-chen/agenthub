# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git (needed for go modules with git dependencies)
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /agenthub-server ./cmd/agenthub-server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /ah ./cmd/ah

# Runtime stage
FROM alpine:3.19

# Install git (required for git operations)
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy binaries from builder
COPY --from=builder /agenthub-server /usr/local/bin/
COPY --from=builder /ah /usr/local/bin/

# Create data directory
RUN mkdir -p /data

# Expose default port
EXPOSE 8080

# Default command
ENTRYPOINT ["agenthub-server"]
CMD ["--data", "/data", "--listen", ":8080"]
